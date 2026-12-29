package validate

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
)

// Test porównuje walidator w czystym Go (helium) z libxml2, czyli z walidatorem
// wzorcowym. Z 26 oficjalnych przykładów powstaje ponad tysiąc uszkodzonych
// plików, zawsze tych samych, i oba programy muszą wydać taki sam wyrok.
//
//   - Gdy w systemie jest xmllint (tak jest w Dockerfile), porównanie jest bezpośrednie.
//   - Bez niego test używa wyroków libxml2 zapisanych w testdata/libxml2.txt.
//   - REQUIRE_XMLLINT=1 zamienia brak xmllint w błąd.
//
// Odświeżenie zapisanych wyroków (wymaga xmllint): go test ./internal/validate -run Libxml2 -update

var update = flag.Bool("update", false, "zapisz wyroki libxml2 w testdata")

const (
	mutantsPerFile = 45
	verdictsFile   = "testdata/libxml2.txt"
)

// element to minimalne drzewo XML potrzebne do uszkadzania plików.
type element struct {
	start    xml.StartElement
	text     string
	children []*element
}

func parseTree(t *testing.T, data []byte) *element {
	t.Helper()
	dec := xml.NewDecoder(bytes.NewReader(data))
	top := &element{}
	stack := []*element{top}
	for {
		tok, err := dec.RawToken()
		if errors.Is(err, io.EOF) {
			return top.children[0]
		}
		if err != nil {
			t.Fatal(err)
		}
		cur := stack[len(stack)-1]
		switch v := tok.(type) {
		case xml.StartElement:
			e := &element{start: v.Copy()}
			cur.children = append(cur.children, e)
			stack = append(stack, e)
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		case xml.CharData:
			cur.text += string(v)
		}
	}
}

func (e *element) write(b *bytes.Buffer) {
	name := func(n xml.Name) string {
		if n.Space != "" {
			return n.Space + ":" + n.Local
		}
		return n.Local
	}
	escape := func(s string) {
		if err := xml.EscapeText(b, []byte(s)); err != nil {
			panic(err)
		}
	}
	b.WriteString("<" + name(e.start.Name))
	for _, a := range e.start.Attr {
		b.WriteString(" " + name(a.Name) + `="`)
		escape(a.Value)
		b.WriteString(`"`)
	}
	b.WriteString(">")
	if len(e.children) == 0 {
		escape(e.text)
	}
	for _, c := range e.children {
		c.write(b)
	}
	b.WriteString("</" + name(e.start.Name) + ">")
}

func (e *element) bytes() []byte {
	b := bytes.NewBufferString(xml.Header)
	e.write(b)
	return b.Bytes()
}

type position struct {
	parent *element
	index  int
}

func (e *element) positions() (all []position) {
	for i, c := range e.children {
		all = append(append(all, position{e, i}), c.positions()...)
	}
	return all
}

var badValues = []string{
	"", "x", "-1", "0", "1.234", "1e3", "2026-13-01", "2026-02-30", "  a  ", strings.Repeat("A", 600), "01", "+5",
	"np III", "0.10", "1.0", "0000000000", "2026-02-01T00:00:00", "true", "żółć", "a\tb",
}

// mutate psuje drzewo na jeden z pięciu sposobów. Zwraca false, gdy się nie da.
func mutate(root *element, kind int, rnd *rand.Rand) bool {
	all := root.positions()
	p := all[rnd.Intn(len(all))]
	kids := p.parent.children
	switch kind {
	case 0: // usunięty element
		p.parent.children = slices.Delete(kids, p.index, p.index+1)
	case 1: // powtórzony element
		p.parent.children = slices.Insert(kids, p.index, kids[p.index])
	case 2: // zamieniona kolejność
		if p.index+1 >= len(kids) {
			return false
		}
		kids[p.index], kids[p.index+1] = kids[p.index+1], kids[p.index]
	case 3: // zła wartość
		leaves := slices.DeleteFunc(all, func(q position) bool { return len(q.parent.children[q.index].children) > 0 })
		q := leaves[rnd.Intn(len(leaves))]
		q.parent.children[q.index].text = badValues[rnd.Intn(len(badValues))]
	default: // element spoza schematu
		kids[p.index].start.Name.Local += "X"
	}
	return true
}

func corpus(t *testing.T) map[string][]byte {
	t.Helper()
	examples := officialExamples(t)
	out := map[string][]byte{}
	rnd := rand.New(rand.NewSource(7)) //nolint:gosec // stałe ziarno: pliki mają być zawsze takie same
	for _, name := range slices.Sorted(maps.Keys(examples)) {
		base := strings.TrimSuffix(strings.TrimPrefix(name, "FA_3_Przyklad_"), ".xml")
		out[base+"_00.xml"] = parseTree(t, examples[name]).bytes()
		for k := range mutantsPerFile {
			root := parseTree(t, examples[name])
			if mutate(root, k%5, rnd) {
				out[fmt.Sprintf("%s_%02d.xml", base, k+1)] = root.bytes()
			}
		}
	}
	return out
}

func corpusHash(files map[string][]byte) string {
	h := sha256.New()
	for _, name := range slices.Sorted(maps.Keys(files)) {
		fmt.Fprintf(h, "%s %d\n", name, len(files[name]))
		h.Write(files[name])
	}
	return hex.EncodeToString(h.Sum(nil))
}

// heliumVerdicts sprawdza sam schemat, bez dodatkowych reguł KSeF.
func heliumVerdicts(t *testing.T, files map[string][]byte) map[string]bool {
	t.Helper()
	var (
		mu  sync.Mutex
		wg  sync.WaitGroup
		out = map[string]bool{}
		sem = make(chan struct{}, runtime.NumCPU())
	)
	for name, data := range files {
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			err := schemaCheck(t.Context(), data)
			var e *Error
			if err != nil && !errors.As(err, &e) {
				t.Errorf("%s: %v", name, err)
			}
			mu.Lock()
			defer mu.Unlock()
			out[name] = err == nil
		})
	}
	wg.Wait()
	return out
}

func xmllintVerdicts(t *testing.T, bin string, files map[string][]byte) map[string]bool {
	t.Helper()
	dir := t.TempDir()
	entries, err := embedded.ReadDir("schemas")
	if err != nil {
		t.Fatal(err)
	}
	write := func(name string, data []byte) {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, e := range entries {
		b, err := embedded.ReadFile("schemas/" + e.Name())
		if err != nil {
			t.Fatal(err)
		}
		write(e.Name(), b)
	}
	args := []string{"--noout", "--nonet", "--schema", "schemat.xsd"}
	for name, data := range files {
		write(name, data)
		args = append(args, name)
	}
	cmd := exec.CommandContext(t.Context(), bin, args...) //nolint:gosec // stałe argumenty testu
	cmd.Dir = dir
	raw, err := cmd.CombinedOutput() // kod wyjścia 3/4 oznacza po prostu niepoprawne pliki
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for l := range strings.Lines(string(raw)) {
		l = strings.TrimSpace(l)
		if name, ok := strings.CutSuffix(l, " fails to validate"); ok {
			out[name] = false
		} else if name, ok := strings.CutSuffix(l, " validates"); ok {
			out[name] = true
		}
	}
	return out
}

// plik wyroków: nagłówek z hashem zestawu, potem linie "nazwa 0|1"
func saveVerdicts(t *testing.T, hash string, v map[string]bool) {
	t.Helper()
	var b strings.Builder
	b.WriteString(hash + "\n")
	for _, name := range slices.Sorted(maps.Keys(v)) {
		fmt.Fprintf(&b, "%s %d\n", name, map[bool]int{true: 1}[v[name]])
	}
	if err := os.MkdirAll(filepath.Dir(verdictsFile), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(verdictsFile, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}

func loadVerdicts(t *testing.T, hash string) map[string]bool {
	t.Helper()
	b, err := os.ReadFile(verdictsFile)
	if err != nil {
		t.Fatal(err)
	}
	head, body, _ := strings.Cut(string(b), "\n")
	if head != hash {
		t.Fatal("zestaw plików się zmienił: odśwież wyroki libxml2 (opis na górze pliku)")
	}
	out := map[string]bool{}
	for l := range strings.Lines(body) {
		name, verdict, _ := strings.Cut(strings.TrimSpace(l), " ")
		out[name] = verdict == "1"
	}
	return out
}

func TestSameVerdictsAsLibxml2(t *testing.T) {
	files := corpus(t)
	hash := corpusHash(files)
	bin, err := exec.LookPath("xmllint")
	var want map[string]bool
	switch {
	case err == nil:
		want = xmllintVerdicts(t, bin, files)
		if *update {
			saveVerdicts(t, hash, want)
		}
		if !maps.Equal(want, loadVerdicts(t, hash)) {
			t.Error("zapisane wyroki libxml2 różnią się od bieżących")
		}
	case os.Getenv("REQUIRE_XMLLINT") != "" || *update:
		t.Fatal("brak programu xmllint")
	default:
		want = loadVerdicts(t, hash)
	}
	got := heliumVerdicts(t, files)

	valid := 0
	for name := range files {
		w, ok := want[name]
		if !ok {
			t.Errorf("%s: brak wyroku libxml2", name)
			continue
		}
		if w {
			valid++
		}
		if got[name] != w {
			t.Errorf("%s: helium %v, libxml2 %v", name, got[name], w)
		}
	}
	t.Logf("%d plików, poprawnych %d, błędnych %d (xmllint na żywo: %v)", len(files), valid, len(files)-valid, err == nil)
	if len(files) < 1000 || valid < 100 || len(files)-valid < 500 {
		t.Error("zestaw jest zbyt mały lub jednostronny, żeby porównanie coś znaczyło")
	}
}

package fa3

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/k0wal45/fakturownik/internal/model"
)

// UnsupportedError: plik zawiera dane, których wizualizacja by nie pokazała.
// PDF musi być zgodny z XML, więc takiego pliku nie przyjmujemy.
type UnsupportedError struct{ Elements []string }

func (e *UnsupportedError) Error() string {
	return "faktura zawiera nieobsługiwane elementy: " + strings.Join(e.Elements, ", ")
}

// Read czyta plik, który przeszedł już przez Parse, na przykład zapisany w bazie.
func Read(data []byte) (Faktura, error) {
	var f Faktura
	if err := xml.Unmarshal(data, &f); err != nil {
		return Faktura{}, fmt.Errorf("odczyt XML: %w", err)
	}
	return f, nil
}

// Dates zwraca to, od czego zależą daty podatkowe: daty faktury i stawki pozycji.
func (f Faktura) Dates() model.Invoice {
	inv := model.Invoice{IssueDate: f.Fa.P1, SaleDateMode: model.SingleDate, SaleDate: f.Fa.P6}
	if p := f.Fa.OkresFa; p != nil {
		inv.SaleDateMode, inv.PeriodTo = model.Period, p.Do
	}
	for _, l := range f.Fa.FaWiersz {
		inv.Items = append(inv.Items, model.Item{VatRate: l.P12})
	}
	return inv
}

// Nets zwraca sumy netto we wszystkich stawkach (P_13_x); brakujące są puste.
func (fa Fa) Nets() []string {
	return []string{fa.P13_1, fa.P13_2, fa.P13_3, fa.P13_4, fa.P13_6_1, fa.P13_6_2, fa.P13_6_3, fa.P13_7, fa.P13_8, fa.P13_9, fa.P13_10}
}

// Rate zwraca kurs waluty zapisany w pozycjach albo pusty tekst.
func (fa Fa) Rate() string {
	for _, l := range fa.FaWiersz {
		if l.KursWaluty != "" {
			return l.KursWaluty
		}
	}
	return ""
}

var unsafeChars = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// SafeName robi z numeru faktury bezpieczną nazwę pliku.
func SafeName(number string) string {
	name := strings.Trim(unsafeChars.ReplaceAllString(number, "-"), "-.")
	if name == "" {
		return "faktura"
	}
	return name[:min(len(name), 100)]
}

// Parse czyta fakturę sprawdzoną wcześniej przez validate.Invoice.
func Parse(data []byte) (Faktura, error) {
	f, err := Read(data)
	if err != nil {
		return Faktura{}, err
	}
	original, err := leaves(data)
	if err != nil {
		return Faktura{}, err
	}
	again, err := Marshal(f)
	if err != nil {
		return Faktura{}, err
	}
	understood, err := leaves(again)
	if err != nil {
		return Faktura{}, err
	}
	if lost := missing(original, understood); len(lost) > 0 {
		return Faktura{}, &UnsupportedError{paths(lost)}
	}
	return f, nil
}

// Diff zwraca ścieżki elementów, które różnią się między dwoma plikami.
// Pomija nagłówek techniczny (data wytworzenia, nazwa programu).
func Diff(a, b []byte) ([]string, error) {
	la, err := leaves(a)
	if err != nil {
		return nil, err
	}
	lb, err := leaves(b)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, p := range paths(append(missing(la, lb), missing(lb, la)...)) {
		if !strings.HasPrefix(p, "Naglowek/") {
			out = append(out, p)
		}
	}
	return out, nil
}

// leaf to element z tekstem, np. {"Fa/FaWiersz[2]/P_7", "Usługa"}.
type leaf struct{ path, text string }

func leaves(data []byte) ([]leaf, error) {
	type node struct {
		path string
		seen map[string]int
		text strings.Builder
		kids bool
	}
	var out []leaf
	stack := []*node{{seen: map[string]int{}}}
	dec := xml.NewDecoder(bytes.NewReader(data))
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, fmt.Errorf("odczyt XML: %w", err)
		}
		top := stack[len(stack)-1]
		switch t := tok.(type) {
		case xml.StartElement:
			top.kids = true
			name := t.Name.Local
			top.seen[name]++
			if n := top.seen[name]; n > 1 {
				name = fmt.Sprintf("%s[%d]", name, n)
			}
			if len(stack) > 2 { // bez elementu głównego "Faktura"
				name = top.path + "/" + name
			}
			stack = append(stack, &node{path: name, seen: map[string]int{}})
		case xml.CharData:
			top.text.Write(t)
		case xml.EndElement:
			if !top.kids {
				out = append(out, leaf{top.path, model.CleanText(top.text.String())})
			}
			stack = stack[:len(stack)-1]
		}
	}
}

// missing zwraca elementy z a, których nie ma w b.
func missing(a, b []leaf) []leaf {
	have := make(map[leaf]bool, len(b))
	for _, l := range b {
		have[l] = true
	}
	return slices.DeleteFunc(slices.Clone(a), func(l leaf) bool { return have[l] })
}

func paths(list []leaf) []string {
	var out []string
	seen := map[string]bool{}
	for _, l := range list {
		if !seen[l.path] {
			seen[l.path] = true
			out = append(out, l.path)
		}
	}
	return out
}

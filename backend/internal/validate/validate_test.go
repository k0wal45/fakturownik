package validate

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/k0wal45/fakturownik/internal/model"
)

const docs = "../../../docs/ksef"

func officialExamples(t *testing.T) map[string][]byte {
	t.Helper()
	files, err := filepath.Glob(docs + "/przyklady/*.xml")
	if err != nil || len(files) != 26 {
		t.Fatalf("oczekiwano 26 przykładów MF, jest %d (%v)", len(files), err)
	}
	out := map[string][]byte{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		out[filepath.Base(f)] = b
	}
	return out
}

func example(t *testing.T) string {
	t.Helper()
	return string(officialExamples(t)["FA_3_Przyklad_20.xml"])
}

func TestOfficialExamplesAreValid(t *testing.T) {
	for name, data := range officialExamples(t) {
		if err := Invoice(t.Context(), data); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// Osadzone schematy mogą się różnić od oryginałów MF tylko adresami importów.
func TestSchemasMatchOfficialOnes(t *testing.T) {
	location := regexp.MustCompile(`schemaLocation="[^"]*"`)
	entries, err := fs.ReadDir(embedded, "schemas")
	if err != nil || len(entries) != 4 {
		t.Fatalf("schematy: %d, %v", len(entries), err)
	}
	for _, e := range entries {
		ours, err := fs.ReadFile(embedded, "schemas/"+e.Name())
		if err != nil {
			t.Fatal(err)
		}
		official, err := os.ReadFile(filepath.Join(docs, "schemy", e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(location.ReplaceAll(ours, nil), location.ReplaceAll(official, nil)) {
			t.Errorf("%s różni się od oryginału MF", e.Name())
		}
	}
}

// Słowniki aplikacji muszą się zgadzać z typami wyliczeniowymi XSD.
func TestDictionariesMatchSchema(t *testing.T) {
	enum := func(file, typeName string) []string {
		t.Helper()
		b, err := fs.ReadFile(embedded, "schemas/"+file)
		if err != nil {
			t.Fatal(err)
		}
		_, body, ok := strings.Cut(string(b), `name="`+typeName+`"`)
		if !ok {
			t.Fatalf("brak typu %s", typeName)
		}
		body, _, _ = strings.Cut(body, "simpleType>")
		var out []string
		for _, m := range regexp.MustCompile(`enumeration value="([^"]*)"`).FindAllStringSubmatch(body, -1) {
			out = append(out, m[1])
		}
		slices.Sort(out)
		return out
	}
	same := func(name string, ours, schema []string) {
		t.Helper()
		ours = slices.Sorted(slices.Values(ours))
		if !slices.Equal(ours, schema) {
			t.Errorf("%s: aplikacja %v, XSD %v", name, ours, schema)
		}
	}
	var rates, methods, types []string
	for _, r := range model.VatRates {
		rates = append(rates, r.Code)
	}
	for _, o := range model.PaymentMethods {
		methods = append(methods, o.Code)
	}
	for _, o := range model.InvoiceTypes {
		types = append(types, o.Code)
	}
	same("kraje", model.Countries, enum("KodyKrajow_v10-0E.xsd", "TKodKraju"))
	same("stawki", rates, enum("schemat.xsd", "TStawkaPodatku"))
	same("formy płatności", methods, enum("schemat.xsd", "TFormaPlatnosci"))
	same("rodzaje faktur", types, enum("schemat.xsd", "TRodzajFaktury"))
	same("GTU", model.GTUCodes, enum("schemat.xsd", "TGTU"))
	currencies := enum("schemat.xsd", "TKodWaluty")
	for _, c := range model.Currencies {
		if !slices.Contains(currencies, c) {
			t.Errorf("waluty %s nie ma w XSD", c)
		}
	}
	euCodes := enum("schemat.xsd", "TKodyKrajowUE")
	for prefix := range model.EUVatPrefixes {
		if !slices.Contains(euCodes, prefix) {
			t.Errorf("prefiksu %s nie ma w XSD", prefix)
		}
	}
	if len(euCodes) != len(model.EUVatPrefixes) {
		t.Errorf("prefiksy UE: aplikacja %d, XSD %v", len(model.EUVatPrefixes), euCodes)
	}
}

func TestReadableErrors(t *testing.T) {
	err := Invoice(t.Context(), []byte(strings.Replace(example(t), "<P_12>23</P_12>", "<P_12>99</P_12>", 1)))
	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("oczekiwano *Error, jest %v", err)
	}
	i := e.Issues[0]
	if i.Element != "P_12" || i.Line < 60 || !strings.Contains(i.Message, "99") || strings.Contains(err.Error(), "crd.gov.pl") {
		t.Fatalf("nieczytelny błąd: %+v", e.Issues)
	}
}

func TestKsefRulesOutsideSchema(t *testing.T) {
	ok := example(t)
	head, body, _ := strings.Cut(ok, "?>")
	decl := head + "?>"
	for name, doc := range map[string]string{
		"BOM":                      "\ufeff" + ok,
		"instrukcja przetwarzania": decl + `<?xml-stylesheet href="x"?>` + body,
		"druga deklaracja":         decl + body + `<?php echo 1 ?>`,
		"DOCTYPE":                  decl + `<!DOCTYPE Faktura [<!ENTITY a "b">]>` + body,
		"XXE":                      decl + `<!DOCTYPE Faktura [<!ENTITY a SYSTEM "file:///etc/passwd">]>` + strings.Replace(body, "Samplofaktur", "&a;", 1),
		"znak zakazany":            strings.Replace(ok, "Samplofaktur", "a\u0080b", 1),
		"znak zakazany jako encja": strings.Replace(ok, "Samplofaktur", "a&#x80;b", 1),
		"noncharacter":             strings.Replace(ok, "Samplofaktur", "a\ufdd0b", 1),
		"złe UTF-8":                strings.Replace(ok, "Samplofaktur", "a\xffb", 1),
		"inne kodowanie":           strings.Replace(ok, "UTF-8", "ISO-8859-2", 1),
		"za duży plik":             strings.Replace(ok, "Samplofaktur", strings.Repeat("a", MaxSize), 1),
		"zagnieżdżenie":            strings.Repeat("<Faktura xmlns=\""+Namespace+"\">", 10000),
		"inna struktura":           strings.Replace(ok, Namespace, "http://crd.gov.pl/wzor/2023/06/29/12648/", 1),
		"pusty":                    "",
		"nie XML":                  "%PDF-1.7",
	} {
		err := Invoice(t.Context(), []byte(doc))
		var e *Error
		if !errors.As(err, &e) {
			t.Errorf("%s: oczekiwano błędu pliku, jest %v", name, err)
		}
	}
}

// Jeden skompilowany schemat obsługuje równoległe żądania.
func TestConcurrentValidation(t *testing.T) {
	good := []byte(example(t))
	bad := bytes.Replace(good, []byte("<P_15>"), []byte("<P_15>x"), 1)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 10 {
				if err := Invoice(t.Context(), good); err != nil {
					t.Errorf("poprawny plik: %v", err)
				}
				if err := Invoice(t.Context(), bad); err == nil {
					t.Error("błędny plik przeszedł")
				}
			}
		})
	}
	wg.Wait()
}

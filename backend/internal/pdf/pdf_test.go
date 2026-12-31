package pdf

import (
	"bytes"
	"compress/zlib"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/shopspring/decimal"

	"github.com/k0wal45/fakturownik/internal/fa3"
	"github.com/k0wal45/fakturownik/internal/model"
)

const (
	ksefNumber = "5265877635-20261231-0100001AF629-00"
	qrURL      = "https://qr-test.ksef.mf.gov.pl/invoice/1111111111/01-02-2026/UtQp9Gpc51y-u3xApZjIjgkpZ01js-J8KflSPW8WzIE"
)

// ---------- odczyt tekstu z PDF ----------

var (
	streamPattern = regexp.MustCompile(`(?s)stream\r?\n(.*?)\r?\nendstream`)
	textPattern   = regexp.MustCompile(`(?s)\(((?:\\.|[^\\)])*)\)\s*Tj`)
	escapePattern = regexp.MustCompile(`(?s)\\(.)`)
)

// extract odczytuje teksty z gotowego pliku. Biblioteka zapisuje je w UTF-16.
func extract(t *testing.T, data []byte) string {
	t.Helper()
	var out []string
	for _, m := range streamPattern.FindAllSubmatch(data, -1) {
		r, err := zlib.NewReader(bytes.NewReader(m[1]))
		if err != nil {
			continue // obraz lub czcionka
		}
		page, err := io.ReadAll(r)
		if err != nil {
			continue
		}
		for _, s := range textPattern.FindAllSubmatch(page, -1) {
			raw := escapePattern.ReplaceAllFunc(s[1], func(e []byte) []byte {
				if e[1] == 'r' {
					return []byte{'\r'}
				}
				return e[1:]
			})
			units := make([]uint16, 0, len(raw)/2)
			for i := 0; i+1 < len(raw); i += 2 {
				units = append(units, uint16(raw[i])<<8|uint16(raw[i+1]))
			}
			out = append(out, string(utf16.Decode(units)))
		}
	}
	return strings.Join(out, " ")
}

// squash usuwa odstępy: podział na linie nie może wpływać na porównanie.
func squash(s string) string { return strings.Join(strings.Fields(s), "") }

func golden(t *testing.T, scenario string) fa3.Faktura {
	t.Helper()
	data, err := os.ReadFile("../fa3/testdata/" + scenario + ".xml")
	if err != nil {
		t.Fatal(err)
	}
	fa, err := fa3.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return fa
}

func render(t *testing.T, fa fa3.Faktura, o Options) string {
	t.Helper()
	data, err := Render(fa, o)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF-")) {
		t.Fatal("to nie jest PDF")
	}
	return extract(t, data)
}

func expect(t *testing.T, text string, wanted ...string) {
	t.Helper()
	for _, w := range wanted {
		if !strings.Contains(squash(text), squash(w)) {
			t.Errorf("brakuje %q w:\n%s", w, text)
		}
	}
}

func reject(t *testing.T, text string, unwanted ...string) {
	t.Helper()
	for _, w := range unwanted {
		if strings.Contains(squash(text), squash(w)) {
			t.Errorf("nie powinno być %q", w)
		}
	}
}

// ---------- testy ----------

// PDF każdego scenariusza zawiera wszystkie dane z XML, w każdym języku.
func TestAllScenariosShowXMLData(t *testing.T) {
	files, err := filepath.Glob("../fa3/testdata/*.xml")
	if err != nil || len(files) != len(model.Scenarios) {
		t.Fatalf("pliki wzorcowe: %v %v", files, err)
	}
	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".xml")
		fa := golden(t, name)
		for _, o := range []Options{{Lang: "pl"}, {Lang: "en"}, {Lang: "cs"}, {Lang: "en", Second: "pl"}, {Lang: "cs", Second: "pl"}} {
			t.Run(name+"_"+o.Lang+o.Second, func(t *testing.T) {
				o.Ksef = &Ksef{ksefNumber, qrURL}
				text := render(t, fa, o)
				tr, err := newTr(o.Lang)
				if err != nil {
					t.Fatal(err)
				}
				num := func(s string, places int32) string { return tr.number(decimal.RequireFromString(s), places) }
				f, b := fa.Fa, fa.Podmiot2
				want := []string{
					ksefNumber, f.P2, f.P1M, tr.date(f.P1), num(f.P15, 2) + " " + f.KodWaluty,
					fa.Podmiot1.DaneIdentyfikacyjne.NIP, fa.Podmiot1.DaneIdentyfikacyjne.Nazwa, fa.Podmiot1.Adres.AdresL1, fa.Podmiot1.Adres.AdresL2,
					fa.Podmiot1.DaneKontaktowe[0].Email, b.DaneIdentyfikacyjne.Nazwa, b.Adres.AdresL1, b.Adres.AdresL2,
					b.DaneIdentyfikacyjne.NIP + b.DaneIdentyfikacyjne.KodUE + b.DaneIdentyfikacyjne.NrVatUE + b.DaneIdentyfikacyjne.NrID,
					tr.date(f.Platnosc.TerminPlatnosci[0].Termin), f.Platnosc.RachunekBankowy[0].NrRB, f.Platnosc.RachunekBankowy[0].SWIFT,
				}
				if f.P6 != "" {
					want = append(want, tr.date(f.P6))
				}
				for _, l := range f.FaWiersz {
					want = append(want, l.P7, num(l.P8B, 0), num(l.P9A, 2), num(l.P11, 2), tr.vatRate(l.P12), tr.unit(l.P8A))
				}
				for _, g := range groups(f) {
					want = append(want, num(g.net, 2))
					if g.vat != "" {
						want = append(want, num(g.vat, 2))
					}
				}
				expect(t, text, want...)
				// nieprzetłumaczony klucz albo niewypełniony parametr
				reject(t, text, "{", "}", string(placeholder))
			})
		}
	}
}

// Teksty wymagane w punkcie 5.10 specyfikacji.
func TestRequiredTexts(t *testing.T) {
	eu := golden(t, "EU_SERVICES_REVERSE_CHARGE")
	en := render(t, eu, Options{Lang: "en"})
	expect(t, en, "Invoice", "24", "day", "not subject to Polish VAT", "PL5265877635", "CZ12345678", "1 920,00 EUR", "Czech Republic",
		"Reverse charge – VAT to be accounted for by the recipient (Article 196 of Council Directive 2006/112/EC; Art. 28b of the Polish VAT Act)")
	reject(t, en, "odwrotne obciążenie", "Sprzedawca")
	pl := render(t, eu, Options{Lang: "pl"})
	expect(t, pl, "Faktura", "dzień", "NP", "odwrotne obciążenie", "1 920,00 EUR", "Republika Czeska", "23.11.2026 – 31.12.2026")
	reject(t, pl, "Reverse charge", "Seller")
	both := render(t, eu, Options{Lang: "en", Second: "pl"})
	expect(t, both, "Seller / Sprzedawca", "day / dzień", "Reverse charge – VAT", "odwrotne obciążenie", "Czech Republic / Republika Czeska", "SWIFT/BIC")
	reject(t, both, "SWIFT/BIC / SWIFT/BIC")
	expect(t, render(t, eu, Options{Lang: "cs"}), "Daň odvede zákazník", "Dodavatel", "Polsko", "Česká republika", "1 920,00 EUR")

	exempt := golden(t, "DOMESTIC_EXEMPT")
	expect(t, render(t, exempt, Options{Lang: "pl"}), "Zwolnienie z VAT na podstawie: art. 113 ust. 1 ustawy o VAT")
	expect(t, render(t, exempt, Options{Lang: "en"}), "VAT exempt under: art. 113 ust. 1 ustawy o VAT")

	oo := golden(t, "DOMESTIC_REVERSE_CHARGE")
	expect(t, render(t, oo, Options{Lang: "pl"}), "odwrotne obciążenie")
	expect(t, render(t, oo, Options{Lang: "en"}), "Reverse charge")
	reject(t, render(t, oo, Options{Lang: "en"}), "Article 196")

	expect(t, render(t, golden(t, "WDT"), Options{Lang: "en"}), "Article 138")
	expect(t, render(t, golden(t, "EXPORT_GOODS"), Options{Lang: "en"}), "Article 146")
	expect(t, render(t, golden(t, "NON_EU_SERVICES"), Options{Lang: "pl"}), "Nie podlega opodatkowaniu VAT w Polsce")
}

func TestKsefAndOutsideKsef(t *testing.T) {
	fa := golden(t, "EU_SERVICES_REVERSE_CHARGE")
	with, err := Render(fa, Options{Lang: "en", Ksef: &Ksef{ksefNumber, qrURL}})
	if err != nil {
		t.Fatal(err)
	}
	text := extract(t, with)
	expect(t, text, ksefNumber, "Verify the invoice in KSeF")
	reject(t, text, "visualisation", "PREVIEW") // dokument dla klienta nie ma dopisków
	if !bytes.Contains(with, []byte("/Subtype /Image")) || !bytes.Contains(with, []byte("(https://qr-test.ksef.mf.gov.pl/")) {
		t.Error("brak kodu QR albo linku")
	}
	without, err := Render(fa, Options{Lang: "en"})
	if err != nil {
		t.Fatal(err)
	}
	reject(t, extract(t, without), "KSeF")
	if bytes.Contains(without, []byte("/Subtype /Image")) {
		t.Error("faktura poza KSeF nie może mieć kodu QR")
	}
}

// Podgląd ma znak wodny na każdej stronie i te same dane co faktura.
func TestPreviewWatermark(t *testing.T) {
	fa := golden(t, "EU_SERVICES_REVERSE_CHARGE")
	for range 60 {
		fa.Fa.FaWiersz = append(fa.Fa.FaWiersz, fa.Fa.FaWiersz[0])
	}
	for lang, mark := range map[string]string{"pl": "PODGLĄD", "en": "PREVIEW", "cs": "NÁHLED"} {
		text := render(t, fa, Options{Lang: lang, Preview: true})
		expect(t, text, fa.Fa.P2, fa.Podmiot2.DaneIdentyfikacyjne.Nazwa)
		if marks, pages := strings.Count(squash(text), squash(mark)), strings.Count(squash(text), squash(fa.Fa.P2+"  ·  ")); marks != pages || pages < 2 {
			t.Errorf("%s: znaków wodnych %d, stron %d", lang, marks, pages)
		}
	}
}

func TestConversion(t *testing.T) {
	fa := golden(t, "EU_SERVICES_REVERSE_CHARGE")
	// kurs z XML widać zawsze, przeliczenie kwoty tylko na życzenie
	plain := render(t, fa, Options{Lang: "en"})
	expect(t, plain, "1 EUR = 4,2815 PLN")
	reject(t, plain, "Net amount in PLN")
	rate := &Rate{Value: decimal.RequireFromString("4.2815"), Table: "252/A/NBP/2026", Date: "2026-12-30"}
	expect(t, render(t, fa, Options{Lang: "en", Rate: rate}), "1 EUR = 4,2815 PLN", "table 252/A/NBP/2026 of 2026-12-30", "Net amount in PLN", "8 220,48 PLN")
	expect(t, render(t, fa, Options{Lang: "pl", Rate: rate}), "1 EUR = 4,2815 PLN", "tabela 252/A/NBP/2026 z dnia 30.12.2026", "8 220,48 PLN")
	manual := render(t, fa, Options{Lang: "en", Rate: &Rate{Value: decimal.RequireFromString("4.3")}})
	expect(t, manual, "1 EUR = 4,3000 PLN")
	reject(t, manual, "National Bank")
	// wersja bez przeliczenia nie pokazuje też kursu
	reject(t, render(t, fa, Options{Lang: "en", Rate: rate, HideRate: true}), "PLN")

	// faktura poza KSeF nie ma kursu w XML
	fa.Fa.FaWiersz[0].KursWaluty = ""
	reject(t, render(t, fa, Options{Lang: "en"}), "PLN")

	// polski VAT w walucie: kurs i podatek w złotych są w XML, więc PDF pokazuje je zawsze
	fa = golden(t, "DOMESTIC_VAT")
	fa.Fa.KodWaluty, fa.Fa.P14_1W, fa.Fa.FaWiersz[0].KursWaluty = "EUR", "1890.71", "4.2815"
	for _, o := range []Options{{Lang: "en"}, {Lang: "en", Rate: rate, HideRate: true}} {
		text := render(t, fa, o)
		expect(t, text, "1 EUR = 4,2815 PLN", "VAT in PLN", "1 890,71")
		reject(t, text, "Net amount in PLN")
	}
}

func TestAnnotationsAndOptionalFields(t *testing.T) {
	fa := golden(t, "DOMESTIC_VAT")
	fa.Fa.Adnotacje.P16, fa.Fa.Adnotacje.P17, fa.Fa.Adnotacje.P18A, fa.Fa.Adnotacje.P23 = "1", "1", "1", "1"
	fa.Podmiot2.JST, fa.Podmiot2.GV, fa.Podmiot2.NrKlienta = "1", "1", "K-77"
	fa.Fa.Platnosc.Zaplacono, fa.Fa.Platnosc.DataZaplaty = "1", "2026-12-24"
	fa.Fa.DodatkowyOpis = []fa3.DodatkowyOpis{{Klucz: "Zamówienie", Wartosc: "PO-123"}, {NrWiersza: "2", Klucz: "Kolor", Wartosc: "czarny"}}
	fa.Fa.FaWiersz[0].PKWiU, fa.Fa.FaWiersz[0].CN, fa.Fa.FaWiersz[0].GTU = "62.01.11.0", "8471", "GTU_12"
	expect(t, render(t, fa, Options{Lang: "pl"}), "metoda kasowa", "samofakturowanie", "mechanizm podzielonej płatności", "VAT: Faktura WE uproszczona",
		"jednostki podrzędnej JST", "członka grupy VAT", "K-77", "Zapłacono", "24.12.2026", "Zamówienie", "PO-123", "Kolor (poz. 2)", "czarny",
		"PKWiU 62.01.11.0", "CN 8471", "GTU_12")
}

// extremeInvoice: 500 pozycji i najdłuższe dozwolone dane.
func extremeInvoice(t *testing.T) fa3.Faktura {
	t.Helper()
	fa := golden(t, "EU_SERVICES_REVERSE_CHARGE")
	long := strings.Repeat("Bardzo długa nazwa usługi ", 19)
	row := fa.Fa.FaWiersz[0]
	fa.Fa.FaWiersz = nil
	for i := range 500 {
		row.P7 = "Pozycja-" + decimal.NewFromInt(int64(i)).String() + "-koniec"
		if i%50 == 0 {
			row.P7 = long + row.P7
		}
		fa.Fa.FaWiersz = append(fa.Fa.FaWiersz, row)
	}
	unbroken := strings.Repeat("W", 512)
	fa.Podmiot1.DaneIdentyfikacyjne.Nazwa, fa.Podmiot1.Adres.AdresL1, fa.Podmiot1.Adres.AdresL2 = unbroken, unbroken, unbroken
	fa.Podmiot2.DaneIdentyfikacyjne.Nazwa, fa.Podmiot2.Adres.AdresL1, fa.Podmiot2.Adres.AdresL2 = unbroken, unbroken, unbroken
	fa.Fa.P2 = strings.Repeat("9", 256)
	return fa
}

// Długie i nietypowe dane nie mogą zepsuć układu ani zgubić pozycji.
func TestExtremeContent(t *testing.T) {
	text := render(t, extremeInvoice(t), Options{Lang: "en", Second: "pl", Ksef: &Ksef{ksefNumber, qrURL}})
	for i := range 500 {
		if !strings.Contains(squash(text), "Pozycja-"+decimal.NewFromInt(int64(i)).String()+"-koniec") {
			t.Fatalf("zgubiona pozycja %d", i)
		}
	}
	if n := strings.Count(squash(text), "W"); n < 6*512 {
		t.Errorf("ucięte dane stron faktury: %d", n)
	}
}

func TestUnsupportedCharacters(t *testing.T) {
	fa := golden(t, "EU_SERVICES_REVERSE_CHARGE")
	// ě zapisane jako e + haczyk, emoji spoza podstawowej płaszczyzny i chiński
	fa.Podmiot2.DaneIdentyfikacyjne.Nazwa = "Ne\u030cmec 😀 李 (x) \\ \U00010000"
	expect(t, render(t, fa, Options{Lang: "en"}), "Němec □ □ (x) \\ □")
	missing, err := Missing(fa.Podmiot2.DaneIdentyfikacyjne.Nazwa + " Zażółć gęślą jaźń ěščřžýáíéůú ßäöüñç €№ ελληνικά кириллица")
	if err != nil || missing != "😀李\U00010000" {
		t.Errorf("%q %v", missing, err)
	}
}

func TestNumbers(t *testing.T) {
	for _, c := range []struct {
		in     string
		places int32
		want   string
	}{
		{"1920", 2, "1 920,00"}, {"1920.00", 2, "1 920,00"}, {"10.50", 2, "10,50"}, {"0", 2, "0,00"}, {"-1234567.5", 2, "-1 234 567,50"},
		{"5.5", 0, "5,5"}, {"24", 0, "24"}, {"99.99999999", 2, "99,99999999"}, {"999", 2, "999,00"},
	} {
		want := strings.ReplaceAll(c.want, " ", "\u00a0")
		for _, lang := range Languages {
			tr, err := newTr(lang)
			if err != nil {
				t.Fatal(err)
			}
			if got := tr.number(decimal.RequireFromString(c.in), c.places); got != want {
				t.Errorf("%s %s: %q, oczekiwano %q", lang, c.in, got, want)
			}
		}
	}
}

// Każdy język musi mieć te same klucze i tłumaczenia wszystkich słowników.
func TestTranslationsAreComplete(t *testing.T) {
	base, err := loadLocale("pl")
	if err != nil {
		t.Fatal(err)
	}
	for _, lang := range Languages {
		l, err := loadLocale(lang)
		if err != nil {
			t.Fatal(err)
		}
		if a, b := slices.Sorted(maps.Keys(base.Texts)), slices.Sorted(maps.Keys(l.Texts)); !slices.Equal(a, b) {
			t.Errorf("%s: inne klucze tekstów\n%v\n%v", lang, a, b)
		}
		for _, r := range model.VatRates {
			if l.VatRates[r.Code] == "" {
				t.Errorf("%s: brak stawki %s", lang, r.Code)
			}
		}
		for _, u := range model.Units {
			if l.Units[u] == "" {
				t.Errorf("%s: brak jednostki %s", lang, u)
			}
		}
		for _, m := range model.PaymentMethods {
			if l.PaymentMethods[m.Code] == "" {
				t.Errorf("%s: brak formy płatności %s", lang, m.Code)
			}
		}
		for _, dict := range []map[string]string{l.Texts, l.VatRates, l.Units, l.PaymentMethods} {
			for key, text := range dict {
				if missing, err := Missing(text); err != nil || missing != "" || strings.TrimSpace(text) == "" {
					t.Errorf("%s %s: pusty tekst albo znaki spoza czcionki %q %v", lang, key, missing, err)
				}
			}
		}
	}
	if _, err := newTr("../../x"); err == nil {
		t.Error("nieznany język musi być błędem")
	}
}

// go test ./internal/pdf -run Sample zapisuje przykłady do katalogu PDF_SAMPLES.
func TestSample(t *testing.T) {
	dir := os.Getenv("PDF_SAMPLES")
	if dir == "" {
		t.Skip("ustaw PDF_SAMPLES, aby zapisać przykładowe pliki")
	}
	rate := &Rate{Value: decimal.RequireFromString("4.2815"), Table: "252/A/NBP/2026", Date: "2026-12-30"}
	for name, o := range map[string]Options{
		"en": {Lang: "en", Rate: rate}, "pl": {Lang: "pl", Rate: rate}, "cs": {Lang: "cs", Rate: rate}, "en-pl": {Lang: "en", Second: "pl", Rate: rate},
	} {
		o.Ksef = &Ksef{ksefNumber, qrURL}
		data, err := Render(golden(t, "EU_SERVICES_REVERSE_CHARGE"), o)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name+".pdf"), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for name, fa := range map[string]fa3.Faktura{"krajowa": golden(t, "DOMESTIC_VAT"), "skrajna": extremeInvoice(t)} {
		data, err := Render(fa, Options{Lang: "pl"})
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name+".pdf"), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

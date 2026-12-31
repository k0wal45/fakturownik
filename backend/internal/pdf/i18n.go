package pdf

import (
	"embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/k0wal45/fakturownik/internal/model"
)

// Languages to języki, w których umiemy zrobić PDF.
var Languages = []string{"en", "pl", "cs"}

//go:embed i18n/*.json
var localeFiles embed.FS

type locale struct {
	lang           string
	DateFormat     string            `json:"dateFormat"`
	Texts          map[string]string `json:"texts"`
	VatRates       map[string]string `json:"vatRates"`
	Units          map[string]string `json:"units"`
	Countries      map[string]string `json:"countries"` // nazwy inne niż w model.CountryName
	PaymentMethods map[string]string `json:"paymentMethods"`
}

func loadLocale(lang string) (locale, error) {
	l := locale{lang: lang}
	if !slices.Contains(Languages, lang) {
		return l, fmt.Errorf("nieobsługiwany język PDF: %q", lang)
	}
	data, err := localeFiles.ReadFile("i18n/" + lang + ".json")
	if err != nil {
		return l, err
	}
	return l, json.Unmarshal(data, &l)
}

// Zapis liczb jest wspólny dla wszystkich języków: "1 920,00".
const (
	decimalSeparator   = ","
	thousandsSeparator = "\u00a0" // twarda spacja: kwota nie może się podzielić na dwie linie
)

// tr tłumaczy na jeden albo dwa języki. Zapis dat wyznacza pierwszy.
type tr []locale

func newTr(langs ...string) (tr, error) {
	var t tr
	for _, lang := range langs {
		l, err := loadLocale(lang)
		if err != nil {
			return nil, err
		}
		t = append(t, l)
	}
	return t, nil
}

// each zbiera tłumaczenia bez powtórzeń ("SWIFT/BIC" nie ma dwóch wersji).
func (t tr) each(f func(l locale) string) []string {
	var out []string
	for _, l := range t {
		if s := f(l); !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

// text to krótka etykieta: "Seller / Sprzedawca".
func (t tr) text(key string) string {
	return strings.Join(t.each(func(l locale) string { return l.Texts[key] }), " / ")
}

// lines to dłuższy tekst: każdy język osobno. args to pary nazwa, wartość.
func (t tr) lines(key string, args ...string) []string {
	r := strings.NewReplacer(args...)
	return t.each(func(l locale) string { return r.Replace(l.Texts[key]) })
}

func (t tr) vatRate(code string) string {
	return strings.Join(t.each(func(l locale) string { return known(l.VatRates, code) }), " / ")
}

// unit tłumaczy jednostki ze słownika; własne jednostki użytkownika zostają bez zmian.
func (t tr) unit(unit string) string {
	return strings.Join(t.each(func(l locale) string { return known(l.Units, unit) }), " / ")
}

func (t tr) paymentMethod(code string) string {
	return strings.Join(t.each(func(l locale) string { return known(l.PaymentMethods, code) }), " / ")
}

func (t tr) country(code string) string {
	return strings.Join(t.each(func(l locale) string {
		if name, ok := l.Countries[code]; ok {
			return name
		}
		return model.CountryName(code, l.lang)
	}), " / ")
}

func known(dict map[string]string, key string) string {
	if v, ok := dict[key]; ok {
		return v
	}
	return key
}

func (t tr) date(iso string) string {
	d, err := time.Parse(time.DateOnly, iso)
	if err != nil {
		return iso
	}
	return d.Format(t[0].DateFormat)
}

// number zapisuje liczbę z co najmniej places miejscami po przecinku, bez zaokrąglania.
func (t tr) number(d decimal.Decimal, places int32) string {
	s := d.String() // bez końcowych zer, także gdy zapisano "1920.00"
	if _, fraction, _ := strings.Cut(s, "."); len(fraction) < int(places) {
		s = d.StringFixed(places)
	}
	sign := ""
	if strings.HasPrefix(s, "-") {
		sign, s = "-", s[1:]
	}
	whole, fraction, hasFraction := strings.Cut(s, ".")
	var b strings.Builder
	b.WriteString(sign)
	for i, digit := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteString(thousandsSeparator)
		}
		b.WriteRune(digit)
	}
	if hasFraction {
		b.WriteString(decimalSeparator + fraction)
	}
	return b.String()
}

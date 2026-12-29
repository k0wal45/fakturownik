package calc

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/k0wal45/fakturownik/internal/model"
)

func item(qty, price, rate string) model.Item {
	return model.Item{Quantity: qty, UnitPrice: price, VatRate: rate}
}

func rate(s string) *decimal.Decimal {
	d := decimal.RequireFromString(s)
	return &d
}

func TestLineRounding(t *testing.T) {
	for _, tc := range []struct{ qty, price, want string }{
		{"24", "80.00", "1920.00"},
		{"5.5", "10.01", "55.06"},      // 55.055 → połówka w górę
		{"1", "0.005", "0.01"},         // dokładnie pół grosza
		{"1", "0.00499999", "0.00"},    // tuż poniżej połówki
		{"3", "33.33333333", "100.00"}, // 8 miejsc ceny
		{"0.333333", "3", "1.00"},      // 6 miejsc ilości
		{"1.005", "1", "1.01"},         // float64 dałby 1.00
		{"1", "0", "0.00"},             // pozycja bezpłatna
		{"999999999", "1", "999999999.00"},
	} {
		res, err := Compute([]model.Item{item(tc.qty, tc.price, "np II")}, nil)
		if err != nil {
			t.Fatalf("%s × %s: %v", tc.qty, tc.price, err)
		}
		if got := res.LineNet[0].String(); got != tc.want {
			t.Errorf("%s × %s = %s, oczekiwano %s", tc.qty, tc.price, got, tc.want)
		}
	}
}

// VAT liczymy od sumy netto w stawce, a nie jako sumę VAT z pozycji.
func TestVatFromTotal(t *testing.T) {
	items := []model.Item{item("1", "0.02", "23"), item("1", "0.02", "23"), item("1", "0.02", "23")}
	res, err := Compute(items, nil)
	if err != nil {
		t.Fatal(err)
	}
	// od sumy: 0.06 × 23% = 0.0138 → 0.01; z pozycji byłoby 3 × 0.00 = 0.00
	if res.VAT.String() != "0.01" || res.Gross.String() != "0.07" {
		t.Fatalf("VAT %s, brutto %s", res.VAT, res.Gross)
	}
}

func TestVatHalfUp(t *testing.T) {
	res, err := Compute([]model.Item{item("1", "0.50", "23")}, nil) // 0.115 → 0.12
	if err != nil {
		t.Fatal(err)
	}
	if res.VAT.String() != "0.12" {
		t.Fatalf("0.115 powinno dać 0.12, jest %s", res.VAT)
	}
}

func TestGroupsByRate(t *testing.T) {
	res, err := Compute([]model.Item{
		item("1", "100", "zw"), item("2", "50", "8"), item("1", "200", "23"), item("1", "10.10", "23"), item("1", "5", "5"),
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []struct{ rate, net, vat string }{
		{"23", "210.10", "48.32"}, {"8", "100.00", "8.00"}, {"5", "5.00", "0.25"}, {"zw", "100.00", "0.00"},
	}
	if len(res.Groups) != len(want) {
		t.Fatalf("grupy: %+v", res.Groups)
	}
	for i, w := range want {
		g := res.Groups[i]
		if g.Rate != w.rate || g.Net.String() != w.net || g.VAT.String() != w.vat {
			t.Errorf("grupa %d: %s %s %s, oczekiwano %+v", i, g.Rate, g.Net, g.VAT, w)
		}
	}
	if res.Net.String() != "415.10" || res.VAT.String() != "56.57" || res.Gross.String() != "471.67" {
		t.Fatalf("sumy: %s %s %s", res.Net, res.VAT, res.Gross)
	}
	if res.VATPLN != nil || res.NetPLN != nil {
		t.Fatal("bez kursu nie powinno być przeliczenia na PLN")
	}
}

// Kwoty z oficjalnego przykładu 20 (faktura krajowa w EUR, kurs 4.5005).
func TestOfficialExample20(t *testing.T) {
	res, err := Compute([]model.Item{
		item("10", "406", "23"), item("20", "250", "23"), item("15", "300", "23"),
	}, rate("4.5005"))
	if err != nil {
		t.Fatal(err)
	}
	g := res.Groups[0]
	if g.Net.String() != "13560.00" || g.VAT.String() != "3118.80" || res.Gross.String() != "16678.80" {
		t.Fatalf("P_13_1 %s, P_14_1 %s, P_15 %s", g.Net, g.VAT, res.Gross)
	}
	if g.VATPLN == nil || g.VATPLN.String() != "14036.16" {
		t.Fatalf("P_14_1W: %v, oczekiwano 14036.16", g.VATPLN)
	}
}

func TestPlnConversionWithoutVat(t *testing.T) {
	res, err := Compute([]model.Item{item("24", "80", "np II")}, rate("4.2815"))
	if err != nil {
		t.Fatal(err)
	}
	if res.NetPLN.String() != "8220.48" {
		t.Fatalf("netto w PLN: %s", res.NetPLN)
	}
	if res.VATPLN != nil || res.Groups[0].VATPLN != nil {
		t.Fatal("np II nie ma VAT do przeliczenia")
	}
}

func TestLimitsAndInvalidData(t *testing.T) {
	if _, err := Compute([]model.Item{item("999999999", "999999999", "23")}, nil); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("oczekiwano ErrTooLarge, jest %v", err)
	}
	for _, it := range []model.Item{item("0", "1", "23"), item("1", "1e9", "23"), item("1", "1", "99")} {
		if _, err := Compute([]model.Item{it}, nil); err == nil {
			t.Errorf("%+v powinno dać błąd", it)
		}
	}
}

func TestMoneyJSON(t *testing.T) {
	b, err := json.Marshal(money(decimal.RequireFromString("1920")))
	if err != nil || string(b) != `"1920.00"` {
		t.Fatalf("%s %v", b, err)
	}
}

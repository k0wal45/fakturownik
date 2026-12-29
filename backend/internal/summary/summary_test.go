package summary

import (
	"bytes"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/k0wal45/fakturownik/internal/fa3"
)

type inv struct {
	number, issued, sold, periodTo string
	country, vat                   string
	currency, rate, saved          string
	services, goods, domestic      string // P_13_9, P_13_6_2, P_13_1
	triangular                     bool
}

func sources(list ...inv) (out []Source) {
	for n, v := range list {
		var f fa3.Faktura
		f.Podmiot2.DaneIdentyfikacyjne.Nazwa = "Nabywca " + v.vat
		f.Podmiot2.DaneIdentyfikacyjne.KodUE, f.Podmiot2.DaneIdentyfikacyjne.NrVatUE = v.country, v.vat
		f.Fa.P2, f.Fa.P1, f.Fa.P6, f.Fa.KodWaluty = v.number, v.issued, v.sold, v.currency
		if v.periodTo != "" {
			f.Fa.OkresFa = &fa3.OkresFa{Od: "2026-11-23", Do: v.periodTo}
		}
		f.Fa.P13_9, f.Fa.P13_6_2, f.Fa.P13_1 = v.services, v.goods, v.domestic
		f.Fa.FaWiersz = []fa3.FaWiersz{{KursWaluty: v.rate}}
		if v.triangular {
			f.Fa.Adnotacje.P23 = "1"
		}
		out = append(out, Source{ID: int64(n + 1), Doc: f, Rate: v.saved})
	}
	return out
}

func compute(t *testing.T, month string, costs []CostSum, list ...inv) Report {
	t.Helper()
	m, err := time.Parse("2006-01", month)
	if err != nil {
		t.Fatal(err)
	}
	r, err := Compute(m, sources(list...), costs)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func numbers(r Report) (out []string) {
	for _, v := range r.Invoices {
		out = append(out, v.Number)
	}
	return out
}

func TestMonthIsTheSaleMonth(t *testing.T) {
	list := []inv{
		{number: "styczniowa za grudzień", issued: "2027-01-05", sold: "2026-12-31", currency: "PLN", domestic: "100"},
		{number: "okres do 31.12", issued: "2027-01-02", periodTo: "2026-12-31", currency: "PLN", domestic: "10"},
		{number: "bez P_6", issued: "2026-12-07", currency: "PLN", domestic: "1"}, // P_6 pominięte, bo równe P_1
		{number: "usługa w styczniu", issued: "2026-12-30", sold: "2027-01-02", currency: "PLN", domestic: "1000"},
	}
	december, january := compute(t, "2026-12", nil, list...), compute(t, "2027-01", nil, list...)
	if got := numbers(december); !slices.Equal(got, []string{"bez P_6", "styczniowa za grudzień", "okres do 31.12"}) || december.Revenue != "111.00" {
		t.Errorf("grudzień: %v %s", got, december.Revenue)
	}
	if got := numbers(january); !slices.Equal(got, []string{"usługa w styczniu"}) || january.Revenue != "1000.00" {
		t.Errorf("styczeń: %v %s", got, january.Revenue)
	}
	if v := december.Invoices[0]; v.Rate != "" || v.NetPLN == nil || *v.NetPLN != "1.00" || v.Net != "1.00" {
		t.Errorf("faktura w złotych nie jest przeliczana: %+v", v)
	}
}

func TestVATUE(t *testing.T) {
	r := compute(t, "2026-12", nil,
		inv{number: "1", issued: "2026-12-31", periodTo: "2026-12-31", country: "CZ", vat: "12345678", currency: "EUR", rate: "4.2815", services: "1920.00"}, // 8220.48
		inv{number: "2", issued: "2026-12-31", sold: "2026-12-20", country: "CZ", vat: "12345678", currency: "PLN", services: "100.02"},                      // razem 8320.50
		inv{number: "3", issued: "2026-12-31", sold: "2026-12-20", country: "DE", vat: "123456789", currency: "EUR", rate: "4", services: "10", goods: "20"},
		inv{number: "4", issued: "2026-12-31", sold: "2026-12-20", country: "DE", vat: "123456789", currency: "EUR", rate: "4", goods: "5", triangular: true},
		inv{number: "krajowa", issued: "2026-12-31", sold: "2026-12-20", currency: "PLN", domestic: "500"},
	)
	want := []VATUERow{
		{"CZ", "12345678", Services, false, "8321"},
		{"DE", "123456789", Services, false, "40"},
		{"DE", "123456789", Goods, false, "80"},
		{"DE", "123456789", Goods, true, "20"},
	}
	if !slices.Equal(r.VATUE, want) {
		t.Errorf("%+v", r.VATUE)
	}
	if r.VATUEDeadline != "2027-01-25" || r.Revenue != "8960.50" {
		t.Errorf("termin %s, przychód %s", r.VATUEDeadline, r.Revenue)
	}
}

// WDT z grudnia z fakturą ze stycznia: przychód w grudniu, VAT-UE za styczeń.
func TestWDTMonth(t *testing.T) {
	wdt := inv{number: "1", issued: "2027-01-05", sold: "2026-12-10", country: "DE", vat: "123456789", currency: "EUR", rate: "4", goods: "100"}
	december, january := compute(t, "2026-12", nil, wdt), compute(t, "2027-01", nil, wdt)
	if len(december.Invoices) != 1 || len(december.VATUE) != 0 {
		t.Errorf("grudzień: %+v", december)
	}
	if len(january.Invoices) != 0 || len(january.VATUE) != 1 || january.VATUE[0].Total != "400" {
		t.Errorf("styczeń: %+v", january)
	}
	// faktury nie było do 15 stycznia: obowiązek powstał właśnie wtedy
	wdt.issued = "2027-02-20"
	if r := compute(t, "2027-01", nil, wdt); len(r.VATUE) != 1 {
		t.Errorf("spóźniona faktura: %+v", r.VATUE)
	}
}

func TestMissingRate(t *testing.T) {
	r := compute(t, "2026-12", nil,
		inv{number: "bez kursu", issued: "2026-12-20", country: "CZ", vat: "12345678", currency: "EUR", services: "100"},
		inv{number: "kurs spoza XML", issued: "2026-12-20", country: "CZ", vat: "12345678", currency: "EUR", services: "100", saved: "4.2"},
	)
	if r.MissingRates != 1 || r.VATUEMissing != 1 || r.Invoices[0].NetPLN != nil || r.Revenue != "420.00" || r.VATUE[0].Total != "420" {
		t.Errorf("%+v", r)
	}
	mixed := sources(inv{number: "1", issued: "2026-12-20", currency: "EUR", rate: "4.2", services: "100"})
	mixed[0].Doc.Fa.FaWiersz = append(mixed[0].Doc.Fa.FaWiersz, fa3.FaWiersz{KursWaluty: "4.3"})
	if r, err := Compute(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), mixed, nil); err != nil || r.MissingRates != 1 {
		t.Errorf("różne kursy w pozycjach: %+v %v", r, err)
	}
}

func TestDeadline(t *testing.T) {
	for month, want := range map[string]string{
		"2026-11": "2026-12-28", // 25.12 to święto, dalej sobota i niedziela
		"2026-12": "2027-01-25",
		"2026-03": "2026-04-27", // sobota
		"2027-11": "2027-12-27", // 25.12 to sobota
	} {
		m, _ := time.Parse("2006-01", month)
		if got := Deadline(m).Format(time.DateOnly); got != want {
			t.Errorf("%s: %s, oczekiwano %s", month, got, want)
		}
	}
}

func TestIncomeAndCSV(t *testing.T) {
	r := compute(t, "2026-12", []CostSum{{"Sprzęt", 200050}, {"Biuro", 1}},
		inv{number: "1/12/2026", issued: "2026-12-20", country: "BE", vat: "0123456789", currency: "EUR", rate: "4.2815", services: "100.5"},
		inv{number: `2;"3`, issued: "2026-12-21", country: "BE", vat: "0123456789", currency: "EUR", services: "1"})
	if r.Revenue != "430.29" || r.CostsTotal != "2000.51" || r.Income != "-1570.22" {
		t.Fatalf("%+v", r)
	}
	r.Invoices[1].Buyer = "=1+1" // treść faktury nie może działać jak formuła
	var buf bytes.Buffer
	if err := r.WriteCSV(&buf, "pl"); err != nil {
		t.Fatal(err)
	}
	got := buf.String()
	if !strings.HasPrefix(got, "\uFEFFPodsumowanie miesiąca;2026-12\r\n") {
		t.Errorf("początek pliku: %q", got[:40])
	}
	for _, line := range []string{
		`"=""1/12/2026""";Nabywca 0123456789;2026-12-20;100,50;EUR;4,2815;430,29`,
		`"=""2;""""3""";'=1+1;2026-12-21;1,00;EUR;;brak kursu`,
		"Suma;;;;;;430,29",
		"VAT-UE;termin;2027-01-25",
		"BE;BE0123456789;usługi;430",
		"Sprzęt;2000,50",
		"Dochód orientacyjny – bez korekt i składek ZUS;-1570,22",
	} {
		if !strings.Contains(got, line+"\r\n") {
			t.Errorf("brak wiersza %q w:\n%s", line, got)
		}
	}
	buf.Reset()
	if err := r.WriteCSV(&buf, "en"); err != nil || !strings.Contains(buf.String(), "supply") && !strings.Contains(buf.String(), "services") {
		t.Errorf("wersja angielska: %v", err)
	}
}

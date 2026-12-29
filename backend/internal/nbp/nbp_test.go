package nbp

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/k0wal45/fakturownik/internal/model"
)

// tabele z końca grudnia 2026: przerwa świąteczna 24–27 grudnia
var tables = []struct{ date, no, mid string }{
	{"2026-12-21", "247/A/NBP/2026", "4.4290"}, {"2026-12-22", "248/A/NBP/2026", "4.4316"}, {"2026-12-23", "249/A/NBP/2026", "4.4388"},
	{"2026-12-28", "250/A/NBP/2026", "4.4261"}, {"2026-12-29", "251/A/NBP/2026", "4.4313"},
	// dalsze tabele są zmyślone
	{"2026-12-30", "252/A/NBP/2026", "4.4350"}, {"2026-12-31", "253/A/NBP/2026", "4.4400"}, {"2027-01-04", "1/A/NBP/2027", "4.4500"}, {"2027-01-05", "2/A/NBP/2027", "4.4600"},
	{"2027-11-08", "215/A/NBP/2027", "4.5000"}, {"2027-11-09", "216/A/NBP/2027", "4.5100"}, {"2027-11-10", "217/A/NBP/2027", "4.5200"},
}

// fakeNBP naśladuje prawdziwe API: 400 dla zakresu w przyszłość, 404 bez danych,
// 403 dla domyślnego klienta Go.
func fakeNBP(t *testing.T, today *string, published *string) (*httptest.Server, *int) {
	t.Helper()
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if strings.HasPrefix(r.UserAgent(), "Go-http-client/") {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		p := strings.Split(strings.Trim(r.URL.Path, "/"), "/") // exchangerates/rates/a/EUR/od/do
		from, to := p[4], p[5]
		if to > *today {
			http.Error(w, "400 BadRequest - Błędny zakres dat", http.StatusBadRequest)
			return
		}
		var rows []string
		for _, e := range tables {
			if e.date >= from && e.date <= to && e.date <= *published {
				rows = append(rows, fmt.Sprintf(`{"no":%q,"effectiveDate":%q,"mid":%s}`, e.no, e.date, e.mid))
			}
		}
		if len(rows) == 0 {
			http.Error(w, "404 NotFound", http.StatusNotFound)
			return
		}
		fmt.Fprintf(w, `{"table":"A","currency":"euro","code":%q,"rates":[%s]}`, p[3], strings.Join(rows, ","))
	}))
	t.Cleanup(srv.Close)
	return srv, &calls
}

func TestRateBefore(t *testing.T) {
	for _, tc := range []struct {
		name, day, today, published, wantDate string
		provisional                           bool
	}{
		{"dzień po zwykłym dniu roboczym", "2026-12-23", "2026-12-29", "2026-12-29", "2026-12-22", false},
		{"tabela z tego samego dnia się nie liczy", "2026-12-28", "2026-12-29", "2026-12-29", "2026-12-23", false},
		{"weekend i święta", "2026-12-27", "2026-12-29", "2026-12-29", "2026-12-23", false},
		{"faktura na jutro, tabela już jest", "2026-12-30", "2026-12-29", "2026-12-29", "2026-12-29", false},
		{"faktura na jutro, dzisiejszej tabeli brak", "2026-12-30", "2026-12-29", "2026-12-28", "2026-12-28", true},
		{"faktura na pojutrze", "2026-12-31", "2026-12-29", "2026-12-29", "2026-12-29", true},
		{"faktura za rok", "2027-12-31", "2026-12-29", "2026-12-29", "2026-12-29", true},
	} {
		srv, _ := fakeNBP(t, &tc.today, &tc.published)
		q, err := New(srv.URL, time.Now).Before(t.Context(), "EUR", tc.day, tc.today)
		if err != nil {
			t.Errorf("%s: %v", tc.name, err)
			continue
		}
		if q.Date != tc.wantDate || q.Provisional != tc.provisional {
			t.Errorf("%s: %+v, oczekiwano %s, tymczasowy=%v", tc.name, q, tc.wantDate, tc.provisional)
		}
	}
}

// Kurs zależy od dnia wykonania, a nie wystawienia.
func TestRateForInvoiceDates(t *testing.T) {
	period := func(issued, to string) model.Invoice {
		return model.Invoice{IssueDate: issued, SaleDateMode: model.Period, PeriodTo: to, Items: []model.Item{{VatRate: model.RateNpII}}}
	}
	single := func(issued, sold, rate string) model.Invoice {
		return model.Invoice{IssueDate: issued, SaleDateMode: model.SingleDate, SaleDate: sold, Items: []model.Item{{VatRate: rate}}}
	}
	for _, tc := range []struct {
		name, today string
		inv         model.Invoice
		want        string
		provisional bool
	}{
		{"usługa 31.12, faktura 5.01", "2027-01-05", single("2027-01-05", "2026-12-31", model.RateNpII), "2026-12-30", false},
		{"ta sama usługa, faktura 4.01", "2027-01-05", single("2027-01-04", "2026-12-31", model.RateNpII), "2026-12-30", false},
		{"okres kończący się w sobotę 2.01", "2027-01-05", period("2027-01-05", "2027-01-02"), "2026-12-31", false},
		{"dzień przed usługą jest świętem", "2027-11-12", single("2027-11-12", "2027-11-12", model.RateNpII), "2027-11-10", false},
		{"usługa w poniedziałek po świętach", "2026-12-29", single("2026-12-29", "2026-12-28", model.RateNpII), "2026-12-23", false},
		{"faktura przed końcem okresu", "2026-12-29", period("2026-12-29", "2026-12-31"), "2026-12-28", false},
		{"WDT z grudnia, faktura 5.01", "2027-01-05", single("2027-01-05", "2026-12-10", model.RateWDT), "2027-01-04", false},
		{"faktura na przyszły dzień", "2026-12-29", single("2026-12-31", "2026-12-31", model.RateNpII), "2026-12-29", true},
	} {
		srv, _ := fakeNBP(t, &tc.today, &tc.today)
		q, err := New(srv.URL, time.Now).Before(t.Context(), "EUR", tc.inv.RateReference().Date, tc.today)
		if err != nil || q.Date != tc.want || q.Provisional != tc.provisional {
			t.Errorf("%s: %+v %v, oczekiwano %s, tymczasowy=%v", tc.name, q, err, tc.want, tc.provisional)
		}
	}
}

// Przed świętem ostatnia tabela jest już ostateczna: w dzień wolny nowej nie będzie.
func TestHolidayIsNotProvisional(t *testing.T) {
	if workingDayAhead("2027-11-10", "2027-11-11", "2027-11-10") {
		t.Error("11 listopada nie ma tabeli")
	}
	if !workingDayAhead("2027-11-10", "2027-11-12", "2027-11-11") {
		t.Error("12 listopada tabela będzie")
	}
}

func TestWeekendIsNotProvisional(t *testing.T) {
	// piątek po ogłoszeniu tabeli: do poniedziałku nowej nie będzie
	if workingDayAhead("2026-12-18", "2026-12-20", "2026-12-18") {
		t.Error("piątkowy kurs na poniedziałek jest ostateczny")
	}
}

func TestCache(t *testing.T) {
	today, published := "2026-12-29", "2026-12-28"
	srv, calls := fakeNBP(t, &today, &published)
	now := time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC)
	c := New(srv.URL, func() time.Time { return now })
	get := func(day string) Quote {
		t.Helper()
		q, err := c.Before(t.Context(), "EUR", day, today)
		if err != nil {
			t.Fatal(err)
		}
		return q
	}
	get("2026-12-28")
	get("2026-12-28")
	if *calls != 1 {
		t.Fatalf("ostateczny kurs powinien być pobrany raz, jest %d", *calls)
	}
	if q := get("2026-12-30"); !q.Provisional {
		t.Fatalf("kurs powinien być tymczasowy: %+v", q)
	}
	published = "2026-12-29"
	now = now.Add(provisionalTTL + time.Second)
	if q := get("2026-12-30"); q.Provisional || q.Rate != "4.4313" {
		t.Fatalf("po publikacji tabeli: %+v", q)
	}
}

func TestErrors(t *testing.T) {
	today, published := "2026-12-29", "2026-12-29"
	srv, calls := fakeNBP(t, &today, &published)
	c := New(srv.URL, time.Now)
	for _, currency := range []string{"PLN", "XXX", "eur/../..", ""} {
		if _, err := c.Before(t.Context(), currency, today, today); !errors.Is(err, ErrCurrency) {
			t.Errorf("waluta %q: %v", currency, err)
		}
	}
	if *calls != 0 {
		t.Error("nieznana waluta nie może trafić do adresu URL")
	}
	if _, err := c.Before(t.Context(), "EUR", "2020-01-10", today); !errors.Is(err, ErrNoRate) {
		t.Errorf("brak danych: %v", err)
	}
	srv.Close()
	if _, err := c.Before(t.Context(), "EUR", "2026-12-23", today); !errors.Is(err, ErrUnavailable) {
		t.Errorf("NBP nie działa: %v", err)
	}
	for name, body := range map[string]string{
		"nie JSON":         "<html>",
		"kurs ujemny":      `{"code":"EUR","rates":[{"no":"1","effectiveDate":"2026-12-22","mid":-1}]}`,
		"inna waluta":      `{"code":"USD","rates":[{"no":"1","effectiveDate":"2026-12-22","mid":4}]}`,
		"zła data":         `{"code":"EUR","rates":[{"no":"1","effectiveDate":"x","mid":4}]}`,
		"wielki wykładnik": `{"code":"EUR","rates":[{"no":"1","effectiveDate":"2026-12-22","mid":1e999999999}]}`,
	} {
		bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, body) }))
		if _, err := New(bad.URL, time.Now).Before(t.Context(), "EUR", "2026-12-23", today); !errors.Is(err, ErrUnavailable) {
			t.Errorf("%s: %v", name, err)
		}
		bad.Close()
	}
}

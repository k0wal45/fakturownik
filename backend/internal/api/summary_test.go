package api

import (
	"strings"
	"testing"

	"github.com/k0wal45/fakturownik/internal/model"
	"github.com/k0wal45/fakturownik/internal/summary"
)

func TestSummary(t *testing.T) {
	e := newInvoiceEnv(t)
	inv := euInvoice() // okres 23.11–15.12, 1920 EUR po 4.2815
	e.create(inv)
	inv.Number, inv.PeriodTo, inv.IssueDate = "2/12/2026", "2026-11-30", "2026-12-10"
	november := e.create(inv)
	inv.Number, inv.Currency, inv.OutsideKsef, inv.ShowPlnConversion = "3/12/2026", "USD", true, false
	inv.PeriodTo = "2026-12-01"
	e.create(inv) // poza KSeF, a NBP „nie działa”, więc bez kursu
	if rec := e.do("POST", "/api/invoices?draft=true", inv); rec.Code != 201 {
		t.Fatalf("wersja robocza: %d", rec.Code)
	}
	e.addCost("2026-12-01", "Papier", "Biuro", 12050)
	e.addCost("2026-12-31", "Laptop", "Sprzęt", 300000)
	e.addCost("2027-01-01", "Styczeń", "Biuro", 100)

	r := call[summary.Report](e, "GET", "/api/summary?month=2026-12", nil, 200)
	if len(r.Invoices) != 2 || r.MissingRates != 1 || r.Revenue != "8220.48" || r.SellerPaysVAT {
		t.Fatalf("grudzień: %+v", r)
	}
	if len(r.VATUE) != 1 || r.VATUE[0] != (summary.VATUERow{Country: "CZ", Number: "12345678", Kind: summary.Services, Total: "8220"}) || r.VATUEMissing != 1 {
		t.Fatalf("VAT-UE: %+v", r.VATUE)
	}
	if r.CostsTotal != "3120.50" || len(r.Costs) != 2 || r.Costs[0].Category != "Sprzęt" || r.Income != "5099.98" {
		t.Fatalf("koszty i dochód: %+v", r)
	}
	r = call[summary.Report](e, "GET", "/api/summary?month=2026-11", nil, 200)
	if len(r.Invoices) != 1 || r.Invoices[0].ID != november.ID || r.VATUEDeadline != "2026-12-28" {
		t.Fatalf("listopad: %+v", r)
	}
	if r := call[summary.Report](e, "GET", "/api/summary", nil, 200); r.Month != "2026-12" {
		t.Fatalf("domyślnie bieżący miesiąc: %s", r.Month)
	}

	rec := e.do("GET", "/api/summary/csv?month=2026-12&lang=en", nil)
	if rec.Code != 200 || rec.Header().Get("Content-Disposition") != `attachment; filename="podsumowanie-2026-12.csv"` ||
		!strings.HasPrefix(rec.Body.String(), "\uFEFFMonth summary;2026-12") || !strings.Contains(rec.Body.String(), "8220,48") {
		t.Fatalf("CSV: %d %v %s", rec.Code, rec.Header(), rec.Body)
	}
	seller := testSeller()
	seller.VatStatus = model.ActiveVAT
	call[model.Seller](e, "PUT", "/api/seller", seller, 200)
	if r := call[summary.Report](e, "GET", "/api/summary", nil, 200); !r.SellerPaysVAT {
		t.Error("czynny podatnik VAT")
	}
	for _, path := range []string{"/api/summary?month=2026-13", "/api/summary/csv?month=x"} {
		if rec := e.do("GET", path, nil); rec.Code != 400 {
			t.Errorf("%s: %d", path, rec.Code)
		}
	}
	e.cookie = nil
	for _, path := range []string{"/api/summary", "/api/summary/csv"} {
		if rec := e.do("GET", path, nil); rec.Code != 401 {
			t.Errorf("bez logowania %s: %d", path, rec.Code)
		}
	}
}

// Podsumowanie czyta obowiązujący plik, czyli ten pobrany z KSeF.
func TestSummaryUsesKsefFile(t *testing.T) {
	e := newInvoiceEnv(t)
	v := e.create(euInvoice())
	changed := strings.ReplaceAll(e.xml(v.ID), "Example s.r.o.", "Zmieniona s.r.o.")
	if rec := e.upload(v.ID, map[string]string{"ksefNumber": testKsefNumber, "xml": changed}); rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	r := call[summary.Report](e, "GET", "/api/summary?month=2026-12", nil, 200)
	if len(r.Invoices) != 1 || r.Invoices[0].Buyer != "Zmieniona s.r.o." || r.Revenue != "8220.48" {
		t.Fatalf("%+v", r)
	}
}

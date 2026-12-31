package api

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/k0wal45/fakturownik/internal/model"
	"github.com/k0wal45/fakturownik/internal/store"
)

func langs(v invoiceView) []string {
	var out []string
	for _, f := range v.Files {
		out = append(out, f.Lang)
	}
	return out
}

func TestCreatePDF(t *testing.T) {
	e := newInvoiceEnv(t)
	v := e.create(euInvoice())
	path := invPath(v.ID, "/pdf")
	req := pdfRequest{Languages: []string{"en"}, IncludePolish: true, PlnConversion: []string{"en", "pl"}}
	expectError(t, "bez numeru KSeF", e.do("POST", path, toBody(t, req)), 409, "ksef_number_required")
	if rec := e.upload(v.ID, map[string]string{"ksefNumber": testKsefNumber}); rec.Code != 200 {
		t.Fatal(rec.Body)
	}
	for name, body := range map[string]string{
		"brak języka": `{"languages":[]}`, "zły język": `{"languages":["de"]}`, "ścieżka": `{"languages":["../pl"]}`,
	} {
		expectError(t, name, e.do("POST", path, body), 422, "languages")
	}
	expectError(t, "przeliczenie w pliku, który nie powstaje", e.do("POST", path, `{"languages":["en"],"plnConversion":["pl"]}`), 422, "plnConversion")
	got := call[invoiceView](e, "POST", path, req, 200)
	if got.Status != store.PDFGenerated || !slices.Equal(langs(got), []string{"en", "pl"}) || got.Files[0].URL != path+"/en" || len(got.Warnings) != 0 {
		t.Fatalf("%+v", got)
	}
	rec := e.do("GET", got.Files[0].URL, nil)
	if rec.Code != 200 || !bytes.HasPrefix(rec.Body.Bytes(), []byte("%PDF-")) || rec.Header().Get("Content-Type") != "application/pdf" ||
		rec.Header().Get("Content-Disposition") != `attachment; filename="FA_1-12-2026_en.pdf"` {
		t.Errorf("%d %v", rec.Code, rec.Header())
	}
	// kolejny język nie usuwa poprzednich
	got = call[invoiceView](e, "POST", path, pdfRequest{Languages: []string{"cs", "en"}, Bilingual: true}, 200)
	if !slices.Equal(langs(got), []string{"cs-pl", "en", "en-pl", "pl"}) {
		t.Errorf("%v", langs(got))
	}
	expectError(t, "nieznany plik", e.do("GET", path+"/cs", nil), 404, "not_found")
	expectError(t, "próba wyjścia poza katalog", e.do("GET", path+"/..%2f..%2fapp.db", nil), 404, "not_found")
	// zmiana numeru KSeF unieważnia PDF-y, bo mają stary numer i kod QR
	if rec := e.upload(v.ID, map[string]string{"ksefNumber": otherKsefNumber}); rec.Code != 200 {
		t.Fatal(rec.Body)
	}
	if got := call[invoiceView](e, "GET", invPath(v.ID, ""), nil, 200); len(got.Files) != 0 || got.Status != store.KsefNumberAdded {
		t.Errorf("%+v", got)
	}
}

// Podgląd działa przed wpisaniem numeru KSeF i niczego nie zapisuje.
func TestPreviewPDF(t *testing.T) {
	e := newInvoiceEnv(t)
	v := e.create(euInvoice())
	for _, lang := range []string{"pl", "en", "cs"} {
		rec := e.do("GET", invPath(v.ID, "/preview/"+lang), nil)
		if rec.Code != 200 || !bytes.HasPrefix(rec.Body.Bytes(), []byte("%PDF-")) || rec.Header().Get("Content-Type") != "application/pdf" ||
			rec.Header().Get("Content-Disposition") != `inline; filename="podglad_1-12-2026_`+lang+`.pdf"` {
			t.Errorf("%s: %d %v", lang, rec.Code, rec.Header())
		}
	}
	if got := call[invoiceView](e, "GET", invPath(v.ID, ""), nil, 200); got.Status != store.XMLGenerated || len(got.Files) != 0 {
		t.Errorf("podgląd zmienił fakturę: %+v", got)
	}
	expectError(t, "zły język", e.do("GET", invPath(v.ID, "/preview/de"), nil), 404, "not_found")
	expectError(t, "brak faktury", e.do("GET", invPath(999, "/preview/pl"), nil), 404, "not_found")
	draft := call[invoiceView](e, "POST", "/api/invoices?draft=true", model.Invoice{Number: "7/12/2026"}, 201)
	expectError(t, "wersja robocza", e.do("GET", invPath(draft.ID, "/preview/pl"), nil), 409, "draft")
}

func toBody(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestPDFOutsideKsef(t *testing.T) {
	e := newInvoiceEnv(t)
	inv := euInvoice()
	inv.OutsideKsef = true
	v := e.create(inv)
	got := call[invoiceView](e, "POST", invPath(v.ID, "/pdf"), pdfRequest{Languages: []string{"pl"}, IncludePolish: true}, 200)
	if !slices.Equal(langs(got), []string{"pl"}) || got.QRURL != "" {
		t.Errorf("%+v", got)
	}
	if rec := e.do("GET", got.Files[0].URL, nil); bytes.Contains(rec.Body.Bytes(), []byte("/Subtype /Image")) {
		t.Error("faktura poza KSeF nie może mieć kodu QR")
	}
	// poza KSeF fakturę nadal można poprawić; stary PDF znika
	if got := call[invoiceView](e, "PUT", invPath(v.ID, ""), inv, 200); len(got.Files) != 0 || got.Status != store.XMLGenerated {
		t.Errorf("%+v", got)
	}
	draft := call[invoiceView](e, "POST", "/api/invoices?draft=true", model.Invoice{Number: "7/12/2026"}, 201)
	expectError(t, "wersja robocza", e.do("POST", invPath(draft.ID, "/pdf"), `{"languages":["pl"]}`), 409, "draft")
	expectError(t, "brak faktury", e.do("POST", invPath(999, "/pdf"), `{"languages":["pl"]}`), 404, "not_found")
}

// Od 2027 r. PDF faktury poza KSeF wymaga potwierdzenia, także gdy ktoś ominie stronę.
func TestPDFOutsideKsefFrom2027(t *testing.T) {
	e := newInvoiceEnv(t)
	inv := euInvoice()
	inv.OutsideKsef, inv.ShowPlnConversion = true, false
	inv.IssueDate = "2026-12-31"
	req := pdfRequest{Languages: []string{"pl"}}
	call[invoiceView](e, "POST", invPath(e.create(inv).ID, "/pdf"), req, 200)

	inv.Number, inv.IssueDate = "1/01/2027", "2027-01-01"
	v := e.create(inv)
	expectError(t, "bez potwierdzenia", e.do("POST", invPath(v.ID, "/pdf"), req), 409, "outside_ksef_unconfirmed")
	req.OutsideConfirmed = true
	if got := call[invoiceView](e, "POST", invPath(v.ID, "/pdf"), req, 200); len(got.Files) != 1 {
		t.Errorf("%+v", got)
	}
}

func TestPDFRate(t *testing.T) {
	e := newInvoiceEnv(t)
	outside := func(number string, change func(*model.Invoice)) invoiceView {
		inv := euInvoice()
		inv.Number, inv.OutsideKsef = number, true
		change(&inv)
		return e.create(inv)
	}
	pdf := func(v invoiceView, conversion bool) invoiceView {
		req := pdfRequest{Languages: []string{"en"}}
		if conversion {
			req.PlnConversion = []string{"en"}
		}
		return call[invoiceView](e, "POST", invPath(v.ID, "/pdf"), req, 200)
	}
	// kurs jest zapisany także wtedy, gdy PDF ma być bez przeliczenia
	v := outside("1/12/2026", func(i *model.Invoice) { i.ShowPlnConversion = false })
	if v.Rate == nil || v.Rate.Table != "242/A/NBP/2026" || v.GrossPLN != "8220.48" || v.PlnConversion != (model.PlnConversion{}) {
		t.Fatalf("%+v", v)
	}
	if got := pdf(v, false); got.Rate == nil || len(got.Warnings) != 0 {
		t.Errorf("przeliczenie wyłączone: %+v", got)
	}
	if got := pdf(v, true); got.Rate == nil || got.Rate.Rate != "4.2815" || got.Rate.Table != "242/A/NBP/2026" {
		t.Errorf("%+v", got.Rate)
	}
	// awaria NBP nie blokuje PDF ani strony faktury, a ostrzega tylko tam, gdzie miało być przeliczenie
	usd := outside("2/12/2026", func(i *model.Invoice) { i.Currency = "USD" })
	if got := pdf(usd, false); got.Rate != nil || got.GrossPLN != "" || len(got.Warnings) != 0 {
		t.Errorf("%+v", got)
	}
	if got := pdf(usd, true); got.Rate != nil || len(got.Warnings) != 1 || !strings.Contains(got.Warnings[0], "NBP") || len(got.Files) != 1 {
		t.Errorf("%+v", got)
	}
	// właściwa tabela nie jest jeszcze opublikowana: lepiej bez przeliczenia niż ze złym kursem
	early := outside("4/12/2026", func(i *model.Invoice) {
		i.IssueDate, i.PeriodTo, i.Payment.DueDate = "2026-12-31", "2026-12-31", "2027-01-14"
	})
	if early.Rate == nil || !early.Rate.Provisional {
		t.Fatalf("kurs powinien być tymczasowy: %+v", early.Rate)
	}
	if got := pdf(early, true); len(got.Warnings) != 1 || !strings.Contains(got.Warnings[0], "nie jest jeszcze opublikowany") || len(got.Files) != 1 {
		t.Errorf("%+v", got)
	}
	// kurs ręczny zostaje
	manual := outside("3/12/2026", func(i *model.Invoice) { i.ExchangeRate = model.ExchangeRate{Mode: model.RateManual, Rate: "4.5"} })
	if got := pdf(manual, true); got.Rate == nil || got.Rate.Rate != "4.5" || got.Rate.Table != "" {
		t.Errorf("%+v", got.Rate)
	}
}

func TestPDFWarnsAboutMissingCharacters(t *testing.T) {
	e := newInvoiceEnv(t)
	inv := euInvoice()
	inv.OutsideKsef, inv.Buyer.Name = true, "李 GmbH"
	v := e.create(inv)
	if len(v.Warnings) != 1 || !strings.Contains(v.Warnings[0], "李") {
		t.Errorf("%v", v.Warnings)
	}
}

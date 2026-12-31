package api

import (
	"bytes"
	"compress/zlib"
	"database/sql"
	"io"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/k0wal45/fakturownik/internal/model"
	"github.com/k0wal45/fakturownik/internal/store"
)

func (e *env) savedRate(id int64) string {
	e.t.Helper()
	var rate sql.NullString
	if err := e.db.QueryRow(`SELECT rate FROM invoices WHERE id = ?`, id).Scan(&rate); err != nil {
		e.t.Fatal(err)
	}
	return rate.String
}

func (e *env) sql(query string, args ...any) {
	e.t.Helper()
	if _, err := e.db.Exec(query, args...); err != nil {
		e.t.Fatal(err)
	}
}

func (e *env) get(id int64) invoiceView {
	e.t.Helper()
	return call[invoiceView](e, "GET", invPath(id, ""), nil, 200)
}

// Faktura z wersji 0.2.0 bez kursu dostaje go przy otwarciu, a PDF-y i data zmiany zostają.
func TestOlderInvoiceGetsRate(t *testing.T) {
	e := newInvoiceEnv(t)
	inv := euInvoice()
	inv.OutsideKsef, inv.ShowPlnConversion = true, false
	v := e.create(inv)
	call[invoiceView](e, "POST", invPath(v.ID, "/pdf"), pdfRequest{Languages: []string{"en"}}, 200)
	e.sql(`UPDATE invoices SET rate = NULL, updated_at = 'dawno' WHERE id = ?`, v.ID)
	got := e.get(v.ID)
	if got.Rate == nil || got.Rate.Rate != "4.2815" || got.UpdatedAt != "dawno" || len(got.Files) != 1 || got.Status != store.PDFGenerated {
		t.Errorf("%+v", got)
	}
	if e.savedRate(v.ID) == "" || e.get(v.ID).UpdatedAt != "dawno" {
		t.Error("kurs powinien być zapisany bez zmiany faktury")
	}

	// kurs wpisany ręcznie nie może zamienić się w kurs NBP
	inv.Number, inv.ExchangeRate = "2/12/2026", model.ExchangeRate{Mode: model.RateManual, Rate: "4.5"}
	manual := e.create(inv)
	e.sql(`UPDATE invoices SET rate = NULL WHERE id = ?`, manual.ID)
	if got := e.get(manual.ID); got.Rate == nil || *got.Rate != (store.Rate{Rate: "4.5"}) || got.GrossPLN != "8640.00" {
		t.Errorf("%+v", got.Rate)
	}
}

func TestRateIsShownButNotSaved(t *testing.T) {
	e := newInvoiceEnv(t)
	// tymczasowy: zostaje oznaczony, a po publikacji tabeli będzie zastąpiony
	inv := euInvoice()
	inv.OutsideKsef, inv.IssueDate, inv.PeriodTo, inv.Payment.DueDate = true, "2026-12-31", "2026-12-31", "2027-01-14"
	early := e.create(inv)
	e.sql(`UPDATE invoices SET rate = NULL WHERE id = ?`, early.ID)
	if got := e.get(early.ID); got.Rate == nil || !got.Rate.Provisional || e.savedRate(early.ID) != "" {
		t.Errorf("%+v, zapisano %q", got.Rate, e.savedRate(early.ID))
	}
	// wersja robocza
	draft := func(change func(*model.Invoice)) invoiceView {
		inv := euInvoice()
		change(&inv)
		return call[invoiceView](e, "POST", "/api/invoices?draft=true", inv, 201)
	}
	d := draft(func(*model.Invoice) {})
	if d.Rate == nil || d.Rate.Rate != "4.2815" || d.GrossPLN != "" || e.savedRate(d.ID) != "" {
		t.Errorf("%+v", d)
	}
	for name, change := range map[string]func(*model.Invoice){
		"bez dat":    func(i *model.Invoice) { i.IssueDate, i.PeriodTo = "", "" },
		"bez waluty": func(i *model.Invoice) { i.Currency = "" },
		"w złotych":  func(i *model.Invoice) { i.Currency = "PLN" },
		"awaria NBP": func(i *model.Invoice) { i.Currency = "USD" },
		"zły kurs":   func(i *model.Invoice) { i.ExchangeRate = model.ExchangeRate{Mode: model.RateManual, Rate: "x"} },
	} {
		if d := draft(change); d.Rate != nil {
			t.Errorf("%s: %+v", name, d.Rate)
		}
	}
}

// Wybór wersji z przeliczeniem przechodzi na kolejne faktury tego samego kontrahenta.
func TestConversionChoiceIsRemembered(t *testing.T) {
	e := newInvoiceEnv(t)
	create := func(number string, change func(*model.Invoice)) invoiceView {
		inv := euInvoice()
		inv.Number, inv.OutsideKsef = number, true
		change(&inv)
		return e.create(inv)
	}
	same := func(*model.Invoice) {}
	off := func(i *model.Invoice) { i.ShowPlnConversion = false }
	first := create("1/12/2026", same)
	if first.PlnConversion != (model.PlnConversion{Main: true, Polish: true}) {
		t.Fatalf("domyślnie obie wersje: %+v", first.PlnConversion)
	}
	req := pdfRequest{Languages: []string{"en"}, IncludePolish: true, PlnConversion: []string{"pl"}}
	if got := call[invoiceView](e, "POST", invPath(first.ID, "/pdf"), req, 200); got.PlnConversion != (model.PlnConversion{Main: false, Polish: true}) {
		t.Errorf("%+v", got.PlnConversion)
	}
	if got := create("2/12/2026", same); got.PlnConversion != (model.PlnConversion{Main: false, Polish: true}) {
		t.Errorf("druga faktura: %+v", got.PlnConversion)
	}
	third := create("3/12/2026", off)
	if third.PlnConversion != (model.PlnConversion{}) {
		t.Errorf("przeliczenie wyłączone w całości: %+v", third.PlnConversion)
	}
	// PDF starszej faktury z wyłączonym przeliczeniem nie zmienia wyboru dla kontrahenta
	call[invoiceView](e, "POST", invPath(third.ID, "/pdf"), pdfRequest{Languages: []string{"pl"}}, 200)

	list := call[[]store.Contractor](e, "GET", "/api/contractors", nil, 200)
	list[0].Name = "Nowa nazwa"
	call[store.Contractor](e, "PUT", "/api/contractors/"+itoa(list[0].ID), list[0].Buyer, 200)
	if got := e.get(first.ID); got.PlnConversion != (model.PlnConversion{Main: false, Polish: true}) {
		t.Errorf("po edycji kontrahenta: %+v", got.PlnConversion)
	}
	// jeden plik zmienia tylko swoje ustawienie
	call[invoiceView](e, "POST", invPath(first.ID, "/pdf"), pdfRequest{Languages: []string{"en"}, Bilingual: true, PlnConversion: []string{"en-pl"}}, 200)
	if got := e.get(first.ID); got.PlnConversion != (model.PlnConversion{Main: true, Polish: true}) {
		t.Errorf("%+v", got.PlnConversion)
	}
	other := create("4/12/2026", func(i *model.Invoice) { i.Buyer.NrVatUE = "87654321" })
	if other.PlnConversion != (model.PlnConversion{Main: true, Polish: true}) {
		t.Errorf("inny kontrahent: %+v", other.PlnConversion)
	}
}

// Plik z KSeF w innej walucie: liczy się kurs z pliku, a nasz zapisany kurs zostaje bez zmian.
func TestRateFromKsefFile(t *testing.T) {
	e := newInvoiceEnv(t)
	v := e.create(euInvoice())
	before := e.savedRate(v.ID)
	changed := strings.NewReplacer("<KursWaluty>4.2815", "<KursWaluty>0.17", "<KodWaluty>EUR", "<KodWaluty>CZK").Replace(e.xml(v.ID))
	if rec := e.upload(v.ID, map[string]string{"ksefNumber": testKsefNumber, "xml": changed}); rec.Code != 200 {
		t.Fatal(rec.Body)
	}
	if got := e.get(v.ID); got.Rate == nil || *got.Rate != (store.Rate{Rate: "0.17"}) || got.GrossPLN != "326.40" || e.savedRate(v.ID) != before {
		t.Errorf("%+v %s", got.Rate, got.GrossPLN)
	}
}

// pdfContains szuka tekstu na stronach PDF. Biblioteka zapisuje go w skompresowanych strumieniach w UTF-16.
func pdfContains(t *testing.T, data []byte, text string) bool {
	t.Helper()
	if !bytes.HasPrefix(data, []byte("%PDF-")) {
		t.Fatalf("to nie jest PDF: %.200s", data)
	}
	var wanted []byte
	for _, u := range utf16.Encode([]rune(text)) {
		wanted = append(wanted, byte(u>>8), byte(u))
	}
	for _, part := range bytes.Split(data, []byte("stream\n"))[1:] {
		r, err := zlib.NewReader(bytes.NewReader(part))
		if err != nil {
			continue
		}
		if page, err := io.ReadAll(r); err == nil && bytes.Contains(page, wanted) {
			return true
		}
	}
	return false
}

func choice(main, polish bool) model.PlnChoice { return model.PlnChoice{Main: &main, Polish: &polish} }

// Wybór z formularza dotyczy każdej wersji osobno, trafia do podglądu i na kolejne faktury kontrahenta.
func TestConversionChoiceInForm(t *testing.T) {
	e := newInvoiceEnv(t)
	form := func(inv model.Invoice) model.PlnConversion {
		return call[struct {
			PlnConversion model.PlnConversion `json:"plnConversion"`
		}](e, "POST", "/api/invoices/preview", inv, 200).PlnConversion
	}
	inv := euInvoice()
	inv.OutsideKsef = true
	if got := form(inv); got != (model.PlnConversion{Main: true, Polish: true}) {
		t.Errorf("nowy kontrahent: %+v", got)
	}
	v := e.create(inv)
	converted := func(url string) bool { return pdfContains(t, e.do("GET", url, nil).Body.Bytes(), "4,2815") }
	if !converted(invPath(v.ID, "/preview/en")) || !converted(invPath(v.ID, "/preview/pl")) {
		t.Error("domyślnie kurs jest w obu wersjach")
	}
	polish := model.PlnConversion{Polish: true}
	inv.PlnConversion = choice(false, true)
	v = call[invoiceView](e, "PUT", invPath(v.ID, ""), inv, 200)
	if v.PlnConversion != polish || v.Rate == nil {
		t.Errorf("%+v", v)
	}
	if converted(invPath(v.ID, "/preview/en")) || !converted(invPath(v.ID, "/preview/pl")) {
		t.Error("kurs powinien być tylko na polskim podglądzie")
	}
	files := call[invoiceView](e, "POST", invPath(v.ID, "/pdf"), pdfRequest{Languages: []string{"en"}, IncludePolish: true, PlnConversion: []string{"pl"}}, 200).Files
	if len(files) != 2 || converted(files[0].URL) || !converted(files[1].URL) {
		t.Errorf("kurs powinien być tylko na polskim PDF: %+v", files)
	}
	inv.Number, inv.PlnConversion = "2/12/2026", model.PlnChoice{}
	if got := form(inv); got != polish {
		t.Errorf("wybór zapamiętany z formularza: %+v", got)
	}
	// nowszy wybór z tworzenia PDF przechodzi na „Wystaw podobną”
	call[invoiceView](e, "POST", invPath(v.ID, "/pdf"), pdfRequest{Languages: []string{"en"}, PlnConversion: []string{"en"}}, 200)
	if d := call[invoiceView](e, "POST", invPath(v.ID, "/duplicate"), nil, 201); d.Invoice.PlnConversion != (model.PlnChoice{}) || d.PlnConversion != (model.PlnConversion{Main: true, Polish: true}) {
		t.Errorf("%+v", d.PlnConversion)
	}
	inv.Currency = "PLN"
	if got := form(inv); got != (model.PlnConversion{}) {
		t.Errorf("w złotych: %+v", got)
	}
}

// Wybór tylko jednego pola nie utrwala drugiego: ono dalej zależy od kontrahenta.
func TestPartialConversionChoice(t *testing.T) {
	e := newInvoiceEnv(t)
	inv := euInvoice()
	on := true
	inv.OutsideKsef, inv.PlnConversion = true, model.PlnChoice{Polish: &on}
	if v := e.create(inv); v.PlnConversion != (model.PlnConversion{Main: true, Polish: true}) {
		t.Errorf("%+v", v.PlnConversion)
	}
	var main sql.NullBool
	if err := e.db.QueryRow(`SELECT pln_main FROM contractors`).Scan(&main); err != nil || main.Valid {
		t.Errorf("niewybrane pole nie może być zapamiętane: %v %v", main, err)
	}
}

func TestDuplicateKeepsConversionChoice(t *testing.T) {
	e := newInvoiceEnv(t)
	duplicate := func(id int64) model.PlnConversion {
		return call[invoiceView](e, "POST", invPath(id, "/duplicate"), nil, 201).PlnConversion
	}
	polish := model.PlnConversion{Polish: true}
	// wersja robocza: kontrahenta jeszcze nie ma, więc wybór jest tylko na fakturze
	inv := euInvoice()
	inv.PlnConversion = choice(false, true)
	draft := call[invoiceView](e, "POST", "/api/invoices?draft=true", inv, 201)
	if got := duplicate(draft.ID); got != polish {
		t.Errorf("kopia wersji roboczej: %+v", got)
	}
	// faktura z wersji 0.2.0 z wyłączonym przeliczeniem
	inv = euInvoice()
	inv.OutsideKsef, inv.ShowPlnConversion = true, false
	old := e.create(inv)
	if got := duplicate(old.ID); got != (model.PlnConversion{}) {
		t.Errorf("bez zapamiętanego wyboru: %+v", got)
	}
	call[invoiceView](e, "POST", invPath(old.ID, "/pdf"), pdfRequest{Languages: []string{"pl"}, PlnConversion: []string{"pl"}}, 200)
	if got := duplicate(old.ID); got != polish {
		t.Errorf("z wyborem zapamiętanym tylko dla polskiej wersji: %+v", got)
	}
}

// Poprawka faktury nie cofa nowszego wyboru z tworzenia PDF.
func TestReissueKeepsNewerChoice(t *testing.T) {
	e := newInvoiceEnv(t)
	inv := euInvoice()
	inv.OutsideKsef, inv.PlnConversion = true, choice(false, true)
	v := e.create(inv)
	call[invoiceView](e, "POST", invPath(v.ID, "/pdf"), pdfRequest{Languages: []string{"en"}, IncludePolish: true, PlnConversion: []string{"en", "pl"}}, 200)
	next := func() model.PlnConversion {
		other := euInvoice()
		other.Number = "9/12/2026"
		return call[invoiceView](e, "POST", "/api/invoices?draft=true", other, 201).PlnConversion
	}
	inv.Items[0].Name = "Poprawiona nazwa"
	call[invoiceView](e, "PUT", invPath(v.ID, ""), inv, 200)
	if got := next(); got != (model.PlnConversion{Main: true, Polish: true}) {
		t.Errorf("po poprawce: %+v", got)
	}
	// zmiana wyboru w formularzu jest nową decyzją
	inv.PlnConversion = choice(false, false)
	call[invoiceView](e, "PUT", invPath(v.ID, ""), inv, 200)
	if got := next(); got != (model.PlnConversion{Main: true}) {
		t.Errorf("po zmianie wyboru: %+v", got)
	}
}

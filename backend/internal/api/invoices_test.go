package api

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/k0wal45/fakturownik/internal/model"
	"github.com/k0wal45/fakturownik/internal/store"
)

// fakeNBP: tabele z 27.11 i 14.12.2026 (zegar testowy pokazuje 15.12.2026).
func fakeNBP(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/USD/") {
			w.WriteHeader(http.StatusInternalServerError) // „awaria” dla jednej waluty
			return
		}
		p := strings.Split(r.URL.Path, "/") // /exchangerates/rates/a/EUR/od/do
		rates := `{"no":"230/A/NBP/2026","effectiveDate":"2026-11-27","mid":4.25}`
		if p[len(p)-2] >= "2026-12-14" {
			rates += `,{"no":"242/A/NBP/2026","effectiveDate":"2026-12-14","mid":4.2815}`
		}
		fmt.Fprintf(w, `{"code":%q,"rates":[%s]}`, p[4], rates)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func fakeVIES(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/99999999") {
			fmt.Fprint(w, `{"isValid":false,"userError":"MS_UNAVAILABLE"}`)
			return
		}
		fmt.Fprint(w, `{"isValid":true,"userError":"VALID","name":"Example s.r.o.","address":"Dlouhá 1"}`)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func testSeller() model.Seller {
	return model.Seller{NIP: "5265877635", Name: "Testowa Firma", CountryCode: "PL", AddressL1: "ul. Prosta 1", VatStatus: model.ExemptVAT}
}

func euInvoice() model.Invoice {
	return model.Invoice{
		Scenario: "EU_SERVICES_REVERSE_CHARGE", InvoiceType: "VAT", Number: "1/12/2026", IssueDate: "2026-12-15",
		SaleDateMode: model.Period, PeriodFrom: "2026-11-23", PeriodTo: "2026-12-15", Currency: "EUR", ShowPlnConversion: true,
		Buyer:        model.Buyer{IDType: model.BuyerEUVAT, KodUE: "CZ", NrVatUE: "CZ12345678", Name: "Example s.r.o.", CountryCode: "CZ", AddressL1: "Dlouhá 1"},
		Items:        []model.Item{{Name: "Software development services (front-end)", Unit: "dzień", Quantity: "24", UnitPrice: "80.00", VatRate: "np II"}},
		ExchangeRate: model.ExchangeRate{Mode: model.RateNBP},
		Payment:      model.Payment{DueDate: "2026-12-29", Method: "6", IBAN: "PL61109010140000071219812874"},
	}
}

// call wysyła żądanie, sprawdza status i dekoduje odpowiedź do T.
func call[T any](e *env, method, path string, body any, status int) T {
	e.t.Helper()
	rec := e.do(method, path, body)
	if rec.Code != status {
		e.t.Fatalf("%s %s: oczekiwano %d, jest %d %s", method, path, status, rec.Code, rec.Body)
	}
	var out T
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			e.t.Fatalf("%s %s: %v", method, path, err)
		}
	}
	return out
}

type errorResponse struct {
	Error errorBody `json:"error"`
}

func newInvoiceEnv(t *testing.T) *env {
	t.Helper()
	e := newEnv(t)
	e.login()
	call[model.Seller](e, "PUT", "/api/seller", testSeller(), 200)
	return e
}

func (e *env) create(inv model.Invoice) invoiceView {
	e.t.Helper()
	return call[invoiceView](e, "POST", "/api/invoices", inv, 201)
}

func invPath(id int64, suffix string) string { return "/api/invoices/" + itoa(id) + suffix }

func TestInvoiceRoutesRequireAuth(t *testing.T) {
	e := newEnv(t)
	for _, route := range []string{
		"GET /api/dictionaries", "GET /api/seller", "PUT /api/seller", "GET /api/contractors", "POST /api/contractors", "PUT /api/contractors/1",
		"DELETE /api/contractors/1", "GET /api/nbp-rate", "GET /api/vies", "GET /api/invoices", "POST /api/invoices", "POST /api/invoices/preview",
		"GET /api/invoices/next-number", "GET /api/invoices/1", "PUT /api/invoices/1", "DELETE /api/invoices/1", "GET /api/invoices/1/xml", "GET /api/invoices/1/preview/pl",
		"POST /api/invoices/1/duplicate", "POST /api/invoices/1/ksef", "DELETE /api/invoices/1/ksef", "GET /api/invoices/1/upo",
		"POST /api/invoices/1/pdf", "GET /api/invoices/1/pdf/en",
	} {
		method, p, _ := strings.Cut(route, " ")
		if rec := e.do(method, p, nil); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s: oczekiwano 401, jest %d", route, rec.Code)
		}
	}
}

func TestCreateInvoiceFlow(t *testing.T) {
	e := newInvoiceEnv(t)
	v := e.create(euInvoice())
	if v.Status != store.XMLGenerated || v.Gross != "1920.00" || v.Invoice.Buyer.NrVatUE != "12345678" || v.Rate == nil || v.Rate.Table != "242/A/NBP/2026" {
		t.Fatalf("%+v", v)
	}
	rec := e.do("GET", invPath(v.ID, "/xml"), nil)
	sum := sha256.Sum256(rec.Body.Bytes())
	if v.Hash != base64.RawURLEncoding.EncodeToString(sum[:]) {
		t.Error("skrót nie zgadza się z pobranym plikiem")
	}
	if cd := rec.Header().Get("Content-Disposition"); cd != `attachment; filename="FA_1-12-2026.xml"` {
		t.Errorf("nazwa pliku: %s", cd)
	}
	if again := e.do("GET", invPath(v.ID, "/xml"), nil); !bytes.Equal(again.Body.Bytes(), rec.Body.Bytes()) {
		t.Error("kolejne pobranie dało inne bajty")
	}
	if list := call[[]store.Summary](e, "GET", "/api/invoices", nil, 200); len(list) != 1 || list[0].BuyerName != "Example s.r.o." {
		t.Errorf("historia: %+v", list)
	}
	if c := call[[]store.Contractor](e, "GET", "/api/contractors", nil, 200); len(c) != 1 || c[0].NrVatUE != "12345678" {
		t.Errorf("nabywca powinien trafić do kontrahentów: %+v", c)
	}
}

func TestInvoiceValidationErrors(t *testing.T) {
	e := newInvoiceEnv(t)
	bad := euInvoice()
	bad.Buyer.NrVatUE, bad.Items[0].VatRate = "", "23" // sprzedawca jest zwolniony z VAT
	got := call[errorResponse](e, "POST", "/api/invoices", bad, 422).Error
	if got.Code != "validation_failed" || got.Fields["buyer.nrVatUE"] == "" || got.Fields["items.0.vatRate"] == "" {
		t.Fatalf("%+v", got)
	}
	e.create(euInvoice())
	got = call[errorResponse](e, "POST", "/api/invoices", euInvoice(), 422).Error
	if got.Fields["number"] == "" {
		t.Fatalf("powtórzony numer: %+v", got)
	}
}

func TestInvoiceNeedsSeller(t *testing.T) {
	e := newEnv(t)
	e.login()
	if rec := e.do("GET", "/api/seller", nil); rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != "null" {
		t.Fatalf("brak profilu: %d %s", rec.Code, rec.Body)
	}
	if got := call[errorResponse](e, "POST", "/api/invoices", euInvoice(), 422).Error; got.Fields["seller"] == "" {
		t.Fatalf("%+v", got)
	}
}

func TestPreview(t *testing.T) {
	e := newInvoiceEnv(t)
	type preview struct {
		Totals *struct {
			Gross  string `json:"gross"`
			NetPLN string `json:"netPln"`
		} `json:"totals"`
		Rate     *store.Rate       `json:"rate"`
		Fields   map[string]string `json:"fields"`
		Warnings []string          `json:"warnings"`
	}
	p := call[preview](e, "POST", "/api/invoices/preview", euInvoice(), 200)
	if len(p.Fields) != 0 || p.Totals.Gross != "1920.00" || p.Totals.NetPLN != "8220.48" {
		t.Fatalf("%+v", p)
	}
	// niepełny formularz: są błędy pól, ale kwoty nadal się liczą
	inv := euInvoice()
	inv.Buyer.Name = ""
	if p := call[preview](e, "POST", "/api/invoices/preview", inv, 200); p.Fields["buyer.name"] == "" || p.Totals == nil {
		t.Fatalf("%+v", p)
	}
	inv.Items[0].Quantity = "1e999999999"
	if p := call[preview](e, "POST", "/api/invoices/preview", inv, 200); p.Totals != nil || p.Fields["items.0.quantity"] == "" {
		t.Fatalf("%+v", p)
	}
	// awaria NBP: kurs trafia do XML, więc trzeba go wpisać ręcznie
	inv = euInvoice()
	inv.Currency = "USD"
	if p := call[preview](e, "POST", "/api/invoices/preview", inv, 200); p.Fields["exchangeRate.rate"] == "" || p.Rate != nil || len(p.Warnings) != 0 {
		t.Fatalf("%+v", p)
	}
	// poza KSeF kurs bez VAT-u jest tylko informacją na PDF
	inv.OutsideKsef = true
	if p := call[preview](e, "POST", "/api/invoices/preview", inv, 200); len(p.Fields) != 0 || p.Rate != nil || len(p.Warnings) != 1 {
		t.Fatalf("%+v", p)
	}
	if list := call[[]store.Summary](e, "GET", "/api/invoices", nil, 200); len(list) != 0 {
		t.Fatal("podgląd nie może niczego zapisywać")
	}
}

// Formularz KSeF zgłasza „Plik XML zawiera błędy”, gdy pozycja w obcej walucie nie ma kursu.
func TestForeignCurrencyWithoutVatHasRate(t *testing.T) {
	e := newInvoiceEnv(t)
	inv := euInvoice()
	inv.ShowPlnConversion = false // przełącznik dotyczy tylko PDF
	v := e.create(inv)
	if xml := e.do("GET", invPath(v.ID, "/xml"), nil).Body.String(); !strings.Contains(xml, "<KursWaluty>4.2815</KursWaluty>") {
		t.Errorf("brak kursu:\n%s", xml)
	}
	if v.Rate == nil || v.Rate.Table != "242/A/NBP/2026" {
		t.Errorf("%+v", v.Rate)
	}
	inv.Number, inv.Currency = "2/12/2026", "USD" // NBP „nie działa”
	if got := call[errorResponse](e, "POST", "/api/invoices", inv, 422).Error; got.Fields["exchangeRate.rate"] == "" {
		t.Errorf("%+v", got)
	}
	inv.ExchangeRate = model.ExchangeRate{Mode: model.RateManual, Rate: "3.9"}
	if v := e.create(inv); v.Rate == nil || v.Rate.Rate != "3.9" {
		t.Errorf("kurs ręczny: %+v", v.Rate)
	}
}

func TestVatInForeignCurrencyNeedsRate(t *testing.T) {
	e := newInvoiceEnv(t)
	seller := testSeller()
	seller.VatStatus = model.ActiveVAT
	call[model.Seller](e, "PUT", "/api/seller", seller, 200)
	inv := euInvoice()
	inv.Scenario, inv.ShowPlnConversion = "DOMESTIC_VAT", false
	inv.Buyer = model.Buyer{IDType: model.BuyerPLNIP, NIP: "1111111111", Name: "Klient", CountryCode: "PL", AddressL1: "ul. Inna 2"}
	inv.Items[0].VatRate = "23"
	v := e.create(inv)
	xml := e.do("GET", invPath(v.ID, "/xml"), nil).Body.String()
	if !strings.Contains(xml, "<KursWaluty>4.2815</KursWaluty>") || !strings.Contains(xml, "<P_14_1W>1890.71</P_14_1W>") { // 441,60 × 4,2815
		t.Errorf("brak przeliczenia VAT:\n%s", xml)
	}
	inv.Number, inv.Currency = "2/12/2026", "USD" // NBP „nie działa”
	if got := call[errorResponse](e, "POST", "/api/invoices", inv, 422).Error; got.Fields["exchangeRate.rate"] == "" {
		t.Errorf("%+v", got)
	}
	inv.ExchangeRate = model.ExchangeRate{Mode: model.RateManual, Rate: "3.9"}
	if v := e.create(inv); v.Rate.Rate != "3.9" || v.Rate.Table != "" {
		t.Errorf("kurs ręczny: %+v", v.Rate)
	}
	// data sprzedaży i wystawienia jutro: właściwej tabeli jeszcze nie ma
	inv.Number, inv.Currency, inv.ExchangeRate = "3/12/2026", "EUR", model.ExchangeRate{Mode: model.RateNBP}
	inv.IssueDate, inv.PeriodTo = "2026-12-17", "2026-12-17"
	if got := call[errorResponse](e, "POST", "/api/invoices", inv, 422).Error; got.Fields["exchangeRate.rate"] == "" {
		t.Errorf("kurs tymczasowy przy VAT: %+v", got)
	}
}

func TestDraftsAndUpdates(t *testing.T) {
	e := newInvoiceEnv(t)
	d := call[invoiceView](e, "POST", "/api/invoices?draft=true", model.Invoice{Number: "1/12/2026", IssueDate: "2026-12-15"}, 201)
	if d.Status != store.Draft || d.Hash != "" || d.Seller != nil {
		t.Fatalf("%+v", d)
	}
	if rec := e.do("GET", invPath(d.ID, "/xml"), nil); rec.Code != 404 {
		t.Errorf("XML wersji roboczej: %d", rec.Code)
	}
	v := call[invoiceView](e, "PUT", invPath(d.ID, ""), euInvoice(), 200)
	if v.ID != d.ID || v.Status != store.XMLGenerated {
		t.Fatalf("%+v", v)
	}
	// zmiana własnej faktury z tym samym numerem nie jest duplikatem
	inv := euInvoice()
	inv.Items[0].Quantity = "25"
	if v2 := call[invoiceView](e, "PUT", invPath(d.ID, ""), inv, 200); v2.Gross != "2000.00" || v2.Hash == v.Hash {
		t.Fatalf("%+v", v2)
	}
	call[any](e, "DELETE", invPath(d.ID, ""), nil, 204)
	call[errorResponse](e, "GET", invPath(d.ID, ""), nil, 404)
	call[errorResponse](e, "PUT", invPath(d.ID, ""), euInvoice(), 404)
}

func TestDuplicate(t *testing.T) {
	e := newInvoiceEnv(t)
	inv := euInvoice()
	inv.IssueDate, inv.PeriodTo, inv.PeriodFrom, inv.Payment.DueDate, inv.Number = "2026-11-30", "2026-11-30", "2026-11-01", "2026-12-14", "1/11/2026"
	inv.Payment.Paid, inv.Payment.PaidDate = true, "2026-12-01"
	src := e.create(inv)
	d := call[invoiceView](e, "POST", invPath(src.ID, "/duplicate"), nil, 201)
	got := d.Invoice
	if d.Status != store.Draft || got.Number != "1/12/2026" || got.IssueDate != "2026-12-15" || got.PeriodFrom != "2026-12-01" || got.PeriodTo != "2026-12-15" ||
		got.Payment.DueDate != "2026-12-29" || got.Payment.Paid || got.Buyer != src.Invoice.Buyer || !slices.Equal(got.Items, src.Invoice.Items) {
		t.Fatalf("%+v", d)
	}
}

// Kurs liczy się od końca usługi; „Wystaw podobną” bierze go od nowej daty.
func TestRateFollowsSaleDate(t *testing.T) {
	e := newInvoiceEnv(t)
	type preview struct {
		Rate          *store.Rate          `json:"rate"`
		RateReference *model.RateReference `json:"rateReference"`
	}
	inv := euInvoice()
	inv.PeriodTo = "2026-11-30"
	for _, issued := range []string{"2026-12-14", "2026-12-15"} {
		inv.IssueDate = issued
		p := call[preview](e, "POST", "/api/invoices/preview", inv, 200)
		if p.Rate == nil || p.Rate.Date != "2026-11-27" || p.RateReference == nil || *p.RateReference != (model.RateReference{Date: "2026-11-30", Kind: model.ReferenceSale}) {
			t.Fatalf("wystawiona %s: %+v", issued, p)
		}
	}
	v := e.create(inv)
	if v.Rate.Date != "2026-11-27" {
		t.Fatalf("zapisany kurs: %+v", v.Rate)
	}
	draft := call[invoiceView](e, "POST", invPath(v.ID, "/duplicate"), nil, 201)
	if p := call[preview](e, "POST", "/api/invoices/preview", draft.Invoice, 200); p.Rate == nil || p.Rate.Date != "2026-12-14" || p.RateReference.Date != "2026-12-15" {
		t.Fatalf("podobna faktura: %+v", p)
	}
	inv.ExchangeRate = model.ExchangeRate{Mode: model.RateManual, Rate: "4.3"}
	if p := call[preview](e, "POST", "/api/invoices/preview", inv, 200); p.RateReference != nil {
		t.Fatalf("kurs ręczny nie ma dnia odniesienia: %+v", p)
	}
}

func TestWDTRate(t *testing.T) {
	e := newInvoiceEnv(t)
	seller := testSeller()
	seller.VatStatus = model.ActiveVAT
	call[model.Seller](e, "PUT", "/api/seller", seller, 200)
	inv := euInvoice()
	inv.Scenario, inv.SaleDateMode, inv.SaleDate, inv.Items[0].VatRate = "WDT", model.SingleDate, "2026-11-30", model.RateWDT
	v := e.create(inv) // wystawiona 15.12, więc kurs z 14.12, a nie sprzed dostawy
	if v.Rate.Date != "2026-12-14" {
		t.Fatalf("%+v", v.Rate)
	}
	// PDF liczy dzień odniesienia z pliku XML i musi dojść do tego samego kursu
	e.upload(v.ID, map[string]string{"ksefNumber": testKsefNumber})
	v = call[invoiceView](e, "POST", invPath(v.ID, "/pdf"), pdfRequest{Languages: []string{"pl"}, ShowPlnConversion: true}, 200)
	if v.Rate == nil || v.Rate.Table != "242/A/NBP/2026" || len(v.Warnings) != 0 {
		t.Fatalf("po utworzeniu PDF: %+v %v", v.Rate, v.Warnings)
	}
	inv.Number, inv.Items = "2/12/2026", append(inv.Items, model.Item{Name: "Usługa", Unit: "usł.", Quantity: "1", UnitPrice: "10", VatRate: "np II"})
	if v := e.create(inv); !slices.ContainsFunc(v.Warnings, func(w string) bool { return strings.Contains(w, "WDT") }) {
		t.Fatalf("brak ostrzeżenia o łączeniu WDT z usługą: %v", v.Warnings)
	}
}

func TestSplitPaymentWarning(t *testing.T) {
	e := newInvoiceEnv(t)
	seller := testSeller()
	seller.VatStatus = model.ActiveVAT
	call[model.Seller](e, "PUT", "/api/seller", seller, 200)
	inv := euInvoice()
	inv.Scenario, inv.Currency = "DOMESTIC_VAT", "PLN"
	inv.Buyer = model.Buyer{IDType: model.BuyerPLNIP, NIP: "1111111111", Name: "Klient", CountryCode: "PL", AddressL1: "ul. Inna 2"}
	inv.Items = []model.Item{{Name: "x", Unit: "szt.", Quantity: "1", UnitPrice: "12195.12", VatRate: "23"}} // brutto 15 000,00
	warnings := func() string {
		return strings.Join(call[previewResponseTest](e, "POST", "/api/invoices/preview", inv, 200).Warnings, " ")
	}
	if w := warnings(); strings.Contains(w, "15 000") {
		t.Errorf("dokładnie 15 000 zł nie przekracza limitu: %s", w)
	}
	inv.Items[0].UnitPrice = "12195.13"
	if w := warnings(); !strings.Contains(w, "15 000") {
		t.Errorf("brak ostrzeżenia: %s", w)
	}
	inv.Annotations.SplitPayment = true
	if w := warnings(); strings.Contains(w, "15 000") {
		t.Errorf("ostrzeżenie mimo zaznaczenia: %s", w)
	}
}

type previewResponseTest struct {
	Warnings []string `json:"warnings"`
}

func TestNextNumberAndRateEndpoints(t *testing.T) {
	e := newInvoiceEnv(t)
	e.create(euInvoice())
	if n := call[map[string]string](e, "GET", "/api/invoices/next-number?date=2026-12-31", nil, 200); n["number"] != "2/12/2026" {
		t.Errorf("%v", n)
	}
	call[errorResponse](e, "GET", "/api/invoices/next-number?date=grudzien", nil, 400)
	if q := call[map[string]any](e, "GET", "/api/nbp-rate?currency=EUR&date=2026-12-15", nil, 200); q["rate"] != "4.2815" || q["provisional"] != false {
		t.Errorf("%v", q)
	}
	call[errorResponse](e, "GET", "/api/nbp-rate?currency=XXX&date=2026-12-15", nil, 400)
	call[errorResponse](e, "GET", "/api/nbp-rate?currency=USD&date=2026-12-15", nil, 502)
}

func TestVIESEndpoint(t *testing.T) {
	e := newInvoiceEnv(t)
	if r := call[map[string]any](e, "GET", "/api/vies?country=CZ&number=CZ%2012345678", nil, 200); r["valid"] != true || r["name"] != "Example s.r.o." {
		t.Errorf("%v", r)
	}
	if got := call[errorResponse](e, "GET", "/api/vies?country=CZ&number=99999999", nil, 502).Error; got.Code != "vies_unavailable" {
		t.Errorf("%+v", got)
	}
	call[errorResponse](e, "GET", "/api/vies?country=..&number=1", nil, 422)
}

func TestContractorEndpoints(t *testing.T) {
	e := newInvoiceEnv(t)
	b := euInvoice().Buyer
	c := call[store.Contractor](e, "POST", "/api/contractors", b, 201)
	call[errorResponse](e, "POST", "/api/contractors", b, 409)
	b.Name = "Nowa nazwa"
	if u := call[store.Contractor](e, "PUT", "/api/contractors/"+itoa(c.ID), b, 200); u.Name != "Nowa nazwa" {
		t.Errorf("%+v", u)
	}
	b.NrVatUE = "1"
	if got := call[errorResponse](e, "PUT", "/api/contractors/"+itoa(c.ID), b, 422).Error; got.Fields["nrVatUE"] == "" {
		t.Errorf("%+v", got)
	}
	call[any](e, "DELETE", "/api/contractors/"+itoa(c.ID), nil, 204)
	call[errorResponse](e, "DELETE", "/api/contractors/"+itoa(c.ID), nil, 404)
}

func TestDictionaries(t *testing.T) {
	e := newInvoiceEnv(t)
	d := call[dictionaries](e, "GET", "/api/dictionaries", nil, 200)
	if len(d.Scenarios) != 7 || len(d.VatRates) != 14 || len(d.Countries) != 254 || d.Scenarios[0].Code != "EU_SERVICES_REVERSE_CHARGE" {
		t.Errorf("słowniki: %d %d %d", len(d.Scenarios), len(d.VatRates), len(d.Countries))
	}
	for _, l := range d.PDFLanguages {
		if l.Label.PL == "" || l.Label.EN == "" {
			t.Errorf("język PDF bez nazwy: %+v", l)
		}
	}
	names := map[string]string{}
	for _, c := range d.Countries {
		names[c.Code] = c.Label.PL
	}
	if names["CZ"] != "Czechy" || names["XI"] != "Irlandia Północna" {
		t.Errorf("nazwy krajów: %v %v", names["CZ"], names["XI"])
	}
}

func TestSafeName(t *testing.T) {
	for in, want := range map[string]string{
		"1/12/2026": "1-12-2026", `a"; filename="x.exe`: "a-filename-x.exe", "../../etc": "etc", "żółć": "faktura", "\r\nX: y": "X-y",
	} {
		if got := safeName(in); got != want {
			t.Errorf("%q → %q, oczekiwano %q", in, got, want)
		}
	}
}

func TestPreviewWarnsAboutMissingCharacters(t *testing.T) {
	e := newInvoiceEnv(t)
	inv := euInvoice()
	inv.Items[0].Name = "Consulting 软件"
	hasWarning := func(list []string) bool {
		return slices.ContainsFunc(list, func(s string) bool { return strings.Contains(s, "□: 软件") })
	}
	if got := call[previewResponse](e, "POST", "/api/invoices/preview", inv, 200); !hasWarning(got.Warnings) {
		t.Errorf("podgląd bez ostrzeżenia: %q", got.Warnings)
	}
	// ostrzeżenie nie czeka na poprawienie pozostałych pól
	inv.Items[0].UnitPrice = ""
	if got := call[previewResponse](e, "POST", "/api/invoices/preview", inv, 200); !hasWarning(got.Warnings) {
		t.Errorf("podgląd niepełnej faktury bez ostrzeżenia: %q", got.Warnings)
	}
	inv.Items[0].UnitPrice = "80.00"
	if got := e.create(inv); !hasWarning(got.Warnings) || len(got.Warnings) != 1 {
		t.Errorf("wystawienie: oczekiwano jednego ostrzeżenia, jest %q", got.Warnings)
	}
}

func TestInvoiceIsIssuedEvenIfContractorIsNotSaved(t *testing.T) {
	e := newInvoiceEnv(t)
	if _, err := e.db.ExecContext(t.Context(), `DROP TABLE contractors`); err != nil {
		t.Fatal(err)
	}
	v := e.create(euInvoice())
	if v.Status != store.XMLGenerated || len(v.Warnings) != 1 || !strings.Contains(v.Warnings[0], "kontrahent") {
		t.Errorf("%+v", v)
	}
}

package api

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/k0wal45/fakturownik/internal/ksef"
	"github.com/k0wal45/fakturownik/internal/model"
	"github.com/k0wal45/fakturownik/internal/store"
)

func testKsef(t *testing.T) ksef.Env {
	t.Helper()
	env, err := ksef.NewEnv("test", "")
	if err != nil {
		t.Fatal(err)
	}
	return env
}

// testKsefNumber: poprawna suma CRC-8 dla NIP-u i dat z testów.
const (
	testKsefNumber  = "5265877635-20261215-0100001AF629-3B"
	otherKsefNumber = "5265877635-20261216-0100001AF629-13"
)

func (e *env) upload(id int64, fields map[string]string) *httptest.ResponseRecorder {
	e.t.Helper()
	var buf bytes.Buffer
	form := multipart.NewWriter(&buf)
	for name, value := range fields {
		var part io.Writer
		var err error
		if name == "ksefNumber" {
			part, err = form.CreateFormField(name)
		} else {
			part, err = form.CreateFormFile(name, name+".xml")
		}
		if err != nil {
			e.t.Fatal(err)
		}
		if _, err := io.WriteString(part, value); err != nil {
			e.t.Fatal(err)
		}
	}
	if err := form.Close(); err != nil {
		e.t.Fatal(err)
	}
	req := httptest.NewRequest("POST", invPath(id, "/ksef"), &buf)
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.AddCookie(e.cookie)
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	return rec
}

func (e *env) xml(id int64) string {
	e.t.Helper()
	return e.do("GET", invPath(id, "/xml"), nil).Body.String()
}

// upoFor buduje UPO z numerem testKsefNumber dla podanego pliku, tak jak zrobiłby to KSeF.
func upoFor(invoice, xml string) string {
	sum := sha256.Sum256([]byte(xml))
	return fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?><Potwierdzenie xmlns="http://upo.schematy.mf.gov.pl/KSeF/v4-3">
<Dokument><NipSprzedawcy>5265877635</NipSprzedawcy><NumerKSeFDokumentu>5265877635-20261215-0200001AF629-00</NumerKSeFDokumentu><NumerFaktury>inna/12/2026</NumerFaktury><SkrotDokumentu>AAAA</SkrotDokumentu></Dokument>
<Dokument><NipSprzedawcy>5265877635</NipSprzedawcy><NumerKSeFDokumentu>%s</NumerKSeFDokumentu><NumerFaktury>%s</NumerFaktury><SkrotDokumentu>%s</SkrotDokumentu></Dokument>
</Potwierdzenie>`, testKsefNumber, invoice, base64.StdEncoding.EncodeToString(sum[:]))
}

func expectError(t *testing.T, name string, rec *httptest.ResponseRecorder, status int, codeOrField string) {
	t.Helper()
	got := decodeError(t, rec)
	if rec.Code != status || got.Code != codeOrField && got.Fields[codeOrField] == "" {
		t.Errorf("%s: %d %+v, oczekiwano %d %s", name, rec.Code, got, status, codeOrField)
	}
}

func TestAddKsefNumber(t *testing.T) {
	e := newInvoiceEnv(t)
	v := e.create(euInvoice())
	if v.QRURL != "" {
		t.Error("bez numeru KSeF nie może być linku QR")
	}
	for name, number := range map[string]string{
		"pusty": "", "literówka": strings.Replace(testKsefNumber, "F629", "F628", 1), "inny NIP": "5265877635-20250826-0100001AF629-AF"[1:],
		"sprzed wystawienia": "5265877635-20250826-0100001AF629-AF",
	} {
		expectError(t, name, e.upload(v.ID, map[string]string{"ksefNumber": number}), 422, "ksefNumber")
	}
	rec := e.upload(v.ID, map[string]string{"ksefNumber": " " + strings.ToLower(testKsefNumber) + "\n"})
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	got := call[invoiceView](e, "GET", invPath(v.ID, ""), nil, 200)
	want := "https://qr-test.ksef.mf.gov.pl/invoice/5265877635/15-12-2026/" + ksef.Hash([]byte(e.xml(v.ID)))
	if got.Status != store.KsefNumberAdded || got.KsefNumber != testKsefNumber || got.QRURL != want {
		t.Errorf("%+v\noczekiwano linku %s", got, want)
	}
	// faktura z numerem jest zablokowana
	call[errorResponse](e, "PUT", invPath(v.ID, ""), euInvoice(), 409)
	call[errorResponse](e, "DELETE", invPath(v.ID, ""), nil, 409)
	// numer można poprawić, ale nie przypisać dwóm fakturom
	second := euInvoice()
	second.Number = "2/12/2026"
	w := e.create(second)
	expectError(t, "zajęty numer", e.upload(w.ID, map[string]string{"ksefNumber": testKsefNumber}), 422, "ksefNumber")
	if rec := e.upload(v.ID, map[string]string{"ksefNumber": otherKsefNumber}); rec.Code != 200 {
		t.Errorf("poprawa numeru: %d %s", rec.Code, rec.Body)
	}
	// cofnięcie odblokowuje fakturę
	if got := call[invoiceView](e, "DELETE", invPath(v.ID, "/ksef"), nil, 200); got.Status != store.XMLGenerated || got.QRURL != "" {
		t.Errorf("%+v", got)
	}
	call[any](e, "DELETE", invPath(v.ID, ""), nil, 204)
}

func TestKsefNumberFromUPO(t *testing.T) {
	e := newInvoiceEnv(t)
	v := e.create(euInvoice())
	xml := e.xml(v.ID)
	expectError(t, "nie UPO", e.upload(v.ID, map[string]string{"upo": "<a/>"}), 422, "upo")
	expectError(t, "UPO innej faktury", e.upload(v.ID, map[string]string{"upo": upoFor("9/12/2026", xml)}), 422, "upo")
	expectError(t, "inny numer niż w UPO", e.upload(v.ID, map[string]string{"ksefNumber": otherKsefNumber, "upo": upoFor(v.Number, xml)}), 422, "upo")
	// KSeF przyjął inne bajty: kod QR z naszego pliku byłby błędny
	expectError(t, "inny plik w KSeF", e.upload(v.ID, map[string]string{"upo": upoFor(v.Number, xml+" ")}), 409, "hash_mismatch")

	upo := upoFor(v.Number, xml)
	if rec := e.upload(v.ID, map[string]string{"upo": upo}); rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	got := call[invoiceView](e, "GET", invPath(v.ID, ""), nil, 200)
	if got.KsefNumber != testKsefNumber || !got.HasUPO {
		t.Errorf("%+v", got)
	}
	if rec := e.do("GET", invPath(v.ID, "/upo"), nil); rec.Body.String() != upo {
		t.Error("UPO musi wrócić bez zmian")
	}
	// zapisane UPO pilnuje też późniejszej zmiany numeru
	expectError(t, "zmiana numeru wbrew UPO", e.upload(v.ID, map[string]string{"ksefNumber": otherKsefNumber}), 422, "upo")
}

func TestKsefXMLReplacesHash(t *testing.T) {
	e := newInvoiceEnv(t)
	v := e.create(euInvoice())
	xml := e.xml(v.ID)
	fields := func(xml string) map[string]string { return map[string]string{"ksefNumber": testKsefNumber, "xml": xml} }

	expectError(t, "nie XML", e.upload(v.ID, fields("%PDF")), 422, "xml_invalid")
	expectError(t, "niezgodny z XSD", e.upload(v.ID, fields(strings.Replace(xml, "<P_15>", "<P_15>x", 1))), 422, "xml_invalid")
	expectError(t, "inna faktura", e.upload(v.ID, fields(strings.Replace(xml, "<P_2>1/", "<P_2>5/", 1))), 422, "xml")
	expectError(t, "nieobsługiwane dane", e.upload(v.ID, fields(strings.Replace(xml, "<RodzajFaktury>VAT</RodzajFaktury>", "<RodzajFaktury>VAT</RodzajFaktury><TP>1</TP>", 1))), 422, "xml_unsupported")

	// ten sam plik: bez ostrzeżeń i bez drugiej kopii
	if rec := e.upload(v.ID, fields(xml)); rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if got := call[invoiceView](e, "GET", invPath(v.ID, ""), nil, 200); got.HasKsefXML || len(got.Warnings) != 0 || got.Hash != v.Hash {
		t.Errorf("%+v", got)
	}
	// plik zmieniony w Aplikacji Podatnika: obowiązuje wersja z KSeF
	changed := strings.Replace(xml, "<P_7>Software development services (front-end)", "<P_7>Consulting", 1)
	f := fields(changed)
	f["upo"] = upoFor(v.Number, changed)
	if rec := e.upload(v.ID, f); rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	got := call[invoiceView](e, "GET", invPath(v.ID, ""), nil, 200)
	if !got.HasKsefXML || got.Hash != ksef.Hash([]byte(changed)) || !strings.Contains(got.QRURL, got.Hash) || len(got.Warnings) != 1 ||
		!strings.Contains(got.Warnings[0], "Fa/FaWiersz/P_7") {
		t.Errorf("%+v", got)
	}
	if e.xml(v.ID) != changed {
		t.Error("do pobrania powinien być plik z KSeF")
	}
}

func TestKsefFormLimitsAndStates(t *testing.T) {
	e := newInvoiceEnv(t)
	v := e.create(euInvoice())
	expectError(t, "za duży XML", e.upload(v.ID, map[string]string{"xml": strings.Repeat("x", 1_000_001)}), 413, "too_large")
	expectError(t, "za duże żądanie", e.upload(v.ID, map[string]string{"upo": strings.Repeat("x", maxKsefBytes+1)}), 413, "too_large")
	expectError(t, "nieznane pole", e.upload(v.ID, map[string]string{"inne": "x"}), 400, "bad_request")
	expectError(t, "JSON", e.do("POST", invPath(v.ID, "/ksef"), "{}"), http.StatusUnsupportedMediaType, "unsupported_media_type")
	expectError(t, "brak faktury", e.upload(999, map[string]string{"ksefNumber": testKsefNumber}), 404, "not_found")

	draft := call[invoiceView](e, "POST", "/api/invoices?draft=true", model.Invoice{Number: "7/12/2026"}, 201)
	expectError(t, "wersja robocza", e.upload(draft.ID, map[string]string{"ksefNumber": testKsefNumber}), 409, "draft")
	outside := euInvoice()
	outside.Number, outside.OutsideKsef = "8/12/2026", true
	expectError(t, "poza KSeF", e.upload(e.create(outside).ID, map[string]string{"ksefNumber": testKsefNumber}), 409, "outside_ksef")
}

func TestSummaryFollowsKsefFile(t *testing.T) {
	e := newInvoiceEnv(t)
	v := e.create(euInvoice())
	before := v.Summary
	changed := strings.NewReplacer("1920.00", "2000", "Example s.r.o.", "Example a.s.", "<P_1>2026-12-15", "<P_1>2026-12-14",
		"<KodWaluty>EUR", "<KodWaluty>CZK").Replace(e.xml(v.ID))
	if rec := e.upload(v.ID, map[string]string{"ksefNumber": testKsefNumber, "xml": changed}); rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	want := before
	want.Status, want.KsefNumber = store.KsefNumberAdded, testKsefNumber
	want.Gross, want.BuyerName, want.IssueDate, want.Currency = "2000.00", "Example a.s.", "2026-12-14", "CZK"
	if got := call[[]store.Summary](e, "GET", "/api/invoices", nil, 200); len(got) != 1 || got[0] != want {
		t.Errorf("historia: %+v\noczekiwano %+v", got, want)
	}
	// po usunięciu numeru znowu obowiązuje nasz plik
	if got := call[invoiceView](e, "DELETE", invPath(v.ID, "/ksef"), nil, 200); got.Summary != before {
		t.Errorf("po cofnięciu: %+v\noczekiwano %+v", got.Summary, before)
	}
}

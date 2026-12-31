package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/k0wal45/fakturownik/internal/calc"
	"github.com/k0wal45/fakturownik/internal/fa3"
	"github.com/k0wal45/fakturownik/internal/ksef"
	"github.com/k0wal45/fakturownik/internal/model"
	"github.com/k0wal45/fakturownik/internal/msg"
	"github.com/k0wal45/fakturownik/internal/nbp"
	"github.com/k0wal45/fakturownik/internal/store"
	"github.com/k0wal45/fakturownik/internal/validate"
)

const maxInvoiceBytes = 1 << 20

// ---------- sprawdzenie i obliczenia ----------

// checked to wynik sprawdzenia danych formularza.
type checked struct {
	seller   model.Seller
	fields   msg.Fields
	warnings []msg.Text
	totals   *calc.Result // nil, gdy pozycje mają błędy
	rate     *store.Rate  // nil dla PLN albo gdy kursu nie ma
}

// check porządkuje i sprawdza dane oraz liczy kwoty. Wspólne dla podglądu i wystawienia.
func (s *Server) check(ctx context.Context, inv *model.Invoice, id int64) (checked, error) {
	var c checked
	seller, err := s.store.Seller(ctx)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return c, err
	}
	c.seller = seller
	inv.Normalize()
	c.fields, c.warnings = inv.Validate(seller, s.today())
	if errors.Is(err, store.ErrNotFound) {
		c.fields.Add("seller", msg.T("Uzupełnij dane swojej firmy.", "Fill in your company details."))
	}
	data, err := json.Marshal([]any{inv, seller})
	if err != nil {
		return c, err
	}
	missing, err := missingGlyphs(data)
	if err != nil {
		return c, err
	}
	c.warnings = append(c.warnings, missing...)
	if inv.Number != "" {
		taken, err := s.store.NumberTaken(ctx, seller.NIP, inv.Number, id)
		if err != nil {
			return c, err
		}
		if taken {
			c.fields.Add("number", numberTaken)
		}
	}
	rate, err := s.resolveRate(ctx, *inv, &c)
	if err != nil {
		return c, err
	}
	for field := range c.fields {
		if field == "items" || strings.HasPrefix(field, "items.") {
			return c, nil // bez poprawnych pozycji nie ma czego liczyć
		}
	}
	totals, err := calc.Compute(inv.Items, rate)
	if errors.Is(err, calc.ErrTooLarge) {
		c.fields.Add("items", msg.T("Kwota faktury jest zbyt duża.", "The invoice amount is too large."))
		return c, nil
	}
	if err != nil {
		return c, err
	}
	c.totals = &totals
	grossPLN := totals.Gross.Decimal
	if rate != nil {
		grossPLN = grossPLN.Mul(*rate)
	}
	if inv.HasTaxedItems() && !inv.Annotations.SplitPayment && grossPLN.GreaterThan(splitPaymentLimit) {
		c.warnings = append(c.warnings, msg.T(
			"Kwota brutto przekracza 15 000 zł. Jeśli na fakturze są towary lub usługi z załącznika nr 15 do ustawy o VAT, zaznacz mechanizm podzielonej płatności.",
			"The gross amount exceeds PLN 15 000. If the invoice includes goods or services listed in Annex 15 to the Polish VAT Act, tick the split payment mechanism."))
	}
	return c, nil
}

var splitPaymentLimit = decimal.New(15000, 0)

var numberTaken = msg.T("Faktura z tym numerem już istnieje.", "An invoice with this number already exists.")

// resolveRate ustala kurs każdej faktury w obcej walucie, także gdy PDF ma być bez przeliczenia.
// Gdy kurs musi trafić do XML, jego brak to błąd, a w pozostałych przypadkach ostrzeżenie.
func (s *Server) resolveRate(ctx context.Context, inv model.Invoice, c *checked) (*decimal.Decimal, error) {
	required := inv.RateRequired()
	for _, field := range []string{"currency", "issueDate", "saleDate", "saleDateMode", "periodTo", "exchangeRate.mode", "exchangeRate.rate"} {
		if _, bad := c.fields[field]; bad {
			return nil, nil
		}
	}
	if inv.Currency == "PLN" {
		return nil, nil
	}
	problem := func(text msg.Text) {
		if required {
			c.fields.Add("exchangeRate.rate", text)
		} else {
			c.warnings = append(c.warnings, text)
		}
	}
	if inv.ExchangeRate.Mode == model.RateManual {
		c.rate = &store.Rate{Rate: inv.ExchangeRate.Rate}
	} else {
		q, err := s.nbp.Before(ctx, inv.Currency, inv.RateReference().Date, s.today())
		switch {
		case errors.Is(err, nbp.ErrNoRate):
			problem(nbpNoRate)
			return nil, nil
		case errors.Is(err, nbp.ErrUnavailable):
			log.Printf("NBP: %v", err)
			problem(nbpDown)
			return nil, nil
		case err != nil:
			return nil, err
		}
		if q.Provisional {
			if required {
				problem(msg.T("Właściwy kurs NBP nie jest jeszcze znany. Wystaw fakturę później albo wpisz kurs ręcznie.",
					"The applicable NBP rate is not known yet. Issue the invoice later or enter the rate manually."))
			} else {
				problem(msg.T("Kurs NBP jest tymczasowy: właściwa tabela nie została jeszcze opublikowana. Aplikacja uzupełni kurs, gdy otworzysz fakturę po publikacji tabeli.",
					"The NBP rate is provisional: the applicable table has not been published yet. The app will update the rate when you open the invoice after the table is published."))
			}
		}
		c.rate = &store.Rate{Rate: q.Rate, Table: q.Table, Date: q.Date, Provisional: q.Provisional}
	}
	d, ok := model.ParseRate(c.rate.Rate)
	if !ok {
		return nil, errors.New("nieprawidłowy kurs po walidacji")
	}
	return &d, nil
}

type previewResponse struct {
	Totals *calc.Result `json:"totals"`
	Rate   *store.Rate  `json:"rate"`
	// RateReference: od którego dnia liczony jest kurs NBP; nil, gdy kursu nie ma albo jest ręczny
	RateReference *model.RateReference `json:"rateReference"`
	// PlnConversion: co zaznaczyć w formularzu, dopóki użytkownik sam nie wybierze
	PlnConversion model.PlnConversion `json:"plnConversion"`
	Fields        map[string]string   `json:"fields"`
	Warnings      []string            `json:"warnings"`
}

func texts(list []msg.Text, r *http.Request) []string {
	out := make([]string, len(list))
	for i, t := range list {
		out[i] = t.In(msg.Lang(r.Header.Get("Accept-Language")))
	}
	return out
}

// previewInvoice liczy kwoty i sprawdza dane bez zapisu. Błędy pól są częścią
// odpowiedzi, bo formularz w trakcie wypełniania prawie zawsze je ma.
func (s *Server) previewInvoice(w http.ResponseWriter, r *http.Request) error {
	var inv model.Invoice
	if err := decodeJSON(w, r, &inv, maxInvoiceBytes); err != nil {
		return err
	}
	id, err := queryID(r, "id")
	if err != nil {
		return err
	}
	c, err := s.check(r.Context(), &inv, id)
	if err != nil {
		return err
	}
	out := previewResponse{
		Totals: c.totals, Rate: c.rate, Fields: c.fields.In(msg.Lang(r.Header.Get("Accept-Language"))), Warnings: texts(c.warnings, r),
	}
	out.PlnConversion = s.defaultConversion(r.Context(), inv)
	if c.rate != nil && c.rate.Table != "" {
		reference := inv.RateReference()
		out.RateReference = &reference
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

// ---------- zapis ----------

func (s *Server) createInvoice(w http.ResponseWriter, r *http.Request) error {
	return s.saveInvoice(w, r, 0, http.StatusCreated)
}

func (s *Server) updateInvoice(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	return s.saveInvoice(w, r, id, http.StatusOK)
}

// saveInvoice generuje XML i zapisuje fakturę; z parametrem ?draft=true zapisuje
// tylko dane formularza, bez sprawdzania.
func (s *Server) saveInvoice(w http.ResponseWriter, r *http.Request, id int64, status int) error {
	var inv model.Invoice
	if err := decodeJSON(w, r, &inv, maxInvoiceBytes); err != nil {
		return err
	}
	v := store.Invoice{Summary: store.Summary{ID: id, Status: store.Draft}}
	var warnings []msg.Text
	if r.URL.Query().Get("draft") == "true" {
		inv.Normalize()
		v.Data = inv
	} else {
		var err error
		if v, warnings, err = s.issue(r.Context(), inv, id); err != nil {
			return err
		}
	}
	var before *model.Invoice // poprzednia wystawiona wersja tej faktury
	if id != 0 {
		old, err := s.store.Invoice(r.Context(), id)
		if err != nil {
			return invoiceError(err)
		}
		if old.Status != store.Draft {
			before = &old.Data
		}
	}
	id, err := s.store.SaveInvoice(r.Context(), v)
	if err != nil {
		return invoiceError(err)
	}
	if v.Status != store.Draft && v.Data.Buyer.IDType != model.BuyerNone {
		// faktura jest już zapisana: błąd skłoniłby użytkownika do wystawienia jej drugi raz
		if _, err := s.store.CreateContractor(r.Context(), v.Data.Buyer); err != nil && !errors.Is(err, store.ErrDuplicate) {
			log.Printf("zapis kontrahenta: %v", err)
			warnings = append(warnings, msg.T("Faktura jest zapisana, ale nie udało się dodać nabywcy do kontrahentów.",
				"The invoice has been saved, but the buyer could not be added to contractors."))
		}
		s.rememberFormChoice(r.Context(), v.Data, before)
	}
	return s.writeInvoice(w, r, id, status, warnings)
}

// issue sprawdza dane, buduje XML i sprawdza go względem XSD.
func (s *Server) issue(ctx context.Context, inv model.Invoice, id int64) (store.Invoice, []msg.Text, error) {
	c, err := s.check(ctx, &inv, id)
	if err != nil {
		return store.Invoice{}, nil, err
	}
	if len(c.fields) > 0 {
		return store.Invoice{}, nil, invalid(c.fields)
	}
	in := fa3.Input{Invoice: inv, Seller: c.seller, Totals: *c.totals, Created: s.now(), Version: s.version}
	if c.rate != nil {
		if d, ok := model.ParseRate(c.rate.Rate); ok {
			in.Rate = &d
		}
	}
	doc, err := fa3.Build(in)
	if err != nil {
		return store.Invoice{}, nil, err
	}
	xml, err := fa3.Marshal(doc)
	if err != nil {
		return store.Invoice{}, nil, err
	}
	if err := validate.Invoice(ctx, xml); err != nil {
		return store.Invoice{}, nil, xmlError(err, msg.T("Wygenerowany XML nie przeszedł walidacji FA(3).", "The generated XML failed FA(3) validation."))
	}
	totals, err := json.Marshal(c.totals)
	if err != nil {
		return store.Invoice{}, nil, err
	}
	return store.Invoice{
		Summary: store.Summary{ID: id, Status: store.XMLGenerated, Gross: c.totals.Gross.String()},
		Data:    inv, Seller: c.seller, Totals: totals, Rate: c.rate, XML: xml,
	}, c.warnings, nil
}

// xmlError zamienia błędy walidatora na odpowiedź 422 z listą szczegółów.
func xmlError(err error, text msg.Text) error {
	var ve *validate.Error
	if !errors.As(err, &ve) {
		return err
	}
	e := fail(http.StatusUnprocessableEntity, "xml_invalid", text)
	for _, i := range ve.Issues {
		e.details = append(e.details, i.String())
	}
	return e
}

func invoiceError(err error) error {
	switch {
	case errors.Is(err, store.ErrNotFound):
		return notFound(msg.T("Nie znaleziono faktury.", "Invoice not found."))
	case errors.Is(err, store.ErrLocked):
		return fail(http.StatusConflict, "locked", msg.T("Faktura ma już numer KSeF, więc nie można jej zmienić ani usunąć.",
			"The invoice already has a KSeF number, so it cannot be changed or deleted."))
	case errors.Is(err, store.ErrDuplicate):
		return invalid(msg.Fields{"number": numberTaken})
	}
	return err
}

// ---------- odczyt ----------

type invoiceView struct {
	store.Summary
	Invoice  model.Invoice   `json:"invoice"`
	Seller   *model.Seller   `json:"seller"`
	Totals   json.RawMessage `json:"totals"`
	Rate     *store.Rate     `json:"rate"`     // w wersji roboczej kurs na dziś, bez zapisu
	GrossPLN string          `json:"grossPln"` // pusta dla PLN, bez kursu i w wersji roboczej
	// PlnConversion: domyślny wybór wersji PDF z przeliczeniem na złote
	PlnConversion model.PlnConversion `json:"plnConversion"`
	Hash          string              `json:"hash"`  // skrót obowiązującego pliku XML
	QRURL         string              `json:"qrUrl"` // link z kodu QR; pusty bez numeru KSeF
	HasKsefXML    bool                `json:"hasKsefXml"`
	HasUPO        bool                `json:"hasUpo"`
	Files         []fileView          `json:"files"`
	CreatedAt     string              `json:"createdAt"`
	UpdatedAt     string              `json:"updatedAt"`
	Warnings      []string            `json:"warnings"`
}

// fileView to gotowy PDF z linkiem do pobrania.
type fileView struct {
	store.File
	URL string `json:"url"`
}

func (s *Server) writeInvoice(w http.ResponseWriter, r *http.Request, id int64, status int, warnings []msg.Text) error {
	v, err := s.store.Invoice(r.Context(), id)
	if err != nil {
		return invoiceError(err)
	}
	differences, err := ksefDifferences(v)
	if err != nil {
		return err
	}
	warnings = append(warnings, differences...)
	out := invoiceView{
		Summary: v.Summary, Invoice: v.Data, Totals: v.Totals, HasKsefXML: len(v.KsefXML) > 0, HasUPO: len(v.UPO) > 0,
		Files: make([]fileView, len(v.Files)), CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt, Warnings: texts(warnings, r),
	}
	for i, f := range v.Files {
		out.Files[i] = fileView{f, fmt.Sprintf("/api/invoices/%d/pdf/%s", id, f.Lang)}
	}
	out.PlnConversion = s.defaultConversion(r.Context(), v.Data)
	if v.Status == store.Draft {
		if out.Rate, err = s.draftRate(r.Context(), v.Data); err != nil {
			return err
		}
	} else {
		out.Seller, out.Hash = &v.Seller, ksef.Hash(v.ValidXML())
		if out.Rate, out.GrossPLN, err = s.issuedRate(r.Context(), v); err != nil {
			return err
		}
	}
	if v.KsefNumber != "" {
		if out.QRURL, err = s.qrLink(v); err != nil {
			return err
		}
	}
	writeJSON(w, status, out)
	return nil
}

func (s *Server) listInvoices(w http.ResponseWriter, r *http.Request) error {
	list, err := s.store.Invoices(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, list)
	return nil
}

func (s *Server) getInvoice(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	return s.writeInvoice(w, r, id, http.StatusOK, nil)
}

// invoiceXML wysyła obowiązujący plik bajt w bajt.
func (s *Server) invoiceXML(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	v, err := s.store.Invoice(r.Context(), id)
	if err != nil {
		return invoiceError(err)
	}
	if v.Status == store.Draft {
		return notFound(msg.T("Wersja robocza nie ma jeszcze pliku XML.", "A draft has no XML file yet."))
	}
	return sendFile(w, "application/xml", "attachment", "FA_"+fa3.SafeName(v.Number)+".xml", v.ValidXML())
}

// sendFile wysyła plik. "inline" (otwarcie w przeglądarce) jest tylko dla PDF, które sami rysujemy.
func sendFile(w http.ResponseWriter, contentType, disposition, name string, data []byte) error {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", disposition+`; filename="`+name+`"`)
	if _, err := w.Write(data); err != nil { //nolint:gosec // G705: XML to zawsze załącznik, a nosniff nie pozwala zmienić typu
		log.Printf("wysyłanie pliku: %v", err)
	}
	return nil
}

func (s *Server) deleteInvoice(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	if err := s.store.DeleteInvoice(r.Context(), id); err != nil {
		return invoiceError(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// ---------- numeracja i kopiowanie ----------

func queryDate(r *http.Request) (string, error) {
	date := r.URL.Query().Get("date")
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		return "", badRequest(msg.T("Nieprawidłowa data, oczekiwano formatu RRRR-MM-DD.", "Invalid date, expected YYYY-MM-DD."))
	}
	return date, nil
}

func (s *Server) nextNumber(w http.ResponseWriter, r *http.Request) error {
	date, err := queryDate(r)
	if err != nil {
		return err
	}
	number, err := s.store.NextNumber(r.Context(), date)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]string{"number": number})
	return nil
}

// duplicateInvoice tworzy wersję roboczą „podobnej” faktury z nowym numerem i datami.
func (s *Server) duplicateInvoice(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	v, err := s.store.Invoice(r.Context(), id)
	if err != nil {
		return invoiceError(err)
	}
	inv := shiftDates(v.Data, s.today())
	s.newestChoice(r.Context(), &inv)
	if inv.Number, err = s.store.NextNumber(r.Context(), inv.IssueDate); err != nil {
		return err
	}
	newID, err := s.store.SaveInvoice(r.Context(), store.Invoice{Summary: store.Summary{Status: store.Draft}, Data: inv})
	if err != nil {
		return err
	}
	return s.writeInvoice(w, r, newID, http.StatusCreated, nil)
}

// shiftDates ustawia dzisiejsze daty, zachowując liczbę dni do zapłaty. Nowy okres
// zaczyna się dzień po poprzednim.
func shiftDates(inv model.Invoice, today string) model.Invoice {
	days := func(from, to string) (int, bool) {
		a, errA := time.Parse(time.DateOnly, from)
		b, errB := time.Parse(time.DateOnly, to)
		return int(b.Sub(a).Hours() / 24), errA == nil && errB == nil
	}
	add := func(date string, n int) string {
		d, err := time.Parse(time.DateOnly, date)
		if err != nil {
			return ""
		}
		return d.AddDate(0, 0, n).Format(time.DateOnly)
	}
	if n, ok := days(inv.IssueDate, inv.Payment.DueDate); ok && n >= 0 {
		inv.Payment.DueDate = add(today, n)
	} else {
		inv.Payment.DueDate = ""
	}
	if inv.SaleDateMode == model.Period {
		if from := add(inv.PeriodTo, 1); from != "" && from <= today {
			inv.PeriodFrom = from
		} else {
			inv.PeriodFrom = today
		}
		inv.PeriodTo = today
	} else {
		inv.SaleDate = today
	}
	inv.IssueDate = today
	inv.Payment.Paid, inv.Payment.PaidDate = false, ""
	inv.ExchangeRate = model.ExchangeRate{Mode: model.RateNBP}
	return inv
}

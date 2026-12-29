package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"slices"

	"github.com/shopspring/decimal"

	"github.com/k0wal45/fakturownik/internal/fa3"
	"github.com/k0wal45/fakturownik/internal/model"
	"github.com/k0wal45/fakturownik/internal/msg"
	"github.com/k0wal45/fakturownik/internal/nbp"
	"github.com/k0wal45/fakturownik/internal/pdf"
	"github.com/k0wal45/fakturownik/internal/store"
)

type pdfRequest struct {
	Languages         []string `json:"languages"`
	Bilingual         bool     `json:"bilingual"` // drugim językiem jest polski
	IncludePolish     bool     `json:"includePolish"`
	ShowPlnConversion bool     `json:"showPlnConversion"`
}

// pdfVariant to jeden plik: język główny i opcjonalnie drugi.
type pdfVariant struct{ lang, second string }

func (v pdfVariant) name() string {
	if v.second == "" {
		return v.lang
	}
	return v.lang + "-" + v.second
}

func (req pdfRequest) variants() ([]pdfVariant, error) {
	var out []pdfVariant
	add := func(v pdfVariant) {
		if !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	for _, lang := range req.Languages {
		if !slices.Contains(pdf.Languages, lang) {
			return nil, invalid(msg.Fields{"languages": msg.T("Nieobsługiwany język PDF.", "Unsupported PDF language.")})
		}
		if req.Bilingual && lang != "pl" {
			add(pdfVariant{lang, "pl"})
		} else {
			add(pdfVariant{lang, ""})
		}
	}
	if len(out) == 0 {
		return nil, invalid(msg.Fields{"languages": msg.T("Wybierz język PDF.", "Choose the PDF language.")})
	}
	if req.IncludePolish {
		add(pdfVariant{"pl", ""})
	}
	return out, nil
}

// createPDF tworzy i zapisuje PDF-y z obowiązującego pliku XML.
func (s *Server) createPDF(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var req pdfRequest
	if err := decodeJSON(w, r, &req, 4<<10); err != nil {
		return err
	}
	variants, err := req.variants()
	if err != nil {
		return err
	}
	v, err := s.store.Invoice(r.Context(), id)
	if err != nil {
		return invoiceError(err)
	}
	if v.Status == store.Draft {
		return fail(http.StatusConflict, "draft", xmlFirst)
	}
	opt := pdf.Options{}
	if !v.Data.OutsideKsef {
		if v.KsefNumber == "" {
			return fail(http.StatusConflict, "ksef_number_required", msg.T(
				"Najpierw wpisz numer KSeF: PDF musi zawierać go razem z kodem QR.",
				"Enter the KSeF number first: the PDF must include it together with the QR code."))
		}
		link, err := s.qrLink(v)
		if err != nil {
			return err
		}
		opt.Ksef = &pdf.Ksef{Number: v.KsefNumber, URL: link}
	}
	doc, err := fa3.Parse(v.ValidXML())
	if err != nil {
		return err
	}
	var warnings []msg.Text
	var rate *store.Rate
	if req.ShowPlnConversion {
		if rate, opt.Rate, warnings, err = s.pdfRate(r.Context(), v, doc); err != nil {
			return err
		}
	}
	missing, err := missingGlyphs(v.ValidXML())
	if err != nil {
		return err
	}
	warnings = append(warnings, missing...)

	files := make(map[string][]byte, len(variants))
	for _, variant := range variants {
		opt.Lang, opt.Second = variant.lang, variant.second
		if files[variant.name()], err = pdf.Render(doc, opt); err != nil {
			return err
		}
	}
	if err := s.store.SavePDFs(r.Context(), v, rate, files); err != nil {
		if errors.Is(err, store.ErrChanged) {
			return fail(http.StatusConflict, "changed", msg.T("Faktura zmieniła się w trakcie tworzenia PDF. Spróbuj ponownie.",
				"The invoice changed while the PDF was being created. Try again."))
		}
		return err
	}
	return s.writeInvoice(w, r, id, http.StatusOK, warnings)
}

// previewPDF pokazuje obowiązujący plik XML jako fakturę ze znakiem wodnym. Niczego nie zapisuje.
func (s *Server) previewPDF(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	lang := r.PathValue("lang")
	if !slices.Contains(pdf.Languages, lang) {
		return notFound(noPDF)
	}
	v, err := s.store.Invoice(r.Context(), id)
	if err != nil {
		return invoiceError(err)
	}
	if v.Status == store.Draft {
		return fail(http.StatusConflict, "draft", xmlFirst)
	}
	doc, err := fa3.Parse(v.ValidXML())
	if err != nil {
		return err
	}
	opt := pdf.Options{Lang: lang, Preview: true}
	if v.Data.ShowPlnConversion {
		if _, opt.Rate, _, err = s.pdfRate(r.Context(), v, doc); err != nil {
			return err
		}
	}
	data, err := pdf.Render(doc, opt)
	if err != nil {
		return err
	}
	return sendFile(w, "application/pdf", "inline", "podglad_"+safeName(v.Number)+"_"+lang+".pdf", data)
}

var (
	noPDF    = msg.T("Nie ma takiego pliku PDF.", "There is no such PDF file.")
	xmlFirst = msg.T("Najpierw wygeneruj XML.", "Generate the XML first.")
)

// pdfRate ustala kurs do przeliczenia na złote: do zapisu z PDF i do rysowania.
// nil oznacza PDF bez przeliczenia.
func (s *Server) pdfRate(ctx context.Context, v store.Invoice, doc fa3.Faktura) (*store.Rate, *pdf.Rate, []msg.Text, error) {
	rate, warnings, err := s.findRate(ctx, v, doc)
	if err != nil || rate == nil {
		return nil, nil, warnings, err
	}
	value, err := decimal.NewFromString(rate.Rate)
	if err != nil {
		return nil, nil, nil, err
	}
	return rate, &pdf.Rate{Value: value, Table: rate.Table, Date: rate.Date}, warnings, nil
}

func (s *Server) findRate(ctx context.Context, v store.Invoice, doc fa3.Faktura) (*store.Rate, []msg.Text, error) {
	currency := doc.Fa.KodWaluty
	if currency == "PLN" {
		return nil, nil, nil
	}
	reference := datesOf(doc).RateReference().Date
	// plik z KSeF mógł zmienić walutę albo daty, wtedy zapisany kurs już nie pasuje
	saved := v.Rate
	if saved != nil && (saved.Provisional || currency != v.Data.Currency || saved.Table != "" && reference != v.Data.RateReference().Date) {
		saved = nil
	}
	// kurs zapisany w fakturze jest wiążący: inny byłby niezgodny z XML
	inXML := ""
	for _, l := range doc.Fa.FaWiersz {
		if l.KursWaluty != "" {
			inXML = l.KursWaluty
			break
		}
	}
	if inXML != "" {
		if saved == nil || !sameNumber(saved.Rate, inXML) {
			return nil, nil, nil // PDF pokaże sam kurs z pozycji
		}
		return saved, nil, nil
	}
	if saved != nil {
		return saved, nil, nil
	}
	q, err := s.nbp.Before(ctx, currency, reference, s.today())
	switch {
	case errors.Is(err, nbp.ErrNoRate), errors.Is(err, nbp.ErrUnavailable), errors.Is(err, nbp.ErrCurrency):
		log.Printf("NBP: %v", err)
		return nil, []msg.Text{msg.T("Nie udało się pobrać kursu z NBP, więc PDF nie ma przeliczenia na złote. Utwórz go ponownie później.",
			"The NBP rate could not be fetched, so the PDF has no PLN conversion. Create it again later.")}, nil
	case err != nil:
		return nil, nil, err
	case q.Provisional:
		return nil, []msg.Text{msg.T("Właściwy kurs NBP nie jest jeszcze opublikowany, więc PDF nie ma przeliczenia na złote. Utwórz go ponownie później.",
			"The applicable NBP rate has not been published yet, so the PDF has no PLN conversion. Create it again later.")}, nil
	}
	return &store.Rate{Rate: q.Rate, Table: q.Table, Date: q.Date}, nil, nil
}

// datesOf odczytuje z pliku XML to, od czego zależą daty podatkowe: daty i stawki pozycji.
func datesOf(doc fa3.Faktura) model.Invoice {
	inv := model.Invoice{IssueDate: doc.Fa.P1, SaleDateMode: model.SingleDate, SaleDate: doc.Fa.P6}
	if p := doc.Fa.OkresFa; p != nil {
		inv.SaleDateMode, inv.PeriodTo = model.Period, p.Do
	}
	for _, l := range doc.Fa.FaWiersz {
		inv.Items = append(inv.Items, model.Item{VatRate: l.P12})
	}
	return inv
}

func sameNumber(a, b string) bool {
	x, errA := decimal.NewFromString(a)
	y, errB := decimal.NewFromString(b)
	return errA == nil && errB == nil && x.Equal(y)
}

// missingGlyphs ostrzega o znakach z danych faktury, których nie ma w czcionce PDF.
func missingGlyphs(data []byte) ([]msg.Text, error) {
	missing, err := pdf.Missing(string(data))
	if err != nil || missing == "" {
		return nil, err
	}
	return []msg.Text{msg.Tf("Tych znaków nie da się pokazać na PDF, zastąpi je □: %s", "These characters cannot be shown on the PDF and are replaced with □: %s", missing)}, nil
}

func (s *Server) invoicePDF(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	v, err := s.store.Invoice(r.Context(), id)
	if err != nil {
		return invoiceError(err)
	}
	lang := r.PathValue("lang")
	data, err := s.store.PDF(r.Context(), id, lang)
	if errors.Is(err, store.ErrNotFound) {
		return notFound(noPDF)
	}
	if err != nil {
		return err
	}
	return sendFile(w, "application/pdf", "attachment", "FA_"+safeName(v.Number)+"_"+safeName(lang)+".pdf", data)
}

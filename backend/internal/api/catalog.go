package api

import (
	"errors"
	"maps"
	"net/http"
	"slices"
	"sync"

	"github.com/k0wal45/fakturownik/internal/model"
	"github.com/k0wal45/fakturownik/internal/msg"
	"github.com/k0wal45/fakturownik/internal/nbp"
	"github.com/k0wal45/fakturownik/internal/pdf"
	"github.com/k0wal45/fakturownik/internal/store"
	"github.com/k0wal45/fakturownik/internal/vies"
)

// ---------- słowniki ----------

type country struct {
	Code  string      `json:"code"`
	Label model.Label `json:"label"`
}

type dictionaries struct {
	Scenarios      []model.Scenario `json:"scenarios"`
	VatRates       []model.VatRate  `json:"vatRates"`
	PaymentMethods []model.Option   `json:"paymentMethods"`
	InvoiceTypes   []model.Option   `json:"invoiceTypes"`
	Currencies     []string         `json:"currencies"`
	Units          []string         `json:"units"`
	ExemptionBases []string         `json:"exemptionBases"`
	GTU            []string         `json:"gtu"`
	Countries      []country        `json:"countries"`
	EUVatPrefixes  []country        `json:"euVatPrefixes"`
	PDFLanguages   []country        `json:"pdfLanguages"`
	Ksef           ksefInfo         `json:"ksef"`
}

type ksefInfo struct {
	Env      string `json:"env"`
	AppURL   string `json:"appUrl"`
	OnlyFrom string `json:"onlyFrom"` // od tej daty wystawienia KSeF jest obowiązkowy
}

var pdfLanguageNames = map[string]model.Label{
	"en": {PL: "angielski", EN: "English"}, "pl": {PL: "polski", EN: "Polish"}, "cs": {PL: "czeski", EN: "Czech"},
}

var allDictionaries = sync.OnceValue(func() dictionaries {
	named := func(codes []string) []country {
		out := make([]country, len(codes))
		for i, c := range codes {
			out[i] = country{c, model.Label{PL: model.CountryName(c, "pl"), EN: model.CountryName(c, "en")}}
		}
		return out
	}
	return dictionaries{
		Scenarios: model.Scenarios, VatRates: model.VatRates, PaymentMethods: model.PaymentMethods, InvoiceTypes: model.InvoiceTypes,
		Currencies: model.Currencies, Units: model.Units, ExemptionBases: model.ExemptionBases, GTU: model.GTUCodes,
		Countries:     named(model.Countries),
		EUVatPrefixes: named(slices.Sorted(maps.Keys(model.EUVatPrefixes))),
	}
})

func (s *Server) dictionaries(w http.ResponseWriter, _ *http.Request) error {
	d := allDictionaries()
	for _, lang := range pdf.Languages {
		d.PDFLanguages = append(d.PDFLanguages, country{lang, pdfLanguageNames[lang]})
	}
	d.Ksef = ksefInfo{Env: s.ksef.Name, AppURL: s.ksef.AppURL, OnlyFrom: model.KsefOnlyFrom}
	writeJSON(w, http.StatusOK, d)
	return nil
}

// ---------- sprzedawca ----------

// invalid to odpowiedź 422 z błędami pól.
func invalid(fields msg.Fields) *apiError {
	e := fail(http.StatusUnprocessableEntity, "validation_failed", msg.T("Popraw zaznaczone pola.", "Please correct the marked fields."))
	e.fields = fields
	return e
}

// getSeller zwraca profil albo null, gdy jeszcze go nie ma.
func (s *Server) getSeller(w http.ResponseWriter, r *http.Request) error {
	seller, err := s.store.Seller(r.Context())
	if errors.Is(err, store.ErrNotFound) {
		writeJSON(w, http.StatusOK, nil)
		return nil
	}
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, seller)
	return nil
}

func (s *Server) putSeller(w http.ResponseWriter, r *http.Request) error {
	var in model.Seller
	if err := decodeJSON(w, r, &in, maxBodyBytes); err != nil {
		return err
	}
	in.Normalize()
	if f := in.Validate(); len(f) > 0 {
		return invalid(f)
	}
	if err := s.store.SaveSeller(r.Context(), in); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, in)
	return nil
}

// ---------- kontrahenci ----------

func contractorError(err error) error {
	switch {
	case errors.Is(err, store.ErrNotFound):
		return notFound(msg.T("Nie znaleziono kontrahenta.", "Contractor not found."))
	case errors.Is(err, store.ErrDuplicate):
		return fail(http.StatusConflict, "duplicate", msg.T("Kontrahent z tym identyfikatorem już istnieje.", "A contractor with this identifier already exists."))
	}
	return err
}

func decodeBuyer(w http.ResponseWriter, r *http.Request) (model.Buyer, error) {
	var in model.Buyer
	if err := decodeJSON(w, r, &in, maxBodyBytes); err != nil {
		return in, err
	}
	in.Normalize()
	if f := in.Validate(""); len(f) > 0 {
		return in, invalid(f)
	}
	return in, nil
}

func (s *Server) listContractors(w http.ResponseWriter, r *http.Request) error {
	list, err := s.store.Contractors(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, list)
	return nil
}

func (s *Server) createContractor(w http.ResponseWriter, r *http.Request) error {
	in, err := decodeBuyer(w, r)
	if err != nil {
		return err
	}
	c, err := s.store.CreateContractor(r.Context(), in)
	if err != nil {
		return contractorError(err)
	}
	writeJSON(w, http.StatusCreated, c)
	return nil
}

func (s *Server) updateContractor(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	in, err := decodeBuyer(w, r)
	if err != nil {
		return err
	}
	if err := s.store.UpdateContractor(r.Context(), id, in); err != nil {
		return contractorError(err)
	}
	writeJSON(w, http.StatusOK, store.Contractor{ID: id, Buyer: in})
	return nil
}

func (s *Server) deleteContractor(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	if err := s.store.DeleteContractor(r.Context(), id); err != nil {
		return contractorError(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// ---------- NBP i VIES ----------

var (
	nbpNoRate = msg.T("NBP nie opublikował kursu dla tej daty. Wpisz kurs ręcznie.", "NBP has not published a rate for this date. Enter the rate manually.")
	nbpDown   = msg.T("Nie udało się pobrać kursu z NBP. Spróbuj później albo wpisz kurs ręcznie.", "Could not get the rate from NBP. Try again later or enter it manually.")
)

// nbpRate zwraca kurs z ostatniej tabeli A sprzed podanego dnia.
func (s *Server) nbpRate(w http.ResponseWriter, r *http.Request) error {
	date, err := queryDate(r)
	if err != nil {
		return err
	}
	q, err := s.nbp.Before(r.Context(), r.URL.Query().Get("currency"), date, s.today())
	switch {
	case errors.Is(err, nbp.ErrCurrency):
		return badRequest(msg.T("Nieobsługiwana waluta.", "Unsupported currency."))
	case errors.Is(err, nbp.ErrNoRate):
		return notFound(nbpNoRate)
	case errors.Is(err, nbp.ErrUnavailable):
		return fail(http.StatusBadGateway, "nbp_unavailable", nbpDown)
	case err != nil:
		return err
	}
	writeJSON(w, http.StatusOK, q)
	return nil
}

// checkVIES działa tylko na żądanie użytkownika: wysyła numer nabywcy do Komisji Europejskiej.
func (s *Server) checkVIES(w http.ResponseWriter, r *http.Request) error {
	b := model.Buyer{IDType: model.BuyerEUVAT, KodUE: r.URL.Query().Get("country"), NrVatUE: r.URL.Query().Get("number")}
	b.Normalize()
	for _, field := range []string{"kodUE", "nrVatUE"} {
		if text, bad := b.Validate("")[field]; bad {
			return invalid(msg.Fields{field: text})
		}
	}
	res, err := s.vies.Check(r.Context(), b.KodUE, b.NrVatUE)
	if errors.Is(err, vies.ErrUnavailable) {
		return fail(http.StatusBadGateway, "vies_unavailable", msg.T("VIES chwilowo nie odpowiada. Numer można sprawdzić później.",
			"VIES is not responding at the moment. You can check the number later."))
	}
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, res)
	return nil
}

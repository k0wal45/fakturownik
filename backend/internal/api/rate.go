package api

import (
	"cmp"
	"context"
	"errors"
	"log"
	"time"

	"github.com/shopspring/decimal"

	"github.com/k0wal45/fakturownik/internal/fa3"
	"github.com/k0wal45/fakturownik/internal/model"
	"github.com/k0wal45/fakturownik/internal/nbp"
	"github.com/k0wal45/fakturownik/internal/store"
)

// viewRateTimeout: strona faktury ma się otworzyć także wtedy, gdy NBP nie odpowiada.
const viewRateTimeout = 3 * time.Second

// rateUnknown mówi, że kursu nie ma, ale to nie jest błąd aplikacji.
func rateUnknown(err error) bool {
	return errors.Is(err, nbp.ErrNoRate) || errors.Is(err, nbp.ErrUnavailable) || errors.Is(err, nbp.ErrCurrency)
}

// findRate szuka kursu obowiązującego pliku XML. Kurs z NBP może być tymczasowy.
// nil: faktura w złotych albo plik ma w pozycjach inny kurs niż zapisany.
func (s *Server) findRate(ctx context.Context, v store.Invoice, doc fa3.Faktura) (*store.Rate, error) {
	currency := doc.Fa.KodWaluty
	if currency == "PLN" {
		return nil, nil
	}
	reference := doc.Dates().RateReference().Date
	// plik z KSeF mógł zmienić walutę albo daty, wtedy zapisany kurs już nie pasuje
	saved := v.Rate
	if saved != nil && (saved.Provisional || currency != v.Data.Currency || saved.Table != "" && reference != v.Data.RateReference().Date) {
		saved = nil
	}
	// kurs zapisany w fakturze jest wiążący: inny byłby niezgodny z XML
	if inXML := doc.Fa.Rate(); inXML != "" {
		if saved == nil || !sameNumber(saved.Rate, inXML) {
			return nil, nil
		}
		return saved, nil
	}
	if saved != nil {
		return saved, nil
	}
	// do wersji 0.2.0 kurs wpisany ręcznie nie był zapisywany przy wyłączonym przeliczeniu
	if v.Data.ExchangeRate.Mode == model.RateManual && currency == v.Data.Currency {
		return &store.Rate{Rate: v.Data.ExchangeRate.Rate}, nil
	}
	return s.nbpBefore(ctx, currency, reference)
}

func (s *Server) nbpBefore(ctx context.Context, currency, reference string) (*store.Rate, error) {
	q, err := s.nbp.Before(ctx, currency, reference, s.today())
	if err != nil {
		return nil, err
	}
	return &store.Rate{Rate: q.Rate, Table: q.Table, Date: q.Date, Provisional: q.Provisional}, nil
}

// shownRate to kurs do pokazania na stronie faktury; nil, gdy nie ma jednego kursu.
func (s *Server) shownRate(ctx context.Context, v store.Invoice, doc fa3.Faktura) (*store.Rate, error) {
	ctx, cancel := context.WithTimeout(ctx, viewRateTimeout)
	defer cancel()
	inXML := doc.Fa.Rate()
	for _, l := range doc.Fa.FaWiersz {
		if l.KursWaluty != "" && !sameNumber(l.KursWaluty, inXML) {
			return nil, nil // plik spoza tej aplikacji może mieć różne kursy w pozycjach
		}
	}
	rate, err := s.findRate(ctx, v, doc)
	switch {
	case err != nil && rateUnknown(err):
		log.Printf("NBP: %v", err)
		return nil, nil
	case err != nil:
		return nil, err
	case rate == nil && inXML != "":
		return &store.Rate{Rate: inXML}, nil
	}
	return rate, nil
}

// draftRate to kurs, jaki faktura dostałaby teraz. Nie jest zapisywany, bo daty mogą się zmienić.
func (s *Server) draftRate(ctx context.Context, inv model.Invoice) (*store.Rate, error) {
	if inv.Currency == "PLN" || inv.Currency == "" {
		return nil, nil
	}
	if inv.ExchangeRate.Mode == model.RateManual {
		if _, ok := model.ParseRate(inv.ExchangeRate.Rate); !ok {
			return nil, nil
		}
		return &store.Rate{Rate: inv.ExchangeRate.Rate}, nil
	}
	reference := inv.RateReference().Date
	if _, err := time.Parse(time.DateOnly, reference); err != nil {
		return nil, nil //nolint:nilerr // wersja robocza może nie mieć jeszcze daty
	}
	ctx, cancel := context.WithTimeout(ctx, viewRateTimeout)
	defer cancel()
	rate, err := s.nbpBefore(ctx, inv.Currency, reference)
	if err != nil && rateUnknown(err) {
		log.Printf("NBP: %v", err)
		return nil, nil
	}
	return rate, err
}

// keepRate zapisuje kurs faktury, która jeszcze go nie ma: z wersji do 0.2.0 albo z kursem tymczasowym.
// Kursu do pliku z KSeF nie zapisujemy, bo po usunięciu numeru KSeF znowu obowiązuje nasz plik.
func (s *Server) keepRate(ctx context.Context, v store.Invoice, rate *store.Rate) {
	if rate == nil || rate.Provisional || len(v.KsefXML) > 0 || v.Rate != nil && !v.Rate.Provisional {
		return
	}
	// ErrChanged: ktoś właśnie zmienił fakturę, a jej nowa wersja ma już własny kurs
	if err := s.store.SaveRate(ctx, v, *rate); err != nil && !errors.Is(err, store.ErrChanged) {
		log.Printf("zapis kursu: %v", err)
	}
}

// issuedRate zwraca kurs wystawionej faktury i jej kwotę brutto w złotych. Brakujący kurs przy okazji zapisuje.
func (s *Server) issuedRate(ctx context.Context, v store.Invoice) (*store.Rate, string, error) {
	doc, err := fa3.Read(v.ValidXML())
	if err != nil {
		return nil, "", err
	}
	rate, err := s.shownRate(ctx, v, doc)
	if err != nil || rate == nil {
		return nil, "", err
	}
	s.keepRate(ctx, v, rate)
	value, err := decimal.NewFromString(rate.Rate)
	if err != nil {
		return nil, "", err
	}
	gross, err := grossPLN(doc.Fa, value)
	return rate, gross, err
}

// grossPLN przelicza kwotę brutto na złote. VAT w złotych bierze z pliku XML, jeśli tam jest.
func grossPLN(fa fa3.Fa, rate decimal.Decimal) (string, error) {
	var err error
	amount := func(s string) decimal.Decimal {
		d, bad := decimal.NewFromString(cmp.Or(s, "0"))
		err = cmp.Or(err, bad)
		return d
	}
	var net decimal.Decimal
	for _, n := range fa.Nets() {
		net = net.Add(amount(n))
	}
	total := net.Mul(rate).Round(2)
	for _, vat := range [][2]string{{fa.P14_1, fa.P14_1W}, {fa.P14_2, fa.P14_2W}, {fa.P14_3, fa.P14_3W}, {fa.P14_4, fa.P14_4W}} {
		if vat[1] != "" {
			total = total.Add(amount(vat[1]))
		} else {
			total = total.Add(amount(vat[0]).Mul(rate).Round(2))
		}
	}
	return total.StringFixed(2), err
}

// convertsFile mówi, czy plik PDF o tej nazwie ma mieć przeliczenie.
func convertsFile(c model.PlnConversion, name string) bool {
	if name == "pl" {
		return c.Polish
	}
	return c.Main
}

// defaultConversion: wybór z formularza ma pierwszeństwo przed zapamiętanym dla kontrahenta.
// Błąd odczytu wyboru tylko logujemy: po wystawieniu faktury skłoniłby użytkownika do wystawienia jej drugi raz.
func (s *Server) defaultConversion(ctx context.Context, inv model.Invoice) model.PlnConversion {
	if !inv.ShowPlnConversion {
		return model.PlnConversion{}
	}
	saved, err := s.store.PlnChoice(ctx, inv.Buyer)
	if err != nil {
		log.Printf("odczyt wyboru przeliczenia: %v", err)
	}
	c := inv.PlnConversion.Or(saved)
	return model.PlnConversion{Main: c.Main == nil || *c.Main, Polish: c.Polish == nil || *c.Polish}
}

// rememberFormChoice zapisuje dla kontrahenta wybór z formularza wystawionej faktury. before to jej poprzednia
// wystawiona wersja (nil, gdy jej nie było): wybór, którego użytkownik nie zmienił, mógł być potem
// zastąpiony nowszym przy tworzeniu PDF.
func (s *Server) rememberFormChoice(ctx context.Context, inv model.Invoice, before *model.Invoice) {
	c := inv.PlnConversion
	if before != nil && before.ShowPlnConversion && store.SameContractor(before.Buyer, inv.Buyer) {
		unchanged := func(now, old *bool) bool { return now != nil && old != nil && *now == *old }
		if unchanged(c.Main, before.PlnConversion.Main) {
			c.Main = nil
		}
		if unchanged(c.Polish, before.PlnConversion.Polish) {
			c.Polish = nil
		}
	}
	if inv.ShowPlnConversion && c != (model.PlnChoice{}) {
		s.saveChoice(ctx, inv.Buyer, c)
	}
}

// newestChoice przygotowuje kopię faktury: wybór zapamiętany dla kontrahenta jest nowszy niż ten z faktury.
func (s *Server) newestChoice(ctx context.Context, inv *model.Invoice) {
	if inv.Currency == "PLN" {
		return
	}
	saved, err := s.store.PlnChoice(ctx, inv.Buyer)
	if err != nil {
		log.Printf("odczyt wyboru przeliczenia: %v", err)
		return
	}
	if saved == (model.PlnChoice{}) {
		return
	}
	if !inv.ShowPlnConversion { // faktura z wersji do 0.2.0 z wyłączonym przeliczeniem
		off := false
		inv.ShowPlnConversion, inv.PlnConversion = true, model.PlnChoice{Main: &off, Polish: &off}
	}
	if saved.Main != nil {
		inv.PlnConversion.Main = nil
	}
	if saved.Polish != nil {
		inv.PlnConversion.Polish = nil
	}
}

// rememberConversion zapisuje dla kontrahenta wybór dotyczący plików, które właśnie powstały.
func (s *Server) rememberConversion(ctx context.Context, inv model.Invoice, variants []pdfVariant, shown func(name string) bool) {
	var choice model.PlnChoice
	selected := false
	for _, variant := range variants {
		on := shown(variant.name())
		selected = selected || on
		if variant.name() == "pl" {
			choice.Polish = &on
		} else if choice.Main == nil || on {
			choice.Main = &on
		}
	}
	// starsza faktura z przeliczeniem wyłączonym w formularzu: to nie był wybór dla kontrahenta
	if !selected && !inv.ShowPlnConversion {
		return
	}
	s.saveChoice(ctx, inv.Buyer, choice)
}

func (s *Server) saveChoice(ctx context.Context, b model.Buyer, c model.PlnChoice) {
	if err := s.store.SavePlnChoice(ctx, b, c); err != nil {
		log.Printf("zapis wyboru przeliczenia: %v", err)
	}
}

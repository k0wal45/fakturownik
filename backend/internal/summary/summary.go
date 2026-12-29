// Package summary liczy podsumowanie miesiąca: przychód, dane do VAT-UE, koszty i dochód.
// Danymi faktur są ich pliki XML, więc wynik zgadza się z tym, co jest w KSeF.
package summary

import (
	"cmp"
	"slices"
	"time"

	"github.com/shopspring/decimal"

	"github.com/k0wal45/fakturownik/internal/fa3"
	"github.com/k0wal45/fakturownik/internal/workdays"
)

// Source to wystawiona faktura.
type Source struct {
	ID   int64
	Doc  fa3.Faktura
	Rate string // kurs zapisany poza plikiem XML; może być pusty
}

// Cost to suma kosztów w kategorii.
type Cost struct {
	Category string `json:"category"`
	Total    string `json:"total"`
}

// Rodzaj transakcji w VAT-UE.
const (
	Services = "SERVICES" // część E: usługi, stawka "np II"
	Goods    = "GOODS"    // część C: dostawy towarów, stawka "0 WDT"
)

// Invoice to wiersz przychodu.
type Invoice struct {
	ID       int64   `json:"id"`
	Number   string  `json:"number"`
	Buyer    string  `json:"buyer"`
	SaleDate string  `json:"saleDate"`
	Currency string  `json:"currency"`
	Net      string  `json:"net"`
	Rate     string  `json:"rate"`   // pusty dla PLN i gdy kursu nie ma
	NetPLN   *string `json:"netPln"` // nil, gdy brakuje kursu
}

// VATUERow to wiersz informacji podsumowującej.
type VATUERow struct {
	Country    string `json:"country"`
	Number     string `json:"number"`
	Kind       string `json:"kind"`
	Triangular bool   `json:"triangular"` // procedura uproszczona, w formularzu osobna pozycja
	Total      string `json:"total"`      // pełne złote
}

// Report to podsumowanie miesiąca. Kwoty są tekstem, np. "1920.00".
type Report struct {
	Month         string     `json:"month"`
	Invoices      []Invoice  `json:"invoices"`
	Revenue       string     `json:"revenue"`
	MissingRates  int        `json:"missingRates"` // faktury nieujęte w sumie
	VATUE         []VATUERow `json:"vatUe"`
	VATUEDeadline string     `json:"vatUeDeadline"`
	VATUEMissing  int        `json:"vatUeMissing"` // faktury z UE pominięte z braku kursu
	Costs         []Cost     `json:"costs"`
	CostsTotal    string     `json:"costsTotal"`
	Income        string     `json:"income"`
	SellerPaysVAT bool       `json:"sellerPaysVat"`
}

// CostSum to suma kosztów brutto w kategorii, w groszach.
type CostSum struct {
	Category string
	Grosze   int64
}

// Compute wybiera z faktur te z podanego miesiąca i liczy sumy. costs dotyczą już tylko tego miesiąca.
//
// Przychód i usługi w VAT-UE należą do miesiąca wykonania. WDT należy w VAT-UE do miesiąca,
// w którym powstał obowiązek podatkowy (art. 100 ust. 3 ustawy o VAT).
func Compute(month time.Time, invoices []Source, costs []CostSum) (Report, error) {
	r := Report{
		Month: month.Format("2006-01"), Invoices: []Invoice{}, VATUE: []VATUERow{}, Costs: []Cost{},
		VATUEDeadline: Deadline(month).Format(time.DateOnly),
	}
	var revenue decimal.Decimal
	type key struct {
		country, number, kind string
		triangular            bool
	}
	euTotals := map[key]decimal.Decimal{}
	for _, src := range invoices {
		fa, dates := src.Doc.Fa, src.Doc.Dates()
		rate, known, err := rateOf(src)
		if err != nil {
			return r, err
		}
		if sold := dates.SaleEnd(); inMonth(sold, r.Month) {
			net, err := sum(fa.Nets()...)
			if err != nil {
				return r, err
			}
			row := Invoice{ID: src.ID, Number: fa.P2, Buyer: src.Doc.Podmiot2.DaneIdentyfikacyjne.Nazwa, SaleDate: sold, Currency: fa.KodWaluty, Net: net.StringFixed(2)}
			if known {
				converted := net.Mul(rate).Round(2)
				revenue = revenue.Add(converted)
				text := converted.StringFixed(2)
				row.NetPLN = &text
				if fa.KodWaluty != "PLN" {
					row.Rate = rate.String()
				}
			} else {
				r.MissingRates++
			}
			r.Invoices = append(r.Invoices, row)
		}
		missing := false
		for _, part := range []struct{ kind, net, date string }{
			{Services, fa.P13_9, dates.SaleEnd()},
			{Goods, fa.P13_6_2, dates.WDTTaxPoint()},
		} {
			if part.net == "" || !inMonth(part.date, r.Month) {
				continue
			}
			if !known {
				missing = true
				continue
			}
			net, err := sum(part.net)
			if err != nil {
				return r, err
			}
			buyer := src.Doc.Podmiot2.DaneIdentyfikacyjne
			k := key{buyer.KodUE, buyer.NrVatUE, part.kind, part.kind == Goods && fa.Adnotacje.P23 == "1"}
			euTotals[k] = euTotals[k].Add(net.Mul(rate).Round(2))
		}
		if missing {
			r.VATUEMissing++
		}
	}
	for k, total := range euTotals {
		r.VATUE = append(r.VATUE, VATUERow{k.country, k.number, k.kind, k.triangular, total.StringFixed(0)})
	}
	slices.SortFunc(r.VATUE, func(a, b VATUERow) int {
		return cmp.Or(cmp.Compare(a.Country, b.Country), cmp.Compare(a.Number, b.Number), cmp.Compare(b.Kind, a.Kind), cmp.Compare(btoi(a.Triangular), btoi(b.Triangular)))
	})
	slices.SortStableFunc(r.Invoices, func(a, b Invoice) int { return cmp.Compare(a.SaleDate, b.SaleDate) })

	var spent int64
	for _, c := range costs {
		spent += c.Grosze
		r.Costs = append(r.Costs, Cost{c.Category, decimal.New(c.Grosze, -2).StringFixed(2)})
	}
	total := decimal.New(spent, -2)
	r.Revenue, r.CostsTotal, r.Income = revenue.StringFixed(2), total.StringFixed(2), revenue.Sub(total).StringFixed(2)
	return r, nil
}

// Deadline to termin złożenia VAT-UE: 25. dzień następnego miesiąca, a gdy jest wolny,
// najbliższy dzień roboczy po nim.
func Deadline(month time.Time) time.Time {
	return workdays.OnOrAfter(time.Date(month.Year(), month.Month()+1, 25, 0, 0, 0, 0, time.UTC))
}

func inMonth(date, month string) bool {
	return len(date) == len(time.DateOnly) && date[:len(month)] == month
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// rateOf zwraca kurs do przeliczenia na złote. known = false: faktura nie ma jednego kursu.
func rateOf(src Source) (rate decimal.Decimal, known bool, err error) {
	if src.Doc.Fa.KodWaluty == "PLN" {
		return decimal.New(1, 0), true, nil
	}
	text := src.Doc.Fa.Rate()
	if text == "" {
		text = src.Rate
	}
	if text == "" {
		return rate, false, nil
	}
	if rate, err = decimal.NewFromString(text); err != nil {
		return rate, false, err
	}
	// plik z KSeF spoza tej aplikacji może mieć różne kursy w pozycjach
	for _, l := range src.Doc.Fa.FaWiersz {
		if other, err := decimal.NewFromString(l.KursWaluty); err == nil && !other.Equal(rate) {
			return rate, false, nil
		}
	}
	return rate, true, nil
}

func sum(amounts ...string) (total decimal.Decimal, err error) {
	for _, a := range amounts {
		if a == "" {
			continue
		}
		d, err := decimal.NewFromString(a)
		if err != nil {
			return total, err
		}
		total = total.Add(d)
	}
	return total, nil
}

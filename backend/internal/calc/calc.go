// Package calc liczy kwoty faktury: wartości pozycji, sumy według stawek i VAT.
// VAT jest liczony metodą „od sumy” (art. 106e ust. 1 pkt 14 ustawy o VAT):
// od sumy netto w danej stawce, z zaokrągleniem do grosza (połówki w górę).
package calc

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/shopspring/decimal"

	"github.com/k0wal45/fakturownik/internal/model"
)

// Money to kwota z dokładnie dwoma miejscami po przecinku; w JSON tekst "1920.00".
type Money struct{ decimal.Decimal }

func money(d decimal.Decimal) Money { return Money{d.Round(2)} }

func (m Money) String() string { return m.StringFixed(2) }

func (m Money) MarshalJSON() ([]byte, error) { return json.Marshal(m.String()) }

// Group to podsumowanie jednej stawki.
type Group struct {
	Rate   string `json:"rate"`
	Net    Money  `json:"net"`
	VAT    Money  `json:"vat"`
	Gross  Money  `json:"gross"`
	VATPLN *Money `json:"vatPln,omitempty"` // P_14_xW: tylko waluta obca i stawka z VAT
}

// Result to komplet kwot faktury.
type Result struct {
	LineNet []Money `json:"lineNet"` // P_11 kolejnych pozycji
	Groups  []Group `json:"groups"`
	Net     Money   `json:"net"`
	VAT     Money   `json:"vat"`
	Gross   Money   `json:"gross"` // P_15
	VATPLN  *Money  `json:"vatPln,omitempty"`
	NetPLN  *Money  `json:"netPln,omitempty"` // informacyjnie, nie trafia do XML
}

// limit z zapasem poniżej TKwotowy (16 cyfr części całkowitej)
var maxAmount = decimal.New(1, 13)

// ErrTooLarge: kwota nie zmieści się w schemacie FA(3).
var ErrTooLarge = errors.New("kwota faktury jest zbyt duża")

// Compute liczy kwoty. rate to kurs waluty (nil dla PLN lub gdy nieznany).
// Wymaga pozycji sprawdzonych przez model.Invoice.Validate.
func Compute(items []model.Item, rate *decimal.Decimal) (Result, error) {
	res := Result{LineNet: make([]Money, 0, len(items)), Groups: []Group{}}
	netByRate := map[string]decimal.Decimal{}
	for n, it := range items {
		qty, okQty := model.ParseQuantity(it.Quantity)
		price, okPrice := model.ParseUnitPrice(it.UnitPrice)
		if _, okRate := model.RateByCode(it.VatRate); !okQty || !okPrice || !okRate {
			return Result{}, fmt.Errorf("pozycja %d ma nieprawidłowe dane", n+1)
		}
		net := money(qty.Mul(price))
		res.LineNet = append(res.LineNet, net)
		netByRate[it.VatRate] = netByRate[it.VatRate].Add(net.Decimal)
	}

	var net, vat, vatPLN decimal.Decimal
	for _, r := range model.VatRates { // stała kolejność grup
		sum, ok := netByRate[r.Code]
		if !ok {
			continue
		}
		g := Group{Rate: r.Code, Net: money(sum)}
		g.VAT = money(sum.Mul(decimal.New(r.Percent, -2)))
		g.Gross = money(g.Net.Add(g.VAT.Decimal))
		if rate != nil && r.Percent > 0 {
			converted := money(g.VAT.Mul(*rate))
			g.VATPLN = &converted
			vatPLN = vatPLN.Add(converted.Decimal)
			total := money(vatPLN)
			res.VATPLN = &total
		}
		net, vat = net.Add(g.Net.Decimal), vat.Add(g.VAT.Decimal)
		res.Groups = append(res.Groups, g)
	}
	res.Net, res.VAT, res.Gross = money(net), money(vat), money(net.Add(vat))
	if res.Gross.GreaterThan(maxAmount) {
		return Result{}, ErrTooLarge
	}
	if rate != nil {
		converted := money(net.Mul(*rate))
		res.NetPLN = &converted
	}
	return res, nil
}

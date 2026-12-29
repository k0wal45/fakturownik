package fa3

import (
	"errors"
	"strconv"
	"time"

	"github.com/shopspring/decimal"

	"github.com/k0wal45/fakturownik/internal/calc"
	"github.com/k0wal45/fakturownik/internal/model"
)

// Input to komplet danych do zbudowania XML.
type Input struct {
	Invoice model.Invoice // po Normalize i Validate
	Seller  model.Seller
	Totals  calc.Result
	Rate    *decimal.Decimal // kurs waluty; wymagany, gdy na fakturze w walucie obcej jest VAT
	Created time.Time
	Version string
}

// ErrMissingRate: faktura w walucie obcej z polskim VAT-em bez kursu.
var ErrMissingRate = errors.New("brak kursu waluty do przeliczenia VAT na złote")

// Build mapuje dane na FA(3).
func Build(in Input) (Faktura, error) {
	inv := in.Invoice
	needsRate := inv.Currency != "PLN" && inv.HasTaxedItems()
	if needsRate && in.Rate == nil {
		return Faktura{}, ErrMissingRate
	}
	f := Faktura{
		Naglowek: Naglowek{
			KodFormularza:     KodFormularza{KodSystemowy: "FA (3)", WersjaSchemy: "1-0E", Value: "FA"},
			WariantFormularza: "3",
			DataWytworzeniaFa: in.Created.UTC().Format("2006-01-02T15:04:05Z"),
			SystemInfo:        model.CleanText("Fakturownik " + in.Version),
		},
		Podmiot1: seller(in.Seller, inv),
		Podmiot2: buyer(inv.Buyer),
		Fa: Fa{
			KodWaluty:     inv.Currency,
			P1:            inv.IssueDate,
			P1M:           inv.IssuePlace,
			P2:            inv.Number,
			P15:           in.Totals.Gross.String(),
			Adnotacje:     annotations(inv),
			RodzajFaktury: inv.InvoiceType,
			Platnosc:      payment(inv.Payment),
		},
	}
	switch {
	case inv.SaleDateMode == model.Period:
		f.Fa.OkresFa = &OkresFa{Od: inv.PeriodFrom, Do: inv.PeriodTo}
	case inv.SaleDate != inv.IssueDate:
		// P_6 podaje się tylko wtedy, gdy różni się od daty wystawienia (art. 106e ust. 1 pkt 6)
		f.Fa.P6 = inv.SaleDate
	}
	f.Fa.setTotals(in.Totals, needsRate)
	for _, n := range inv.Notes {
		f.Fa.DodatkowyOpis = append(f.Fa.DodatkowyOpis, DodatkowyOpis{Klucz: n.Key, Wartosc: n.Value})
	}
	for i, it := range inv.Items {
		row, err := line(i, it, in.Totals.LineNet[i])
		if err != nil {
			return Faktura{}, err
		}
		if r, _ := model.RateByCode(it.VatRate); needsRate && r.Percent > 0 {
			row.KursWaluty = in.Rate.String()
		}
		f.Fa.FaWiersz = append(f.Fa.FaWiersz, row)
	}
	return f, nil
}

func seller(s model.Seller, inv model.Invoice) Podmiot1 {
	p := Podmiot1{
		DaneIdentyfikacyjne: DaneSprzedawcy{NIP: s.NIP, Nazwa: s.Name},
		Adres:               Adres{KodKraju: s.CountryCode, AdresL1: s.AddressL1, AdresL2: s.AddressL2},
		DaneKontaktowe:      contact(s.Email, s.Phone),
	}
	if inv.HasRate(model.RateNpII, model.RateWDT) || inv.Annotations.Triangular {
		p.PrefiksPodatnika = "PL"
	}
	return p
}

func buyer(b model.Buyer) Podmiot2 {
	id := DaneNabywcy{Nazwa: b.Name}
	switch b.IDType {
	case model.BuyerPLNIP:
		id.NIP = b.NIP
	case model.BuyerEUVAT:
		id.KodUE, id.NrVatUE = b.KodUE, b.NrVatUE
	case model.BuyerOtherID:
		id.KodKraju, id.NrID = b.IDCountry, b.NrID
	default:
		id.BrakID = Yes
	}
	return Podmiot2{
		DaneIdentyfikacyjne: id,
		Adres:               &Adres{KodKraju: b.CountryCode, AdresL1: b.AddressL1, AdresL2: b.AddressL2},
		DaneKontaktowe:      contact(b.Email, b.Phone),
		JST:                 yesNo(b.JST),
		GV:                  yesNo(b.GV),
	}
}

func contact(email, phone string) []DaneKontaktowe {
	if email == "" && phone == "" {
		return nil
	}
	return []DaneKontaktowe{{Email: email, Telefon: phone}}
}

func annotations(inv model.Invoice) Adnotacje {
	a := inv.Annotations
	out := Adnotacje{
		P16: yesNo(a.CashMethod), P17: yesNo(a.SelfBilling), P18: yesNo(inv.ReverseCharge()), P18A: yesNo(a.SplitPayment),
		NoweSrodkiTransportu: NoweSrodkiTransportu{P22N: Yes},
		P23:                  yesNo(a.Triangular),
		PMarzy:               PMarzy{PMarzyN: Yes},
	}
	if !inv.HasRate(model.RateZW) {
		out.Zwolnienie.P19N = Yes
		return out
	}
	out.Zwolnienie.P19 = Yes
	switch a.Exemption.Kind {
	case model.ExemptionDirective:
		out.Zwolnienie.P19B = a.Exemption.Text
	case model.ExemptionOther:
		out.Zwolnienie.P19C = a.Exemption.Text
	default:
		out.Zwolnienie.P19A = a.Exemption.Text
	}
	return out
}

func payment(p model.Payment) *Platnosc {
	out := Platnosc{FormaPlatnosci: p.Method}
	if p.Paid {
		out.Zaplacono, out.DataZaplaty = Yes, p.PaidDate
	}
	if p.DueDate != "" {
		out.TerminPlatnosci = []TerminPlatnosci{{Termin: p.DueDate}}
	}
	if p.IBAN != "" {
		out.RachunekBankowy = []RachunekBankowy{{NrRB: p.IBAN, SWIFT: p.SWIFT, NazwaBanku: p.BankName}}
	}
	if !p.Paid && p.Method == "" && out.TerminPlatnosci == nil && out.RachunekBankowy == nil {
		return nil
	}
	return &out
}

func line(i int, it model.Item, net calc.Money) (FaWiersz, error) {
	qty, okQty := model.ParseQuantity(it.Quantity)
	price, okPrice := model.ParseUnitPrice(it.UnitPrice)
	if !okQty || !okPrice {
		return FaWiersz{}, errors.New("pozycja faktury nie przeszła walidacji")
	}
	return FaWiersz{
		NrWierszaFa: strconv.Itoa(i + 1),
		P7:          it.Name, PKWiU: it.PKWiU, CN: it.CN,
		P8A: it.Unit, P8B: qty.String(), P9A: price.String(), P11: net.String(), P12: it.VatRate, GTU: it.GTU,
	}, nil
}

func yesNo(v bool) string {
	if v {
		return Yes
	}
	return No
}

// setTotals wpisuje sumy do pól P_13_x, P_14_x i P_14_xW. Stawki 23 i 22 (oraz
// 8 i 7, 4 i 3) mają wspólne pola.
func (f *Fa) setTotals(t calc.Result, withPLN bool) {
	type sums struct{ net, vat, pln decimal.Decimal }
	byField := map[string]sums{}
	for _, g := range t.Groups {
		s := byField[netField[g.Rate]]
		s.net, s.vat = s.net.Add(g.Net.Decimal), s.vat.Add(g.VAT.Decimal)
		if g.VATPLN != nil {
			s.pln = s.pln.Add(g.VATPLN.Decimal)
		}
		byField[netField[g.Rate]] = s
	}
	for field, s := range byField {
		net := s.net.StringFixed(2)
		switch field {
		case "P_13_6_1":
			f.P13_6_1 = net
		case "P_13_6_2":
			f.P13_6_2 = net
		case "P_13_6_3":
			f.P13_6_3 = net
		case "P_13_7":
			f.P13_7 = net
		case "P_13_8":
			f.P13_8 = net
		case "P_13_9":
			f.P13_9 = net
		case "P_13_10":
			f.P13_10 = net
		default:
			vat, pln := s.vat.StringFixed(2), ""
			if withPLN {
				pln = s.pln.StringFixed(2)
			}
			switch field {
			case "P_13_1":
				f.P13_1, f.P14_1, f.P14_1W = net, vat, pln
			case "P_13_2":
				f.P13_2, f.P14_2, f.P14_2W = net, vat, pln
			case "P_13_3":
				f.P13_3, f.P14_3, f.P14_3W = net, vat, pln
			case "P_13_4":
				f.P13_4, f.P14_4, f.P14_4W = net, vat, pln
			}
		}
	}
}

// netField: pole sumy netto dla każdej stawki P_12.
var netField = map[string]string{
	"23": "P_13_1", "22": "P_13_1", "8": "P_13_2", "7": "P_13_2", "5": "P_13_3", "4": "P_13_4", "3": "P_13_4",
	"0 KR": "P_13_6_1", model.RateWDT: "P_13_6_2", "0 EX": "P_13_6_3",
	model.RateZW: "P_13_7", model.RateNpI: "P_13_8", model.RateNpII: "P_13_9", model.RateOO: "P_13_10",
}

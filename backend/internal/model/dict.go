package model

import "slices"

// Label to etykieta słownika w językach interfejsu.
type Label struct {
	PL string `json:"pl"`
	EN string `json:"en"`
}

// Stawki, do których odwołują się reguły.
const (
	RateWDT = "0 WDT"
	RateZW  = "zw"
	RateOO  = "oo"
	RateNpI = "np I"
	// RateNpII: usługi z art. 100 ust. 1 pkt 4 ustawy o VAT (art. 28b, podatnik z UE)
	RateNpII = "np II"
)

// VatRate to dozwolona wartość P_12 (typ TStawkaPodatku).
type VatRate struct {
	Code    string `json:"code"`
	Percent int64  `json:"percent"`
	Label   Label  `json:"label"`
	Hidden  bool   `json:"hidden"` // rzadkie: UI pokazuje je dopiero na żądanie
}

// VatRates w kolejności z XSD.
var VatRates = []VatRate{
	{Code: "23", Percent: 23, Label: Label{"23%", "23%"}},
	{Code: "22", Percent: 22, Label: Label{"22% (dawna stawka)", "22% (former rate)"}, Hidden: true},
	{Code: "8", Percent: 8, Label: Label{"8%", "8%"}},
	{Code: "7", Percent: 7, Label: Label{"7% (dawna stawka)", "7% (former rate)"}, Hidden: true},
	{Code: "5", Percent: 5, Label: Label{"5%", "5%"}},
	{Code: "4", Percent: 4, Label: Label{"4% (ryczałt, taksówki)", "4% (flat rate, taxis)"}, Hidden: true},
	{Code: "3", Percent: 3, Label: Label{"3% (ryczałt, taksówki)", "3% (flat rate, taxis)"}, Hidden: true},
	{Code: "0 KR", Label: Label{"0% w kraju", "0% domestic"}},
	{Code: RateWDT, Label: Label{"0% WDT (dostawa towarów do UE)", "0% intra-Community supply of goods"}},
	{Code: "0 EX", Label: Label{"0% eksport towarów", "0% export of goods"}},
	{Code: RateZW, Label: Label{"zw. (zwolnione z VAT)", "exempt from VAT"}},
	{Code: RateOO, Label: Label{"oo (odwrotne obciążenie w kraju)", "domestic reverse charge"}},
	{Code: RateNpI, Label: Label{"np I (poza Polską, np. firma spoza UE)", "np I (outside Poland, e.g. non-EU business)"}},
	{Code: RateNpII, Label: Label{"np II (usługa art. 28b dla podatnika z UE)", "np II (Art. 28b service, EU business)"}},
}

// RateByCode szuka stawki po kodzie.
func RateByCode(code string) (VatRate, bool) {
	i := slices.IndexFunc(VatRates, func(r VatRate) bool { return r.Code == code })
	if i < 0 {
		return VatRate{}, false
	}
	return VatRates[i], true
}

// exemptSellerRates: stawki dozwolone dla sprzedawcy zwolnionego z VAT.
var exemptSellerRates = []string{RateZW, RateNpI, RateNpII}

// Scenario to preset formularza: wartości domyślne i stawki do wyboru.
type Scenario struct {
	Code          string   `json:"code"`
	Label         Label    `json:"label"`
	BuyerIDType   string   `json:"buyerIdType"`
	VatRates      []string `json:"vatRates"` // pierwsza jest domyślna
	Currency      string   `json:"currency"`
	SaleDateMode  string   `json:"saleDateMode"`
	Unit          string   `json:"unit"`
	ReverseCharge bool     `json:"reverseCharge"`
}

// Scenarios: pierwszy jest domyślny.
var Scenarios = []Scenario{
	{Code: "EU_SERVICES_REVERSE_CHARGE", Label: Label{"Usługi dla firmy z UE (odwrotne obciążenie)", "Services for an EU business (reverse charge)"},
		BuyerIDType: BuyerEUVAT, VatRates: []string{RateNpII}, Currency: "EUR", SaleDateMode: Period, Unit: "dzień", ReverseCharge: true},
	{Code: "DOMESTIC_VAT", Label: Label{"Faktura krajowa z VAT", "Domestic invoice with VAT"},
		BuyerIDType: BuyerPLNIP, VatRates: []string{"23", "8", "5", "0 KR", RateZW}, Currency: "PLN", SaleDateMode: SingleDate, Unit: "szt."},
	{Code: "DOMESTIC_EXEMPT", Label: Label{"Faktura krajowa, sprzedawca zwolniony z VAT", "Domestic invoice, VAT-exempt seller"},
		BuyerIDType: BuyerPLNIP, VatRates: []string{RateZW}, Currency: "PLN", SaleDateMode: SingleDate, Unit: "usł."},
	{Code: "NON_EU_SERVICES", Label: Label{"Usługi dla firmy spoza UE", "Services for a non-EU business"},
		BuyerIDType: BuyerOtherID, VatRates: []string{RateNpI}, Currency: "USD", SaleDateMode: SingleDate, Unit: "usł."},
	{Code: "DOMESTIC_REVERSE_CHARGE", Label: Label{"Krajowe odwrotne obciążenie", "Domestic reverse charge"},
		BuyerIDType: BuyerPLNIP, VatRates: []string{RateOO}, Currency: "PLN", SaleDateMode: SingleDate, Unit: "szt.", ReverseCharge: true},
	{Code: "WDT", Label: Label{"Dostawa towarów do UE (WDT)", "Intra-Community supply of goods"},
		BuyerIDType: BuyerEUVAT, VatRates: []string{RateWDT}, Currency: "EUR", SaleDateMode: SingleDate, Unit: "szt."},
	{Code: "EXPORT_GOODS", Label: Label{"Eksport towarów poza UE", "Export of goods outside the EU"},
		BuyerIDType: BuyerOtherID, VatRates: []string{"0 EX"}, Currency: "USD", SaleDateMode: SingleDate, Unit: "szt."},
}

func knownScenario(code string) bool {
	return slices.ContainsFunc(Scenarios, func(s Scenario) bool { return s.Code == code })
}

// Currencies obsługiwane w formularzu (wszystkie są w tabeli A NBP i w TKodWaluty).
var Currencies = []string{"PLN", "EUR", "USD", "CZK", "GBP", "CHF"}

// Units to podpowiedzi jednostek; użytkownik może wpisać własną.
var Units = []string{"szt.", "godz.", "dzień", "usł.", "kpl.", "m-c", "kg", "m"}

// Option to pozycja prostej listy wyboru.
type Option struct {
	Code    string `json:"code"`
	Label   Label  `json:"label"`
	Enabled bool   `json:"enabled"`
}

// PaymentMethods: typ TFormaPlatnosci.
var PaymentMethods = []Option{
	{"1", Label{"gotówka", "cash"}, true},
	{"2", Label{"karta", "card"}, true},
	{"3", Label{"bon", "voucher"}, true},
	{"4", Label{"czek", "cheque"}, true},
	{"5", Label{"kredyt", "credit"}, true},
	{"6", Label{"przelew", "bank transfer"}, true},
	{"7", Label{"mobilna", "mobile"}, true},
}

// InvoiceTypes: typ TRodzajFaktury. Wersja 1 obsługuje tylko VAT.
var InvoiceTypes = []Option{
	{"VAT", Label{"faktura podstawowa", "standard invoice"}, true},
	{"KOR", Label{"korygująca", "corrective"}, false},
	{"ZAL", Label{"zaliczkowa", "advance payment"}, false},
	{"ROZ", Label{"rozliczeniowa", "settlement"}, false},
	{"UPR", Label{"uproszczona", "simplified"}, false},
	{"KOR_ZAL", Label{"korekta zaliczkowej", "corrective of advance"}, false},
	{"KOR_ROZ", Label{"korekta rozliczeniowej", "corrective of settlement"}, false},
}

// ExemptionBases to podpowiedzi podstawy zwolnienia (P_19A).
var ExemptionBases = []string{
	"art. 113 ust. 1 ustawy o VAT",
	"art. 113 ust. 9 ustawy o VAT",
	"art. 43 ust. 1 pkt … ustawy o VAT",
}

// GTUCodes: typ TGTU.
var GTUCodes = []string{
	"GTU_01", "GTU_02", "GTU_03", "GTU_04", "GTU_05", "GTU_06", "GTU_07",
	"GTU_08", "GTU_09", "GTU_10", "GTU_11", "GTU_12", "GTU_13",
}

func optionEnabled(list []Option, code string) bool {
	return slices.ContainsFunc(list, func(o Option) bool { return o.Code == code && o.Enabled })
}

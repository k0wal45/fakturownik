// Package model zawiera typy domenowe faktury (JSON z frontendu), słowniki
// i reguły walidacji. Backend jest źródłem prawdy: frontend tylko je powiela.
package model

import (
	"cmp"
	"slices"
	"time"
)

// Status podatnika VAT sprzedawcy.
const (
	ActiveVAT = "ACTIVE_VAT" // czynny podatnik VAT
	ExemptVAT = "EXEMPT"     // zwolniony z VAT (np. art. 113)
)

// Rodzaj identyfikatora nabywcy.
const (
	BuyerPLNIP   = "PL_NIP"
	BuyerEUVAT   = "EU_VAT"
	BuyerOtherID = "OTHER_ID"
	BuyerNone    = "NONE"
)

// Tryb daty sprzedaży.
const (
	SingleDate = "SINGLE_DATE"
	Period     = "PERIOD"
)

// Sposób ustalenia kursu waluty.
const (
	RateNBP    = "NBP"
	RateManual = "MANUAL"
)

// Rodzaj podstawy zwolnienia z VAT (P_19A, P_19B, P_19C).
const (
	ExemptionLaw       = "LAW"
	ExemptionDirective = "DIRECTIVE"
	ExemptionOther     = "OTHER"
)

// Seller to profil sprzedawcy (Podmiot1).
type Seller struct {
	NIP         string `json:"nip"`
	Name        string `json:"name"`
	CountryCode string `json:"countryCode"`
	AddressL1   string `json:"addressL1"`
	AddressL2   string `json:"addressL2"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	VatStatus   string `json:"vatStatus"`
	// domyślny rachunek, podpowiadany w nowych fakturach
	IBAN     string `json:"iban"`
	SWIFT    string `json:"swift"`
	BankName string `json:"bankName"`
}

// Buyer to nabywca (Podmiot2). Wypełnione są tylko pola właściwe dla IDType.
type Buyer struct {
	IDType      string `json:"idType"`
	NIP         string `json:"nip"`
	KodUE       string `json:"kodUE"`
	NrVatUE     string `json:"nrVatUE"`
	IDCountry   string `json:"idCountry"`
	NrID        string `json:"nrId"`
	Name        string `json:"name"`
	CountryCode string `json:"countryCode"`
	AddressL1   string `json:"addressL1"`
	AddressL2   string `json:"addressL2"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	JST         bool   `json:"jst"`
	GV          bool   `json:"gv"`
}

// Item to pozycja faktury (FaWiersz). Liczby są tekstem, żeby nigdy nie
// przechodziły przez typ zmiennoprzecinkowy.
type Item struct {
	Name      string `json:"name"`
	Unit      string `json:"unit"`
	Quantity  string `json:"quantity"`
	UnitPrice string `json:"unitPrice"`
	VatRate   string `json:"vatRate"`
	GTU       string `json:"gtu"`
	PKWiU     string `json:"pkwiu"`
	CN        string `json:"cn"`
}

// Note to para DodatkowyOpis (Klucz, Wartosc).
type Note struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// Exemption to podstawa zwolnienia z VAT.
type Exemption struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
}

// Annotations to element Adnotacje.
type Annotations struct {
	CashMethod    bool      `json:"cashMethod"`    // P_16
	SelfBilling   bool      `json:"selfBilling"`   // P_17
	ReverseCharge bool      `json:"reverseCharge"` // P_18; dla "np II" i "oo" zawsze tak
	SplitPayment  bool      `json:"splitPayment"`  // P_18A
	Triangular    bool      `json:"triangular"`    // P_23
	Exemption     Exemption `json:"exemption"`     // P_19A/B/C
}

// Payment to element Platnosc.
type Payment struct {
	DueDate  string `json:"dueDate"`
	Method   string `json:"method"`
	IBAN     string `json:"iban"`
	SWIFT    string `json:"swift"`
	BankName string `json:"bankName"`
	Paid     bool   `json:"paid"`
	PaidDate string `json:"paidDate"`
}

// ExchangeRate mówi, skąd wziąć kurs; Rate jest potrzebny tylko dla MANUAL.
type ExchangeRate struct {
	Mode string `json:"mode"`
	Rate string `json:"rate"`
}

// PlnConversion mówi, które wersje PDF mają kurs i przeliczenie na złote.
type PlnConversion struct {
	Main   bool `json:"main"`   // język wybrany dla nabywcy
	Polish bool `json:"polish"` // osobna wersja polska
}

// PlnChoice to wybór użytkownika dla PlnConversion; nil = nie wybrano.
type PlnChoice struct {
	Main   *bool `json:"main,omitempty"`
	Polish *bool `json:"polish,omitempty"`
}

// Or uzupełnia brakujące wybory z other.
func (c PlnChoice) Or(other PlnChoice) PlnChoice {
	return PlnChoice{Main: cmp.Or(c.Main, other.Main), Polish: cmp.Or(c.Polish, other.Polish)}
}

// Invoice to dane z formularza. Sprzedawcę dokłada backend z profilu.
type Invoice struct {
	Scenario     string       `json:"scenario"`
	OutsideKsef  bool         `json:"outsideKsef"`
	InvoiceType  string       `json:"invoiceType"`
	Number       string       `json:"number"`
	IssueDate    string       `json:"issueDate"`
	IssuePlace   string       `json:"issuePlace"`
	SaleDateMode string       `json:"saleDateMode"`
	SaleDate     string       `json:"saleDate"`
	PeriodFrom   string       `json:"periodFrom"`
	PeriodTo     string       `json:"periodTo"`
	Currency     string       `json:"currency"`
	Buyer        Buyer        `json:"buyer"`
	Items        []Item       `json:"items"`
	Notes        []Note       `json:"notes"`
	Annotations  Annotations  `json:"annotations"`
	Payment      Payment      `json:"payment"`
	ExchangeRate ExchangeRate `json:"exchangeRate"`
	// ShowPlnConversion: false wyłącza przeliczenie w każdej wersji (tak zapisywały je wersje do 0.2.0)
	ShowPlnConversion bool `json:"showPlnConversion"`
	// PlnConversion: wybór z formularza; czego nie wybrano, jest jak ostatnio dla tego kontrahenta
	PlnConversion PlnChoice `json:"plnConversion"`
}

// SaleEnd to data wykonania usługi lub dostawy: P_6, P_6_Do albo data wystawienia.
func (i Invoice) SaleEnd() string {
	switch {
	case i.SaleDateMode == Period:
		return i.PeriodTo
	case i.SaleDate != "":
		return i.SaleDate
	default:
		return i.IssueDate
	}
}

// Skąd pochodzi dzień odniesienia kursu.
const (
	ReferenceSale     = "SALE"      // wykonanie usługi lub dostawa
	ReferenceIssue    = "ISSUE"     // faktura wystawiona przed wykonaniem
	ReferenceWDT      = "WDT_ISSUE" // WDT: wystawienie faktury
	ReferenceWDTLimit = "WDT_LIMIT" // WDT: 15. dzień miesiąca po dostawie, bo faktura jest późniejsza
)

// RateReference to dzień, przed którym szukamy tabeli NBP.
type RateReference struct {
	Date string `json:"date"`
	Kind string `json:"kind"`
}

// RateReference wybiera dzień odniesienia według art. 31a ust. 1 i 2 ustawy o VAT: dzień
// wykonania, a gdy faktura powstała wcześniej, dzień jej wystawienia. Dla WDT liczy się
// obowiązek podatkowy, czyli zwykle wystawienie faktury.
// Daty w formacie RRRR-MM-DD porównują się poprawnie jako tekst.
func (i Invoice) RateReference() RateReference {
	if i.onlyWDT() {
		if point := i.WDTTaxPoint(); point < i.IssueDate {
			return RateReference{point, ReferenceWDTLimit}
		}
		return RateReference{i.IssueDate, ReferenceWDT}
	}
	if end := i.SaleEnd(); end != "" && end <= i.IssueDate {
		return RateReference{end, ReferenceSale}
	}
	return RateReference{i.IssueDate, ReferenceIssue}
}

// WDTTaxPoint to dzień powstania obowiązku podatkowego w WDT: wystawienie faktury, nie później
// niż 15. dzień miesiąca po miesiącu dostawy (art. 20 ust. 1 ustawy o VAT).
func (i Invoice) WDTTaxPoint() string {
	d, err := time.Parse(time.DateOnly, i.SaleEnd())
	if err != nil {
		return i.IssueDate
	}
	return min(i.IssueDate, time.Date(d.Year(), d.Month()+1, 15, 0, 0, 0, 0, time.UTC).Format(time.DateOnly))
}

func (i Invoice) onlyWDT() bool {
	return len(i.Items) > 0 && !slices.ContainsFunc(i.Items, func(it Item) bool { return it.VatRate != RateWDT })
}

// HasRate mówi, czy któraś pozycja ma podaną stawkę.
func (i Invoice) HasRate(codes ...string) bool {
	for _, it := range i.Items {
		for _, c := range codes {
			if it.VatRate == c {
				return true
			}
		}
	}
	return false
}

// HasTaxedItems mówi, czy na fakturze jest podatek do zapłaty w Polsce.
func (i Invoice) HasTaxedItems() bool {
	for _, it := range i.Items {
		if r, ok := RateByCode(it.VatRate); ok && r.Percent > 0 {
			return true
		}
	}
	return false
}

// RateRequired mówi, czy kurs musi trafić do XML (KursWaluty). XSD tego nie wymaga, ale
// Aplikacja Podatnika bez kursu zgłasza błąd przy każdej pozycji w obcej walucie, także bez VAT.
func (i Invoice) RateRequired() bool {
	return i.Currency != "PLN" && (!i.OutsideKsef || i.HasTaxedItems())
}

// KsefOnlyFrom to pierwszy dzień wystawienia, od którego kończy się zwolnienie z KSeF dla sprzedaży
// do 10 000 zł miesięcznie (art. 145m ustawy o VAT obowiązuje do 31.12.2026).
// Źródło: https://ksef.podatki.gov.pl/ponizej-10-000-zl/
const KsefOnlyFrom = "2027-01-01"

// NeedsKsef mówi, że faktura oznaczona „poza KSeF” ma datę, od której KSeF jest obowiązkowy.
// Zostają wyjątki (np. konsument), dlatego tylko ostrzegamy i prosimy o potwierdzenie.
func (i Invoice) NeedsKsef() bool { return i.OutsideKsef && i.IssueDate >= KsefOnlyFrom }

// ReverseCharge to ostateczna wartość P_18.
func (i Invoice) ReverseCharge() bool {
	return i.Annotations.ReverseCharge || i.HasRate(RateNpII, RateOO)
}

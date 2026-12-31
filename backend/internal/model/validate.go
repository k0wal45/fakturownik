package model

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/k0wal45/fakturownik/internal/msg"
)

const (
	maxItems = 500
	maxNotes = 50
	minDate  = "2006-01-01" // TDataT
	maxDate  = "2050-01-01"
	minPay   = "2016-07-01" // TData (płatności)
)

var (
	required     = msg.T("Pole wymagane.", "Required.")
	badDate      = msg.T("Nieprawidłowa data.", "Invalid date.")
	badChoice    = msg.T("Wybierz wartość z listy.", "Choose a value from the list.")
	badChars     = msg.T("Tekst zawiera znaki, których KSeF nie przyjmuje.", "The text contains characters KSeF does not accept.")
	badNIP       = msg.T("Nieprawidłowy NIP (10 cyfr z poprawną sumą kontrolną).", "Invalid Polish NIP (10 digits with a valid checksum).")
	badIBAN      = msg.T("Nieprawidłowy IBAN (błędna suma kontrolna lub długość).", "Invalid IBAN (wrong checksum or length).")
	badSWIFT     = msg.T("Nieprawidłowy kod SWIFT/BIC (8 lub 11 znaków).", "Invalid SWIFT/BIC code (8 or 11 characters).")
	badEmail     = msg.T("Nieprawidłowy adres e-mail.", "Invalid e-mail address.")
	emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+$`)
	vatUEPattern = regexp.MustCompile(`^[A-Z0-9+*]{1,12}$`) // TNrVatUE
)

// checker zbiera błędy pól.
type checker struct{ f msg.Fields }

func (c checker) text(field, value string, max int, isRequired bool) {
	switch {
	case value == "":
		if isRequired {
			c.f.Add(field, required)
		}
	case !ValidText(value):
		c.f.Add(field, badChars)
	case utf8.RuneCountInString(value) > max:
		c.f.Add(field, msg.Tf("Najwyżej %d znaków.", "At most %d characters.", max))
	}
}

func (c checker) date(field, value, from string, isRequired bool) bool {
	if value == "" {
		if isRequired {
			c.f.Add(field, required)
		}
		return false
	}
	if _, err := time.Parse(time.DateOnly, value); err != nil || value < from || value > maxDate {
		c.f.Add(field, badDate)
		return false
	}
	return true
}

func (c checker) choice(field, value string, allowed []string) bool {
	if !slices.Contains(allowed, value) {
		c.f.Add(field, badChoice)
		return false
	}
	return true
}

func (c checker) contact(prefix, email, phone string) {
	c.text(prefix+"email", email, 255, false)
	if email != "" && !emailPattern.MatchString(email) {
		c.f.Add(prefix+"email", badEmail)
	}
	c.text(prefix+"phone", phone, 16, false)
}

func (c checker) bank(prefix, iban, swift, bankName string) {
	if iban != "" && !ValidIBAN(iban) {
		c.f.Add(prefix+"iban", badIBAN)
	}
	if swift != "" && !swiftPattern.MatchString(swift) {
		c.f.Add(prefix+"swift", badSWIFT)
	}
	c.text(prefix+"bankName", bankName, 256, false)
}

func cleanIBAN(s string) string {
	s = CleanID(s)
	if len(s) == 26 && strings.Trim(s, "0123456789") == "" {
		return "PL" + s // polski numer rachunku wpisany bez kodu kraju
	}
	return s
}

// ---------- sprzedawca ----------

// Normalize porządkuje dane wpisane przez użytkownika.
func (s *Seller) Normalize() {
	s.NIP = strings.TrimPrefix(CleanID(s.NIP), "PL")
	for _, p := range []*string{&s.Name, &s.AddressL1, &s.AddressL2, &s.Email, &s.Phone, &s.BankName} {
		*p = CleanText(*p)
	}
	s.CountryCode = CleanID(s.CountryCode)
	s.IBAN, s.SWIFT = cleanIBAN(s.IBAN), CleanID(s.SWIFT)
}

// Validate sprawdza profil sprzedawcy.
func (s Seller) Validate() msg.Fields {
	c := checker{msg.Fields{}}
	if !ValidNIP(s.NIP) {
		c.f.Add("nip", badNIP)
	}
	c.text("name", s.Name, 512, true)
	c.choice("countryCode", s.CountryCode, Countries)
	c.text("addressL1", s.AddressL1, 512, true)
	c.text("addressL2", s.AddressL2, 512, false)
	c.contact("", s.Email, s.Phone)
	c.choice("vatStatus", s.VatStatus, []string{ActiveVAT, ExemptVAT})
	c.bank("", s.IBAN, s.SWIFT, s.BankName)
	return c.f
}

// ---------- nabywca ----------

// Normalize porządkuje dane i czyści identyfikatory niepasujące do wybranego typu.
func (b *Buyer) Normalize() {
	for _, p := range []*string{&b.NrID, &b.Name, &b.AddressL1, &b.AddressL2, &b.Email, &b.Phone} {
		*p = CleanText(*p)
	}
	b.NIP = strings.TrimPrefix(CleanID(b.NIP), "PL")
	b.KodUE, b.NrVatUE = CleanID(b.KodUE), CleanID(b.NrVatUE)
	b.IDCountry, b.CountryCode = CleanID(b.IDCountry), CleanID(b.CountryCode)
	// numer wpisany razem z prefiksem kraju: w XML prefiks ma osobne pole
	if p, ok := EUVatPrefixes[b.KodUE]; ok && !p.MatchString(b.NrVatUE) {
		if rest, found := strings.CutPrefix(b.NrVatUE, b.KodUE); found && p.MatchString(rest) {
			b.NrVatUE = rest
		}
	}
	if b.IDType != BuyerPLNIP {
		b.NIP = ""
	}
	if b.IDType != BuyerEUVAT {
		b.KodUE, b.NrVatUE = "", ""
	}
	if b.IDType != BuyerOtherID {
		b.IDCountry, b.NrID = "", ""
	}
}

// Validate sprawdza dane nabywcy; prefix to np. "buyer." albo "".
func (b Buyer) Validate(prefix string) msg.Fields {
	c := checker{msg.Fields{}}
	switch b.IDType {
	case BuyerPLNIP:
		if !ValidNIP(b.NIP) {
			c.f.Add(prefix+"nip", badNIP)
		}
	case BuyerEUVAT:
		pattern, known := EUVatPrefixes[b.KodUE]
		switch {
		case b.KodUE == "PL":
			c.f.Add(prefix+"kodUE", msg.T("Dla polskiej firmy wybierz identyfikator NIP: inaczej KSeF nie udostępni jej faktury.",
				"For a Polish business choose the NIP identifier: otherwise KSeF will not share the invoice with it."))
		case !known:
			c.f.Add(prefix+"kodUE", badChoice)
		case b.NrVatUE == "":
			c.f.Add(prefix+"nrVatUE", required)
		case !vatUEPattern.MatchString(b.NrVatUE) || !pattern.MatchString(b.NrVatUE):
			c.f.Add(prefix+"nrVatUE", msg.Tf("Nieprawidłowy numer VAT UE dla kraju %s (podaj go bez prefiksu kraju).",
				"Invalid EU VAT number for country %s (enter it without the country prefix).", b.KodUE))
		}
	case BuyerOtherID:
		if b.IDCountry != "" {
			c.choice(prefix+"idCountry", b.IDCountry, Countries)
		}
		c.text(prefix+"nrId", b.NrID, 50, true)
	case BuyerNone:
	default:
		c.f.Add(prefix+"idType", badChoice)
	}
	c.text(prefix+"name", b.Name, 512, true)
	c.choice(prefix+"countryCode", b.CountryCode, Countries)
	c.text(prefix+"addressL1", b.AddressL1, 512, true)
	c.text(prefix+"addressL2", b.AddressL2, 512, false)
	c.contact(prefix, b.Email, b.Phone)
	return c.f
}

// ---------- faktura ----------

// Normalize porządkuje dane formularza przed walidacją i zapisem.
func (i *Invoice) Normalize() {
	i.Buyer.Normalize()
	if i.Items == nil { // w JSON zawsze lista, nigdy null
		i.Items = []Item{}
	}
	if i.Notes == nil {
		i.Notes = []Note{}
	}
	for _, p := range []*string{&i.Number, &i.IssuePlace, &i.Annotations.Exemption.Text, &i.Payment.BankName} {
		*p = CleanText(*p)
	}
	for n := range i.Items {
		it := &i.Items[n]
		for _, p := range []*string{&it.Name, &it.Unit, &it.PKWiU, &it.CN} {
			*p = CleanText(*p)
		}
		it.Quantity, it.UnitPrice = strings.TrimSpace(it.Quantity), strings.TrimSpace(it.UnitPrice)
	}
	for n := range i.Notes {
		i.Notes[n].Key, i.Notes[n].Value = CleanText(i.Notes[n].Key), CleanText(i.Notes[n].Value)
	}
	i.Payment.IBAN, i.Payment.SWIFT = cleanIBAN(i.Payment.IBAN), CleanID(i.Payment.SWIFT)
	i.ExchangeRate.Rate = strings.TrimSpace(i.ExchangeRate.Rate)
	if i.SaleDateMode == Period {
		i.SaleDate = ""
	} else {
		i.PeriodFrom, i.PeriodTo = "", ""
	}
	if !i.HasRate(RateZW) {
		i.Annotations.Exemption = Exemption{}
	}
	if !i.Payment.Paid {
		i.Payment.PaidDate = ""
	}
	if i.Currency == "PLN" {
		i.ExchangeRate, i.ShowPlnConversion, i.PlnConversion = ExchangeRate{Mode: RateNBP}, false, PlnChoice{}
	} else if i.ExchangeRate.Mode != RateManual {
		i.ExchangeRate.Rate = ""
	}
}

// Validate sprawdza całą fakturę (po Normalize). Zwraca błędy pól oraz
// ostrzeżenia, które nie blokują wystawienia. today: RRRR-MM-DD.
func (i Invoice) Validate(seller Seller, today string) (msg.Fields, []msg.Text) {
	c := checker{msg.Fields{}}
	var warnings []msg.Text

	if !knownScenario(i.Scenario) {
		c.f.Add("scenario", badChoice)
	}
	if !optionEnabled(InvoiceTypes, i.InvoiceType) {
		c.f.Add("invoiceType", msg.T("Ta wersja obsługuje tylko fakturę podstawową (VAT).", "This version supports standard (VAT) invoices only."))
	}
	c.text("number", i.Number, 256, true)
	c.text("issuePlace", i.IssuePlace, 256, false)
	c.choice("currency", i.Currency, Currencies)
	warnings = append(warnings, i.checkDates(c, today)...)
	for field, text := range i.Buyer.Validate("buyer.") {
		c.f.Add(field, text)
	}
	i.checkItems(c, seller)
	i.checkNotes(c)
	i.checkAnnotations(c)
	i.checkPayment(c)
	if i.Currency != "PLN" && !c.choice("exchangeRate.mode", i.ExchangeRate.Mode, []string{RateNBP, RateManual}) {
		return c.f, warnings
	}
	if i.ExchangeRate.Mode == RateManual {
		if _, ok := ParseRate(i.ExchangeRate.Rate); !ok {
			c.f.Add("exchangeRate.rate", msg.T("Podaj kurs, np. 4.2815 (do 6 miejsc po kropce).", "Enter a rate, e.g. 4.2815 (up to 6 decimal places)."))
		}
	}
	return c.f, append(warnings, i.softWarnings()...)
}

func (i Invoice) checkDates(c checker, today string) (warnings []msg.Text) {
	issued := c.date("issueDate", i.IssueDate, minDate, true)
	if issued && !i.OutsideKsef {
		switch {
		case i.IssueDate > today:
			warnings = append(warnings, msg.Tf(
				"Data wystawienia jest w przyszłości: KSeF przyjmie ten plik najwcześniej %s.",
				"The issue date is in the future: KSeF will accept this file on %s at the earliest.", i.IssueDate))
		case i.IssueDate < today:
			warnings = append(warnings, msg.T(
				"Data wystawienia już minęła. KSeF potraktuje fakturę jako wystawioną w trybie offline24: trzeba ją wysłać najpóźniej następnego dnia roboczego po dacie wystawienia.",
				"The issue date has passed. KSeF will treat the invoice as issued in offline24 mode: it must be sent no later than the next business day after the issue date."))
		}
	}
	switch i.SaleDateMode {
	case SingleDate:
		c.date("saleDate", i.SaleDate, minDate, false)
	case Period:
		from := c.date("periodFrom", i.PeriodFrom, minDate, true)
		to := c.date("periodTo", i.PeriodTo, minDate, true)
		if from && to && i.PeriodFrom > i.PeriodTo {
			c.f.Add("periodTo", msg.T("Koniec okresu nie może być przed początkiem.", "The period cannot end before it starts."))
		}
	default:
		c.f.Add("saleDateMode", badChoice)
	}
	return warnings
}

func (i Invoice) checkItems(c checker, seller Seller) {
	if len(i.Items) == 0 {
		c.f.Add("items", msg.T("Dodaj co najmniej jedną pozycję.", "Add at least one item."))
	}
	if len(i.Items) > maxItems {
		c.f.Add("items", msg.Tf("Najwyżej %d pozycji.", "At most %d items.", maxItems))
		return
	}
	for n, it := range i.Items {
		p := fmt.Sprintf("items.%d.", n)
		c.text(p+"name", it.Name, 512, true)
		c.text(p+"unit", it.Unit, 256, true)
		if _, ok := ParseQuantity(it.Quantity); !ok {
			c.f.Add(p+"quantity", msg.T("Podaj ilość większą od zera (do 6 miejsc po kropce).", "Enter a quantity above zero (up to 6 decimal places)."))
		}
		if _, ok := ParseUnitPrice(it.UnitPrice); !ok {
			c.f.Add(p+"unitPrice", msg.T("Podaj cenę netto (do 8 miejsc po kropce).", "Enter a net price (up to 8 decimal places)."))
		}
		if it.GTU != "" {
			c.choice(p+"gtu", it.GTU, GTUCodes)
		}
		c.text(p+"pkwiu", it.PKWiU, 50, false)
		c.text(p+"cn", it.CN, 50, false)
		i.checkVatRate(c, p+"vatRate", it.VatRate, seller)
	}
}

// checkVatRate pilnuje zgodności stawki ze sprzedawcą i nabywcą.
func (i Invoice) checkVatRate(c checker, field, rate string, seller Seller) {
	if _, ok := RateByCode(rate); !ok {
		c.f.Add(field, badChoice)
		return
	}
	if seller.VatStatus == ExemptVAT && !slices.Contains(exemptSellerRates, rate) {
		c.f.Add(field, msg.T("Sprzedawca zwolniony z VAT może użyć tylko stawek: zw, np I, np II.",
			"A VAT-exempt seller can only use the rates: zw, np I, np II."))
		return
	}
	b := i.Buyer
	switch rate {
	case RateNpII:
		if b.IDType != BuyerEUVAT || b.KodUE == "PL" || b.KodUE == "XI" {
			c.f.Add(field, msg.T("Stawka „np II” wymaga nabywcy z numerem VAT UE z innego kraju Unii (Irlandia Północna to dla usług kraj spoza UE).",
				"The “np II” rate requires a buyer with an EU VAT number from another EU country (for services Northern Ireland is outside the EU)."))
		}
	case RateNpI:
		if b.IDType == BuyerPLNIP || b.IDType == BuyerEUVAT || InEU(b.CountryCode) || InEU(b.IDCountry) {
			c.f.Add(field, msg.T("Stawka „np I” wymaga nabywcy spoza UE.", "The “np I” rate requires a buyer from outside the EU."))
		}
	case RateWDT:
		if b.IDType != BuyerEUVAT || b.KodUE == "PL" {
			c.f.Add(field, msg.T("WDT wymaga nabywcy z numerem VAT UE z innego kraju Unii.",
				"An intra-Community supply requires a buyer with an EU VAT number from another EU country."))
		}
	case RateOO:
		if b.IDType != BuyerPLNIP {
			c.f.Add(field, msg.T("Krajowe odwrotne obciążenie wymaga nabywcy z polskim NIP-em.",
				"Domestic reverse charge requires a buyer with a Polish NIP."))
		}
	}
}

func (i Invoice) checkNotes(c checker) {
	if len(i.Notes) > maxNotes {
		c.f.Add("notes", msg.Tf("Najwyżej %d opisów.", "At most %d notes.", maxNotes))
		return
	}
	for n, note := range i.Notes {
		c.text(fmt.Sprintf("notes.%d.key", n), note.Key, 256, true)
		c.text(fmt.Sprintf("notes.%d.value", n), note.Value, 256, true)
	}
}

func (i Invoice) checkAnnotations(c checker) {
	a := i.Annotations
	if i.HasRate(RateZW) {
		c.choice("annotations.exemption.kind", a.Exemption.Kind, []string{ExemptionLaw, ExemptionDirective, ExemptionOther})
		c.text("annotations.exemption.text", a.Exemption.Text, 256, true)
		if strings.Contains(a.Exemption.Text, "…") {
			c.f.Add("annotations.exemption.text", msg.T("Uzupełnij numer punktu w przepisie.", "Fill in the point number of the provision."))
		}
	}
	if a.ReverseCharge && !a.Triangular && !i.HasRate(RateNpI, RateNpII, RateOO) {
		c.f.Add("annotations.reverseCharge", msg.T("Odwrotne obciążenie nie pasuje do żadnej stawki na fakturze.",
			"Reverse charge does not match any VAT rate on the invoice."))
	}
	if a.Triangular && i.Buyer.IDType != BuyerEUVAT {
		c.f.Add("annotations.triangular", msg.T("Procedura trójstronna wymaga nabywcy z numerem VAT UE.",
			"The triangular procedure requires a buyer with an EU VAT number."))
	}
}

func (i Invoice) checkPayment(c checker) {
	p := i.Payment
	c.date("payment.dueDate", p.DueDate, minPay, false)
	if p.Method != "" && !optionEnabled(PaymentMethods, p.Method) {
		c.f.Add("payment.method", badChoice)
	}
	c.bank("payment.", p.IBAN, p.SWIFT, p.BankName)
	if p.IBAN == "" && (p.SWIFT != "" || p.BankName != "") {
		c.f.Add("payment.iban", msg.T("Podaj numer rachunku.", "Enter the account number."))
	}
	if p.Paid {
		c.date("payment.paidDate", p.PaidDate, minPay, true)
	}
}

func (i Invoice) softWarnings() (out []msg.Text) {
	if i.Payment.Method == "6" && i.Payment.IBAN == "" && !i.Payment.Paid {
		out = append(out, msg.T("Płatność przelewem, ale brakuje numeru rachunku.", "Payment by bank transfer, but the account number is missing."))
	}
	if !i.Payment.Paid && i.Payment.DueDate == "" {
		out = append(out, msg.T("Faktura nie ma terminu płatności.", "The invoice has no due date."))
	}
	if i.Payment.DueDate != "" && i.Payment.DueDate < i.IssueDate {
		out = append(out, msg.T("Termin płatności jest przed datą wystawienia.", "The due date is before the issue date."))
	}
	if i.Buyer.JST || i.Buyer.GV {
		out = append(out, msg.T("Dla jednostki JST lub członka grupy VAT KSeF wymaga dodatkowo danych Podmiot3, których ta wersja nie obsługuje.",
			"For a local government unit or a VAT group member KSeF also requires Podmiot3 data, which this version does not support."))
	}
	if i.Currency != "PLN" && i.HasRate(RateWDT) && !i.onlyWDT() {
		out = append(out, msg.T("Faktura łączy WDT z inną sprzedażą, a dla WDT kurs liczy się od innej daty. Wystaw dwie osobne faktury.",
			"The invoice mixes an intra-Community supply of goods with other sales, and the supply uses a rate from a different date. Issue two separate invoices."))
	}
	if i.HasRate(RateNpI) && !i.Annotations.ReverseCharge {
		out = append(out, msg.T("Jeśli podatek rozlicza nabywca w swoim kraju, zaznacz adnotację „odwrotne obciążenie”.",
			"If the buyer accounts for the tax in their country, tick the “reverse charge” annotation."))
	}
	return out
}

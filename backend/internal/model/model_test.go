package model

import (
	"strings"
	"testing"
	"time"
)

const today = "2026-12-29"

func testSeller(status string) Seller {
	return Seller{NIP: "5265877635", Name: "Testowa Firma", CountryCode: "PL", AddressL1: "ul. Prosta 1", VatStatus: status}
}

// validInvoice zwraca poprawną fakturę dla scenariusza.
func validInvoice(rate string) Invoice {
	inv := Invoice{
		Scenario: "EU_SERVICES_REVERSE_CHARGE", InvoiceType: "VAT", Number: "1/12/2026", IssueDate: today,
		SaleDateMode: SingleDate, SaleDate: today, Currency: "EUR", ExchangeRate: ExchangeRate{Mode: RateNBP},
		Buyer:   Buyer{IDType: BuyerEUVAT, KodUE: "CZ", NrVatUE: "12345678", Name: "Example s.r.o.", CountryCode: "CZ", AddressL1: "Dlouhá 1"},
		Items:   []Item{{Name: "Usługa", Unit: "dzień", Quantity: "24", UnitPrice: "80.00", VatRate: rate}},
		Payment: Payment{DueDate: "2027-01-12", Method: "6", IBAN: "PL61109010140000071219812874"},
	}
	switch rate {
	case RateNpII, RateWDT:
	case RateNpI, "0 EX":
		inv.Buyer = Buyer{IDType: BuyerOtherID, IDCountry: "CH", NrID: "CHE123", Name: "Example AG", CountryCode: "CH", AddressL1: "Weg 1"}
	default:
		inv.Buyer = Buyer{IDType: BuyerPLNIP, NIP: "1111111111", Name: "Klient", CountryCode: "PL", AddressL1: "ul. Inna 2"}
	}
	if rate == RateZW {
		inv.Annotations.Exemption = Exemption{Kind: ExemptionLaw, Text: "art. 113 ust. 1 ustawy o VAT"}
	}
	return inv
}

func TestEveryRateHasValidInvoice(t *testing.T) {
	for _, r := range VatRates {
		inv := validInvoice(r.Code)
		inv.Normalize()
		if f, _ := inv.Validate(testSeller(ActiveVAT), today); len(f) != 0 {
			t.Errorf("%s: %v", r.Code, f)
		}
	}
}

func TestInvoiceRules(t *testing.T) {
	for _, tc := range []struct {
		name, rate, field string
		change            func(*Invoice)
	}{
		{"np II bez VAT UE", RateNpII, "items.0.vatRate", func(i *Invoice) { i.Buyer = validInvoice("23").Buyer }},
		{"np II dla Irlandii Płn.", RateNpII, "items.0.vatRate", func(i *Invoice) { i.Buyer.KodUE, i.Buyer.NrVatUE = "XI", "123456789" }},
		{"polski nabywca jako VAT UE", RateNpII, "buyer.kodUE", func(i *Invoice) { i.Buyer.KodUE, i.Buyer.NrVatUE = "PL", "1111111111" }},
		{"np I dla nabywcy z UE", RateNpI, "items.0.vatRate", func(i *Invoice) { i.Buyer.CountryCode = "DE" }},
		{"WDT dla polskiego NIP", RateWDT, "items.0.vatRate", func(i *Invoice) { i.Buyer = validInvoice("23").Buyer }},
		{"oo dla nabywcy z UE", RateOO, "items.0.vatRate", func(i *Invoice) { i.Buyer = validInvoice(RateNpII).Buyer }},
		{"zw bez podstawy", RateZW, "annotations.exemption.text", func(i *Invoice) { i.Annotations.Exemption.Text = "" }},
		{"zw z nieuzupełnionym punktem", RateZW, "annotations.exemption.text", func(i *Invoice) { i.Annotations.Exemption.Text = ExemptionBases[2] }},
		{"zły NIP nabywcy", "23", "buyer.nip", func(i *Invoice) { i.Buyer.NIP = "1111111112" }},
		{"zły numer VAT UE", RateNpII, "buyer.nrVatUE", func(i *Invoice) { i.Buyer.NrVatUE = "1234567" }},
		{"brak pozycji", "23", "items", func(i *Invoice) { i.Items = nil }},
		{"brak numeru", "23", "number", func(i *Invoice) { i.Number = "  " }},
		{"zła data", "23", "issueDate", func(i *Invoice) { i.IssueDate = "2026-02-30" }},
		{"okres wstecz", "23", "periodTo", func(i *Invoice) { i.SaleDateMode, i.PeriodFrom, i.PeriodTo = Period, "2026-12-31", "2026-12-01" }},
		{"zły IBAN", "23", "payment.iban", func(i *Invoice) { i.Payment.IBAN = "PL61109010140000071219812875" }},
		{"zły SWIFT", "23", "payment.swift", func(i *Invoice) { i.Payment.SWIFT = "ABC" }},
		{"zapłacono bez daty", "23", "payment.paidDate", func(i *Invoice) { i.Payment.Paid = true }},
		{"faktura korygująca", "23", "invoiceType", func(i *Invoice) { i.InvoiceType = "KOR" }},
		{"kurs ręczny bez wartości", "23", "exchangeRate.rate", func(i *Invoice) { i.ExchangeRate.Mode = RateManual }},
		{"P_18 przy 23%", "23", "annotations.reverseCharge", func(i *Invoice) { i.Annotations.ReverseCharge = true }},
		{"znak sterujący", "23", "items.0.name", func(i *Invoice) { i.Items[0].Name = "a\x07b" }},
		{"za długa nazwa", "23", "items.0.name", func(i *Invoice) { i.Items[0].Name = strings.Repeat("ż", 513) }},
		{"liczba wykładnicza", "23", "items.0.quantity", func(i *Invoice) { i.Items[0].Quantity = "1e999999999" }},
		{"ujemna cena", "23", "items.0.unitPrice", func(i *Invoice) { i.Items[0].UnitPrice = "-1" }},
		{"za dużo miejsc ilości", "23", "items.0.quantity", func(i *Invoice) { i.Items[0].Quantity = "1.1234567" }},
	} {
		inv := validInvoice(tc.rate)
		tc.change(&inv)
		inv.Normalize()
		f, _ := inv.Validate(testSeller(ActiveVAT), today)
		if _, ok := f[tc.field]; !ok {
			t.Errorf("%s: brak błędu pola %s, są: %v", tc.name, tc.field, f)
		}
	}
}

func TestExemptSellerRates(t *testing.T) {
	for _, r := range VatRates {
		inv := validInvoice(r.Code)
		inv.Normalize()
		_, rejected := func() (string, bool) {
			f, _ := inv.Validate(testSeller(ExemptVAT), today)
			e, ok := f["items.0.vatRate"]
			return e.PL, ok
		}()
		allowed := r.Code == RateZW || r.Code == RateNpI || r.Code == RateNpII
		if rejected == allowed {
			t.Errorf("sprzedawca zwolniony, stawka %q: dozwolona=%v, odrzucona=%v", r.Code, allowed, rejected)
		}
	}
}

func TestReverseChargeIsForced(t *testing.T) {
	for code, want := range map[string]bool{RateNpII: true, RateOO: true, RateNpI: false, "23": false, RateWDT: false} {
		if got := validInvoice(code).ReverseCharge(); got != want {
			t.Errorf("%s: P_18=%v, oczekiwano %v", code, got, want)
		}
	}
}

func TestRateReferenceDate(t *testing.T) {
	inv := Invoice{IssueDate: "2026-12-31", SaleDateMode: Period, PeriodFrom: "2026-11-23", PeriodTo: "2026-12-28"}
	if got := inv.RateReference(); got != (RateReference{"2026-12-28", ReferenceSale}) {
		t.Errorf("okres zakończony przed wystawieniem: %v", got)
	}
	// zmiana samej daty wystawienia nie zmienia dnia odniesienia, dopóki faktura jest po usłudze
	for _, issued := range []string{"2026-12-28", "2027-01-05", "2027-02-20"} {
		inv.IssueDate = issued
		if got := inv.RateReference().Date; got != "2026-12-28" {
			t.Errorf("wystawiona %s: %s", issued, got)
		}
	}
	inv.IssueDate, inv.PeriodTo = "2026-12-31", "2027-01-15"
	if got := inv.RateReference(); got != (RateReference{"2026-12-31", ReferenceIssue}) {
		t.Errorf("faktura przed wykonaniem usługi: %v", got)
	}
	if got := (Invoice{IssueDate: "2026-12-31", SaleDateMode: SingleDate}).RateReference(); got != (RateReference{"2026-12-31", ReferenceSale}) {
		t.Errorf("bez daty sprzedaży: %v", got)
	}
}

func TestRateReferenceForWDT(t *testing.T) {
	inv := Invoice{SaleDateMode: SingleDate, SaleDate: "2026-12-10", Items: []Item{{VatRate: RateWDT}}}
	for issued, want := range map[string]RateReference{
		"2026-12-10": {"2026-12-10", ReferenceWDT},
		"2027-01-05": {"2027-01-05", ReferenceWDT}, // dostawa w grudniu, obowiązek w styczniu
		"2027-01-15": {"2027-01-15", ReferenceWDT},
		"2027-01-20": {"2027-01-15", ReferenceWDTLimit},
		"2026-12-08": {"2026-12-08", ReferenceWDT},
	} {
		inv.IssueDate = issued
		if got := inv.RateReference(); got != want {
			t.Errorf("wystawiona %s: %v, oczekiwano %v", issued, got, want)
		}
	}
	inv.IssueDate = "2027-01-05"
	inv.Items = append(inv.Items, Item{VatRate: RateNpII})
	if got := inv.RateReference(); got != (RateReference{"2026-12-10", ReferenceSale}) {
		t.Errorf("WDT razem z usługą: %v", got)
	}
}

func TestDateWarnings(t *testing.T) {
	for date, want := range map[string]string{"2026-12-31": "w przyszłości", "2026-12-28": "offline24", today: ""} {
		inv := validInvoice("23")
		inv.IssueDate, inv.Payment.DueDate = date, "2027-02-01"
		_, w := inv.Validate(testSeller(ActiveVAT), today)
		if want == "" && len(w) != 0 || want != "" && (len(w) != 1 || !strings.Contains(w[0].PL, want)) {
			t.Errorf("%s: %v", date, w)
		}
		inv.OutsideKsef = true
		if _, w := inv.Validate(testSeller(ActiveVAT), today); len(w) != 0 {
			t.Errorf("poza KSeF %s: %v", date, w)
		}
	}
}

func TestNeedsKsef(t *testing.T) {
	for _, tt := range []struct {
		date    string
		outside bool
		want    bool
	}{
		{"2026-12-31", true, false},
		{"2027-01-01", true, true},
		{"2027-01-01", false, false},
		{"", true, false}, // wersja robocza bez daty
	} {
		if got := (Invoice{IssueDate: tt.date, OutsideKsef: tt.outside}).NeedsKsef(); got != tt.want {
			t.Errorf("%+v: %v", tt, got)
		}
	}
}

func TestNormalize(t *testing.T) {
	inv := validInvoice(RateNpII)
	inv.Buyer.NrVatUE, inv.Buyer.NIP = "cz 1234 5678", "111"
	inv.Payment.IBAN = "61 1090 1014 0000 0712 1981 2874"
	inv.Items[0].Name = "  Usługa \n programistyczna "
	inv.Annotations.Exemption = Exemption{Kind: ExemptionLaw, Text: "zbędne"}
	inv.Normalize()
	if inv.Buyer.NrVatUE != "12345678" || inv.Buyer.NIP != "" {
		t.Errorf("nabywca: %+v", inv.Buyer)
	}
	if inv.Payment.IBAN != "PL61109010140000071219812874" || inv.Items[0].Name != "Usługa programistyczna" {
		t.Errorf("IBAN %q, nazwa %q", inv.Payment.IBAN, inv.Items[0].Name)
	}
	if inv.Annotations.Exemption.Text != "" {
		t.Error("podstawa zwolnienia bez stawki zw powinna zniknąć")
	}
	// francuski klucz może wyglądać jak prefiks kraju: poprawnego numeru nie skracamy
	b := Buyer{IDType: BuyerEUVAT, KodUE: "FR", NrVatUE: "FR123456789"}
	b.Normalize()
	if b.NrVatUE != "FR123456789" {
		t.Errorf("numer francuski został skrócony: %s", b.NrVatUE)
	}
}

func TestNIP(t *testing.T) {
	for nip, want := range map[string]bool{
		"5265877635": true, "1111111111": true, "5265877636": false, "526587763": false, "0265877635": false,
		"52658776355": false, "526587763a": false, "": false, "1234567890": false,
	} {
		if got := ValidNIP(nip); got != want {
			t.Errorf("NIP %q: %v, oczekiwano %v", nip, got, want)
		}
	}
}

func TestIBAN(t *testing.T) {
	for iban, want := range map[string]bool{
		"PL61109010140000071219812874": true, "CZ6508000000192000145399": true, "GB82WEST12345698765432": true,
		"PL61109010140000071219812875": false, "PL6110901014000007121981287": false, "pl61109010140000071219812874": false,
		"": false, "PL": false, "GB82WEST1234569876543!": false,
	} {
		if got := ValidIBAN(iban); got != want {
			t.Errorf("IBAN %q: %v, oczekiwano %v", iban, got, want)
		}
	}
}

func TestForbiddenCharacters(t *testing.T) {
	for _, r := range []rune{0x00, 0x1F, 0x7F, 0x84, 0x86, 0x9F, 0xFDD0, 0xFFFE, 0xFFFF, 0x1FFFE, 0x10FFFF} {
		if ValidText("a" + string(r)) {
			t.Errorf("U+%04X powinno być odrzucone", r)
		}
	}
	for _, s := range []string{"Zażółć gęślą jaźń", "Příliš žluťoučký", "\u0085", "日本 €", "emoji 😀"} {
		if !ValidText(s) {
			t.Errorf("%q powinno przejść", s)
		}
	}
	if ValidText("\xff") {
		t.Error("niepoprawne UTF-8 powinno być odrzucone")
	}
}

// Liczby spoza zwykłego zapisu muszą odpadać natychmiast, bez alokowania pamięci.
func TestHostileNumbersAreRejectedFast(t *testing.T) {
	start := time.Now()
	for _, s := range []string{"1e999999999", "1E-999999999", "0x10", "NaN", "Inf", "+1", " 1", "1.", ".5", "1,5", strings.Repeat("9", 1<<20), "١"} {
		if _, ok := ParseQuantity(s); ok {
			t.Errorf("przyjęto %.20q", s)
		}
	}
	if d := time.Since(start); d > time.Second {
		t.Fatalf("odrzucanie trwało %v", d)
	}
}

func TestSellerValidation(t *testing.T) {
	s := testSeller(ExemptVAT)
	s.NIP = "PL 526-587-76-35"
	s.Normalize()
	if f := s.Validate(); len(f) != 0 {
		t.Fatalf("poprawny profil: %v", f)
	}
	f := Seller{NIP: "1", CountryCode: "??", VatStatus: "X", Email: "brak-malpy"}.Validate()
	for _, field := range []string{"nip", "name", "countryCode", "addressL1", "vatStatus", "email"} {
		if _, ok := f[field]; !ok {
			t.Errorf("brak błędu pola %s: %v", field, f)
		}
	}
}

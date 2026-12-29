package fa3

import (
	"bytes"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/k0wal45/fakturownik/internal/calc"
	"github.com/k0wal45/fakturownik/internal/model"
	"github.com/k0wal45/fakturownik/internal/validate"
)

// go test ./internal/fa3 -update zapisuje pliki wzorcowe w testdata.
var update = flag.Bool("update", false, "zapisz pliki wzorcowe")

const today = "2026-12-31"

func testSeller(status string) model.Seller {
	return model.Seller{
		NIP: "5265877635", Name: "Testowa Firma Jan Nowak", CountryCode: "PL", AddressL1: "ul. Prosta 1/2", AddressL2: "00-001 Warszawa",
		Email: "biuro@example.com", VatStatus: status,
	}
}

// testInvoice buduje fakturę z presetu scenariusza, tak jak robi to formularz.
func testInvoice(s model.Scenario) model.Invoice {
	inv := model.Invoice{
		Scenario: s.Code, InvoiceType: "VAT", Number: "1/12/2026", IssueDate: today, IssuePlace: "Warszawa",
		SaleDateMode: s.SaleDateMode, Currency: s.Currency, ExchangeRate: model.ExchangeRate{Mode: model.RateNBP},
		Annotations: model.Annotations{ReverseCharge: s.ReverseCharge},
		Payment:     model.Payment{DueDate: "2027-01-14", Method: "6", IBAN: "PL61109010140000071219812874", SWIFT: "WBKPPLPP", BankName: "Bank Testowy"},
	}
	if s.SaleDateMode == model.Period {
		inv.PeriodFrom, inv.PeriodTo = "2026-11-23", today
	} else {
		inv.SaleDate = "2026-12-30"
	}
	for i, r := range s.VatRates {
		inv.Items = append(inv.Items, model.Item{Name: "Pozycja <" + r + "> & „test”", Unit: s.Unit, Quantity: []string{"24", "5.5", "1", "3", "0.333333"}[i%5], UnitPrice: []string{"80.00", "10.01", "99.99999999"}[i%3], VatRate: r})
	}
	switch s.BuyerIDType {
	case model.BuyerEUVAT:
		inv.Buyer = model.Buyer{IDType: model.BuyerEUVAT, KodUE: "CZ", NrVatUE: "12345678", Name: "Příklad s.r.o.", CountryCode: "CZ", AddressL1: "Dlouhá 1", AddressL2: "110 00 Praha"}
	case model.BuyerOtherID:
		inv.Buyer = model.Buyer{IDType: model.BuyerOtherID, IDCountry: "US", NrID: "12-3456789", Name: "Example Inc.", CountryCode: "US", AddressL1: "1 Main St", AddressL2: "Springfield"}
	default:
		inv.Buyer = model.Buyer{IDType: model.BuyerPLNIP, NIP: "1111111111", Name: "Klient sp. z o.o.", CountryCode: "PL", AddressL1: "ul. Inna 2", AddressL2: "00-002 Kraków"}
	}
	if slices.Contains(s.VatRates, model.RateZW) {
		inv.Annotations.Exemption = model.Exemption{Kind: model.ExemptionLaw, Text: "art. 113 ust. 1 ustawy o VAT"}
	}
	return inv
}

func scenario(t *testing.T, code string) model.Scenario {
	t.Helper()
	i := slices.IndexFunc(model.Scenarios, func(s model.Scenario) bool { return s.Code == code })
	if i < 0 {
		t.Fatalf("brak scenariusza %s", code)
	}
	return model.Scenarios[i]
}

// build przechodzi całą drogę: normalizacja, walidacja, obliczenia, XML, XSD.
func build(t *testing.T, inv model.Invoice, seller model.Seller, rate string) (Faktura, []byte) {
	t.Helper()
	inv.Normalize()
	if f, _ := inv.Validate(seller, today); len(f) != 0 {
		t.Fatalf("walidacja danych: %v", f)
	}
	var r *decimal.Decimal
	if rate != "" {
		d := decimal.RequireFromString(rate)
		r = &d
	}
	totals, err := calc.Compute(inv.Items, r)
	if err != nil {
		t.Fatal(err)
	}
	f, err := Build(Input{Invoice: inv, Seller: seller, Totals: totals, Rate: r, Created: time.Date(2026, 12, 31, 10, 15, 0, 0, time.UTC), Version: "test"})
	if err != nil {
		t.Fatal(err)
	}
	data, err := Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	if err := validate.Invoice(t.Context(), data); err != nil {
		t.Fatalf("%v\n%s", err, data)
	}
	return f, data
}

// Każdy scenariusz z formularza daje XML zgodny z XSD i z plikiem wzorcowym.
func TestScenariosGolden(t *testing.T) {
	for _, s := range model.Scenarios {
		t.Run(s.Code, func(t *testing.T) {
			seller, rate := testSeller(model.ActiveVAT), ""
			if s.Code == "DOMESTIC_EXEMPT" || s.Code == "EU_SERVICES_REVERSE_CHARGE" {
				seller = testSeller(model.ExemptVAT)
			}
			if s.Currency != "PLN" {
				rate = "4.2815"
			}
			_, data := build(t, testInvoice(s), seller, rate)
			golden := filepath.Join("testdata", s.Code+".xml")
			if *update {
				if err := os.WriteFile(golden, data, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(data, want) {
				t.Errorf("XML różni się od %s:\n%s", golden, data)
			}
			if _, err := Parse(data); err != nil {
				t.Errorf("odczyt własnego XML: %v", err)
			}
		})
	}
}

func TestEUServicesPreset(t *testing.T) {
	f, data := build(t, testInvoice(scenario(t, "EU_SERVICES_REVERSE_CHARGE")), testSeller(model.ExemptVAT), "4.2815")
	a := f.Fa.Adnotacje
	if a.P16 != No || a.P17 != No || a.P18 != Yes || a.P18A != No || a.Zwolnienie != (Zwolnienie{P19N: Yes}) ||
		a.NoweSrodkiTransportu.P22N != Yes || a.P23 != No || a.PMarzy.PMarzyN != Yes {
		t.Errorf("adnotacje: %+v", a)
	}
	if f.Podmiot1.PrefiksPodatnika != "PL" || f.Podmiot2.DaneIdentyfikacyjne.KodUE != "CZ" || f.Podmiot2.DaneIdentyfikacyjne.NrVatUE != "12345678" {
		t.Errorf("strony: %+v %+v", f.Podmiot1, f.Podmiot2)
	}
	if f.Fa.P13_9 != "1920.00" || f.Fa.P15 != "1920.00" || f.Fa.OkresFa == nil || f.Fa.P6 != "" {
		t.Errorf("Fa: %+v", f.Fa)
	}
	if f.Fa.FaWiersz[0].KursWaluty != "4.2815" || bytes.Contains(data, []byte("P_14_")) {
		t.Errorf("np II w euro ma kurs, ale nie ma kwoty VAT:\n%s", data)
	}
}

// wersja-robocza.xml to plik pobrany z Aplikacji Podatnika (dane podmienione na fikcyjne).
// Ta sama faktura wystawiona u nas ma mieć te same elementy i wartości.
func TestSameAsKsefDraft(t *testing.T) {
	draft, err := os.ReadFile(filepath.Join("testdata", "aplikacja-podatnika", "wersja-robocza.xml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := validate.Invoice(t.Context(), draft); err != nil {
		t.Fatal(err)
	}
	seller := testSeller(model.ExemptVAT)
	seller.AddressL1, seller.AddressL2, seller.Email = "ul. Prosta 1/2, 00-001 Warszawa", "", ""
	inv := testInvoice(scenario(t, "EU_SERVICES_REVERSE_CHARGE"))
	inv.IssueDate, inv.SaleDate, inv.IssuePlace, inv.Payment = "2026-12-29", "2026-12-29", "", model.Payment{}
	inv.SaleDateMode = model.SingleDate
	inv.Buyer = model.Buyer{IDType: model.BuyerEUVAT, KodUE: "CZ", NrVatUE: "12345678", Name: "Příklad s.r.o.", CountryCode: "PL", AddressL1: "Dlouhá 1, 110 00 Praha"}
	inv.Items = []model.Item{{Name: "Software development services", Unit: "szt", Quantity: "1", UnitPrice: "2000", VatRate: model.RateNpII}}
	_, data := build(t, inv, seller, "4.4261")
	diff, err := Diff(draft, bytes.ReplaceAll(data, []byte(">2000.00<"), []byte(">2000<")))
	if err != nil {
		t.Fatal(err)
	}
	// w pliku wybrano „np I”, ale usługa dla firmy z UE to według broszury MF „np II”
	if !slices.Equal(diff, []string{"Fa/P_13_8", "Fa/FaWiersz/P_12", "Fa/P_13_9"}) {
		t.Errorf("różnice względem pliku z KSeF: %q\n%s", diff, data)
	}
}

// Formularz KSeF wymaga kursu przy każdej pozycji faktury w obcej walucie, także bez VAT.
// Faktura poza KSeF tam nie trafia, więc kurs jest potrzebny tylko do przeliczenia VAT.
func TestRateRequiredForForeignCurrency(t *testing.T) {
	for _, s := range model.Scenarios {
		for _, outside := range []bool{false, true} {
			inv := testInvoice(s)
			inv.Currency, inv.OutsideKsef = "EUR", outside
			required := !outside || inv.HasTaxedItems()
			f, data := build(t, inv, testSeller(model.ActiveVAT), "4.2815")
			for _, l := range f.Fa.FaWiersz {
				if (l.KursWaluty == "4.2815") != required {
					t.Errorf("%s, poza KSeF %v: KursWaluty %q\n%s", s.Code, outside, l.KursWaluty, data)
				}
			}
			inv.Normalize()
			totals, err := calc.Compute(inv.Items, nil)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := Build(Input{Invoice: inv, Seller: testSeller(model.ActiveVAT), Totals: totals}); errors.Is(err, ErrMissingRate) != required {
				t.Errorf("%s, poza KSeF %v, bez kursu: %v", s.Code, outside, err)
			}
		}
	}
}

// Faktura krajowa w EUR musi mieć VAT w złotych i kurs we wszystkich pozycjach.
func TestForeignCurrencyWithVat(t *testing.T) {
	inv := testInvoice(scenario(t, "DOMESTIC_VAT"))
	inv.Currency = "EUR"
	inv.Items = []model.Item{
		{Name: "a", Unit: "szt.", Quantity: "10", UnitPrice: "406", VatRate: "23"}, {Name: "b", Unit: "szt.", Quantity: "20", UnitPrice: "250", VatRate: "23"},
		{Name: "c", Unit: "szt.", Quantity: "15", UnitPrice: "300", VatRate: "23"}, {Name: "d", Unit: "szt.", Quantity: "1", UnitPrice: "5", VatRate: "zw"},
	}
	f, _ := build(t, inv, testSeller(model.ActiveVAT), "4.5005")
	if f.Fa.P13_1 != "13560.00" || f.Fa.P14_1 != "3118.80" || f.Fa.P14_1W != "14036.16" {
		t.Errorf("kwoty inne niż w przykładzie 20 MF: %+v", f.Fa)
	}
	if f.Fa.FaWiersz[0].KursWaluty != "4.5005" || f.Fa.FaWiersz[3].KursWaluty != "4.5005" {
		t.Errorf("KursWaluty: %+v", f.Fa.FaWiersz)
	}
	inv.Normalize()
	totals, err := calc.Compute(inv.Items, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Build(Input{Invoice: inv, Seller: testSeller(model.ActiveVAT), Totals: totals}); !errors.Is(err, ErrMissingRate) {
		t.Errorf("bez kursu oczekiwano ErrMissingRate, jest %v", err)
	}
}

// Wszystkie 14 stawek naraz nie da się wystawić, ale każda osobno musi trafić w swoje pole.
func TestEveryRateGoesToItsField(t *testing.T) {
	want := map[string]string{
		"23": "P_13_1", "22": "P_13_1", "8": "P_13_2", "7": "P_13_2", "5": "P_13_3", "4": "P_13_4", "3": "P_13_4", "0 KR": "P_13_6_1",
		"0 WDT": "P_13_6_2", "0 EX": "P_13_6_3", "zw": "P_13_7", "np I": "P_13_8", "np II": "P_13_9", "oo": "P_13_10",
	}
	codes := map[string]string{"0 WDT": "WDT", "0 EX": "EXPORT_GOODS", "np I": "NON_EU_SERVICES", "np II": "EU_SERVICES_REVERSE_CHARGE", "oo": "DOMESTIC_REVERSE_CHARGE"}
	field := regexp.MustCompile(`<(P_13_\w+)>100\.00<`)
	for _, r := range model.VatRates {
		code := codes[r.Code]
		if code == "" {
			code = "DOMESTIC_VAT"
		}
		inv := testInvoice(scenario(t, code))
		inv.Currency = "PLN"
		inv.Items = []model.Item{{Name: "x", Unit: "szt.", Quantity: "1", UnitPrice: "100", VatRate: r.Code}}
		_, data := build(t, inv, testSeller(model.ActiveVAT), "")
		m := field.FindAllSubmatch(data, -1)
		if len(m) != 1 || string(m[0][1]) != want[r.Code] {
			t.Errorf("%s: %q, oczekiwano %s", r.Code, m, want[r.Code])
		}
	}
}

// Stawki 23 i 22 dzielą jedno pole: kwoty się sumują.
func TestSharedFieldSums(t *testing.T) {
	inv := testInvoice(scenario(t, "DOMESTIC_VAT"))
	inv.Items = []model.Item{{Name: "a", Unit: "szt.", Quantity: "1", UnitPrice: "100", VatRate: "23"}, {Name: "b", Unit: "szt.", Quantity: "1", UnitPrice: "200", VatRate: "22"}}
	f, _ := build(t, inv, testSeller(model.ActiveVAT), "")
	if f.Fa.P13_1 != "300.00" || f.Fa.P14_1 != "67.00" || f.Fa.P15 != "367.00" {
		t.Errorf("%+v", f.Fa)
	}
}

func TestOptionalElements(t *testing.T) {
	inv := testInvoice(scenario(t, "DOMESTIC_VAT"))
	inv.SaleDate = inv.IssueDate
	inv.IssuePlace, inv.Payment = "", model.Payment{}
	inv.Buyer = model.Buyer{IDType: model.BuyerNone, Name: "Osoba prywatna", CountryCode: "PL", AddressL1: "ul. Inna 2", JST: true}
	inv.Notes = []model.Note{{Key: "Agreement", Value: "no. 1/2026"}}
	inv.Items = inv.Items[:1]
	inv.Items[0].GTU, inv.Items[0].PKWiU, inv.Items[0].CN = "GTU_12", "62.01.11.0", "8418 21 91"
	f, data := build(t, inv, testSeller(model.ActiveVAT), "")
	if f.Fa.P6 != inv.IssueDate || f.Fa.Platnosc != nil || f.Podmiot2.DaneIdentyfikacyjne.BrakID != Yes || f.Podmiot2.JST != Yes || f.Podmiot2.GV != No {
		t.Errorf("%s", data)
	}
	inv.Payment = model.Payment{Paid: true, PaidDate: today}
	inv.Annotations = model.Annotations{CashMethod: true, SelfBilling: true, SplitPayment: true}
	f, _ = build(t, inv, testSeller(model.ActiveVAT), "")
	if f.Fa.Platnosc.Zaplacono != Yes || f.Fa.Adnotacje.P16 != Yes || f.Fa.Adnotacje.P17 != Yes || f.Fa.Adnotacje.P18A != Yes {
		t.Errorf("%+v", f.Fa)
	}
	for kind, field := range map[string]string{model.ExemptionDirective: "P_19B", model.ExemptionOther: "P_19C"} {
		inv := testInvoice(scenario(t, "DOMESTIC_EXEMPT"))
		inv.Annotations.Exemption.Kind = kind
		if _, data := build(t, inv, testSeller(model.ExemptVAT), ""); !bytes.Contains(data, []byte("<"+field+">art. 113")) {
			t.Errorf("%s: brak %s", kind, field)
		}
	}
}

// Skrajne, ale dozwolone wartości nadal muszą dać plik zgodny z XSD.
func TestExtremeValuesStayValid(t *testing.T) {
	inv := testInvoice(scenario(t, "DOMESTIC_VAT"))
	long := strings.Repeat("ż", 512)
	inv.Number, inv.Buyer.Name, inv.Buyer.AddressL1 = strings.Repeat("ż", 256), long, long
	inv.Buyer.Phone, inv.Payment.BankName = strings.Repeat("1", 16), strings.Repeat("ż", 256)
	inv.Items = []model.Item{
		{Name: long, Unit: "szt.", Quantity: "999999999.999999", UnitPrice: "0.00000001", VatRate: "23", PKWiU: strings.Repeat("1", 50)},
		{Name: `"'<>&`, Unit: "szt.", Quantity: "000000001", UnitPrice: "0", VatRate: "23"},
		{Name: "x", Unit: "szt.", Quantity: "8000", UnitPrice: "999999999", VatRate: "23"},
	}
	build(t, inv, testSeller(model.ActiveVAT), "")
}

func TestParseRejectsUnsupportedElements(t *testing.T) {
	files, err := filepath.Glob("../../../docs/ksef/przyklady/*.xml")
	if err != nil || len(files) != 26 {
		t.Fatal(len(files), err)
	}
	unsupported := 0
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		_, err = Parse(data)
		var u *UnsupportedError
		if errors.As(err, &u) {
			unsupported++
		} else if err != nil {
			t.Errorf("%s: %v", file, err)
		}
	}
	if unsupported == 0 {
		t.Error("przykłady MF używają elementów spoza wersji 1, a żaden nie został zgłoszony")
	}
	_, data := build(t, testInvoice(scenario(t, "DOMESTIC_VAT")), testSeller(model.ActiveVAT), "")
	extra := bytes.Replace(data, []byte("<P_15>"), []byte("<WZ>WZ/1</WZ>\n<P_15>"), 1)
	_, err = Parse(extra)
	var u *UnsupportedError
	if !errors.As(err, &u) || !slices.Equal(u.Elements, []string{"Fa/WZ"}) {
		t.Errorf("oczekiwano zgłoszenia Fa/WZ, jest %v", err)
	}
}

func TestDiff(t *testing.T) {
	_, data := build(t, testInvoice(scenario(t, "DOMESTIC_VAT")), testSeller(model.ActiveVAT), "")
	// inne wcięcia, inny program i data wytworzenia: te same dane faktury
	same := regexp.MustCompile(`>\s+<`).ReplaceAll(data, []byte("><"))
	same = bytes.Replace(same, []byte("Fakturownik test"), []byte("Aplikacja Podatnika"), 1)
	if d, err := Diff(data, same); err != nil || len(d) != 0 {
		t.Errorf("różnice w tych samych danych: %v %v", d, err)
	}
	other := bytes.Replace(same, []byte("<P_8B>5.5<"), []byte("<P_8B>6.5<"), 1)
	if d, err := Diff(data, other); err != nil || !slices.Equal(d, []string{"Fa/FaWiersz[2]/P_8B"}) {
		t.Errorf("różnice: %v %v", d, err)
	}
}

func TestSafeName(t *testing.T) {
	for in, want := range map[string]string{
		"1/12/2026": "1-12-2026", `a"; filename="x.exe`: "a-filename-x.exe", "../../etc": "etc", "żółć": "faktura", "\r\nX: y": "X-y",
	} {
		if got := SafeName(in); got != want {
			t.Errorf("%q → %q, oczekiwano %q", in, got, want)
		}
	}
}

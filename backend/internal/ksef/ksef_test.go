package ksef

import (
	"os"
	"strings"
	"testing"
)

const example = "5265877635-20250826-0100001AF629-AF"

// Przykład z kody-qr.md: ten sam link musi powstać co do znaku.
func TestOfficialQRLink(t *testing.T) {
	env, err := NewEnv("test", "")
	if err != nil {
		t.Fatal(err)
	}
	got, err := env.InvoiceLink("1111111111", "2026-02-01", "UtQp9Gpc51y-u3xApZjIjgkpZ01js-J8KflSPW8WzIE")
	if err != nil {
		t.Fatal(err)
	}
	const want = "https://qr-test.ksef.mf.gov.pl/invoice/1111111111/01-02-2026/UtQp9Gpc51y-u3xApZjIjgkpZ01js-J8KflSPW8WzIE"
	if got != want {
		t.Errorf("\njest:       %s\noczekiwano: %s", got, want)
	}
}

func TestHash(t *testing.T) {
	// wektor testowy SHA-256 dla "abc" (FIPS 180-2) w Base64URL bez "="
	if got := Hash([]byte("abc")); got != "ungWv48Bz-pBQUDeXa4iI7ADYaOWF3qctBD_YfIAFa0" {
		t.Error(got)
	}
	if Hash([]byte("a\n")) == Hash([]byte("a\r\n")) {
		t.Error("skrót musi zależeć od każdego bajtu")
	}
}

func TestEnv(t *testing.T) {
	for name, want := range map[string]string{"": "https://qr.ksef.mf.gov.pl", "prod": "https://qr.ksef.mf.gov.pl", "demo": "https://qr-demo.ksef.mf.gov.pl"} {
		if e, err := NewEnv(name, ""); err != nil || e.QRBase != want {
			t.Errorf("%q: %+v %v", name, e, err)
		}
	}
	if e, err := NewEnv("test", "https://qr.example/"); err != nil || e.QRBase != "https://qr.example" {
		t.Errorf("własny adres: %+v %v", e, err)
	}
	for _, bad := range []string{"http://qr.example", "javascript:alert(1)", "qr.example", "https://u:p@qr.example", "https://qr.example?x=1", "https://"} {
		if _, err := NewEnv("prod", bad); err == nil {
			t.Errorf("adres %q powinien być odrzucony", bad)
		}
	}
	if _, err := NewEnv("produkcja", ""); err == nil {
		t.Error("nieznane środowisko powinno być odrzucone")
	}
}

func TestKsefNumber(t *testing.T) {
	// numery z dokumentacji MF i z promptu
	for _, s := range []string{example, "5265877635-20250709-0100E01D6840-3C", "5265877635-20250916-0200A0D6723E-C2"} {
		if _, err := ParseNumber(s); err != nil {
			t.Errorf("%s: %v", s, err)
		}
	}
	if n, _ := ParseNumber(example); n.NIP != "5265877635" || n.Date != "2025-08-26" {
		t.Errorf("%+v", n)
	}
	for name, s := range map[string]string{
		"zmieniona cyfra":        "5265877635-20250826-0100001AF628-AF",
		"przestawione cyfry NIP": "5265877653-20250826-0100001AF629-AF",
		"zła suma":               "5265877635-20250826-0100001AF629-AE",
		"nieistniejąca data":     "5265877635-20250231-0100001AF629-AF",
		"małe litery":            strings.ToLower(example),
		"za krótki":              example[:34],
		"dopisek":                example + "0",
		"nowa linia":             example + "\n",
		"pusty":                  "",
	} {
		if _, err := ParseNumber(s); err == nil {
			t.Errorf("%s: %q powinno być odrzucone", name, s)
		}
	}
	if got := CleanNumber(" 5265877635-20250826-0100001af629-af\n"); got != example {
		t.Errorf("CleanNumber: %q", got)
	}
}

// CRC-8 wykrywa każdą pojedynczą pomyłkę w numerze.
func TestEveryTypoIsDetected(t *testing.T) {
	for i := range example {
		for _, c := range "0123456789ABCDEF-" {
			if byte(c) == example[i] {
				continue
			}
			if typo := example[:i] + string(c) + example[i+1:]; accepted(typo) {
				t.Errorf("literówka przeszła: %s", typo)
			}
		}
	}
}

func accepted(s string) bool { _, err := ParseNumber(s); return err == nil }

func TestParseUPO(t *testing.T) {
	read := func(name string) []byte {
		t.Helper()
		b, err := os.ReadFile("../../../docs/ksef/upo/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	single, err := ParseUPO(read("upo-faktura-kontekst-id-nip.xml"))
	if err != nil || len(single) != 1 {
		t.Fatalf("%v %v", single, err)
	}
	r := single[0]
	if r.KsefNumber != "5265877635-20250916-0200A0D6723E-C2" || r.SellerNIP != "5265877635" || r.InvoiceNumber != "FA/XVQUD-9997622510/04/2027" ||
		r.Hash() != "GZMGNVzs3krF6URKgvaw77OOeG3nJ-WGziT5xguliQ8" {
		t.Errorf("%+v %s", r, r.Hash())
	}
	session, err := ParseUPO(read("upo-sesja-kontekst-id-nip.xml"))
	if err != nil || len(session) < 2 {
		t.Fatalf("UPO zbiorcze: %d %v", len(session), err)
	}
	for name, doc := range map[string]string{
		"pusty":        "",
		"inny XML":     "<a/>",
		"inna ns":      `<Potwierdzenie xmlns="http://example.com"><Dokument/></Potwierdzenie>`,
		"bez faktur":   `<Potwierdzenie xmlns="http://upo.schematy.mf.gov.pl/KSeF/v4-3"/>`,
		"DOCTYPE":      `<!DOCTYPE x [<!ENTITY a "b">]><Potwierdzenie xmlns="http://upo.schematy.mf.gov.pl/KSeF/v4-3"><Dokument/></Potwierdzenie>`,
		"urwany plik":  string(read("upo-faktura-kontekst-id-nip.xml")[:900]),
		"za duży plik": strings.Repeat(" ", MaxUPOSize+1),
	} {
		if _, err := ParseUPO([]byte(doc)); err == nil {
			t.Errorf("%s: oczekiwano błędu", name)
		}
	}
	if (Receipt{Digest: "!"}).Hash() != "" {
		t.Error("niepoprawny skrót")
	}
}

package ksef

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// Env to środowisko KSeF, do którego użytkownik wysyła faktury.
type Env struct {
	Name   string // test, demo, prod
	QRBase string // adres usługi weryfikacji, bez "/" na końcu
	AppURL string // Aplikacja Podatnika KSeF
}

// Adresy: ksef-docs, kody-qr.md i podręcznik Aplikacji Podatnika.
var envs = map[string]Env{
	"prod": {"prod", "https://qr.ksef.mf.gov.pl", "https://ap.ksef.mf.gov.pl"},
	"demo": {"demo", "https://qr-demo.ksef.mf.gov.pl", "https://ap-demo.ksef.mf.gov.pl"},
	"test": {"test", "https://qr-test.ksef.mf.gov.pl", "https://ap-test.ksef.mf.gov.pl"},
}

// NewEnv wybiera środowisko (puste = produkcyjne). qrBase, gdy niepuste,
// zastępuje adres usługi weryfikacji.
func NewEnv(name, qrBase string) (Env, error) {
	if name == "" {
		name = "prod"
	}
	env, ok := envs[name]
	if !ok {
		return Env{}, fmt.Errorf("nieprawidłowe KSEF_ENV: %q (użyj test, demo lub prod)", name)
	}
	if qrBase != "" {
		u, err := url.Parse(qrBase)
		if err != nil || u.Scheme != "https" || u.Host == "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
			return Env{}, fmt.Errorf("nieprawidłowe KSEF_QR_BASE_URL: %q (oczekiwano adresu https)", qrBase)
		}
		env.QRBase = strings.TrimRight(qrBase, "/")
	}
	return env, nil
}

// InvoiceLink buduje link z kodu QR (KOD I). issueDate to P_1 w formacie RRRR-MM-DD.
func (e Env) InvoiceLink(nip, issueDate, hash string) (string, error) {
	d, err := time.Parse(time.DateOnly, issueDate)
	if err != nil {
		return "", fmt.Errorf("data wystawienia: %w", err)
	}
	return fmt.Sprintf("%s/invoice/%s/%s/%s", e.QRBase, nip, d.Format("02-01-2006"), hash), nil
}

// ---------- numer KSeF ----------

// Number to rozłożony numer KSeF, np. 5265877635-20250826-0100001AF629-AF.
type Number struct {
	NIP  string
	Date string // dzień nadania numeru, RRRR-MM-DD
}

// ErrNumber: zły format, data albo suma kontrolna.
var ErrNumber = errors.New("nieprawidłowy numer KSeF")

// wzorzec TNumerKSeF z XSD, zawężony do numerów KSeF 2.0 (35 znaków, sprzedawca z NIP-em)
var numberPattern = regexp.MustCompile(`^([1-9]((\d[1-9])|([1-9]\d))\d{7})-(20[2-9]\d(?:0[1-9]|1[0-2])(?:0[1-9]|[12]\d|3[01]))-[0-9A-F]{12}-([0-9A-F]{2})$`)

// CleanNumber porządkuje numer wklejony przez użytkownika.
func CleanNumber(s string) string {
	return strings.ToUpper(strings.Join(strings.Fields(s), ""))
}

// ParseNumber sprawdza format, datę i sumę kontrolną CRC-8.
func ParseNumber(s string) (Number, error) {
	m := numberPattern.FindStringSubmatch(s)
	if m == nil {
		return Number{}, ErrNumber
	}
	d, err := time.Parse("20060102", m[5])
	if err != nil || fmt.Sprintf("%02X", crc8(s[:32])) != m[6] {
		return Number{}, ErrNumber
	}
	return Number{NIP: m[1], Date: d.Format(time.DateOnly)}, nil
}

// crc8: wielomian 0x07, wartość początkowa 0x00 (ksef-docs, numer-ksef.md).
func crc8(s string) byte {
	var crc byte
	for i := range len(s) {
		crc ^= s[i]
		for range 8 {
			if crc&0x80 != 0 {
				crc = crc<<1 ^ 0x07
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}

// ---------- etap 2 ----------

// Sender to miejsce na wysyłanie faktur przez API KSeF. Wersja 1 go nie używa:
// plik XML wysyła użytkownik w Aplikacji Podatnika.
type Sender interface {
	// Send wysyła dokładnie te bajty i zwraca numer KSeF oraz UPO.
	Send(ctx context.Context, xml []byte) (number string, upo []byte, err error)
}

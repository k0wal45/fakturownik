// Package fa3 odwzorowuje strukturę logiczną FA(3): buduje XML z danych
// formularza i czyta go z powrotem na potrzeby wizualizacji PDF.
//
// Kolejność pól w strukturach jest kolejnością elementów w XSD
// (docs/ksef/schemy/schemat.xsd) i nie wolno jej zmieniać. Zmapowane są tylko
// elementy obsługiwane w wersji 1.
package fa3

import (
	"bytes"
	"encoding/xml"
	"fmt"
)

// Wartości stałe z XSD.
const (
	etdNS = "http://crd.gov.pl/xml/schematy/dziedzinowe/mf/2022/01/05/eD/DefinicjeTypy/"
	xsiNS = "http://www.w3.org/2001/XMLSchema-instance"

	Yes = "1" // TWybor1, TWybor1_2: tak
	No  = "2" // TWybor1_2: nie
)

// Faktura to element główny.
type Faktura struct {
	XMLName  xml.Name `xml:"http://crd.gov.pl/wzor/2025/06/25/13775/ Faktura"`
	Etd      string   `xml:"xmlns:etd,attr,omitempty"`
	Xsi      string   `xml:"xmlns:xsi,attr,omitempty"`
	Naglowek Naglowek
	Podmiot1 Podmiot1
	Podmiot2 Podmiot2
	Fa       Fa
}

type Naglowek struct {
	KodFormularza     KodFormularza
	WariantFormularza string
	DataWytworzeniaFa string
	SystemInfo        string `xml:",omitempty"`
}

type KodFormularza struct {
	KodSystemowy string `xml:"kodSystemowy,attr"`
	WersjaSchemy string `xml:"wersjaSchemy,attr"`
	Value        string `xml:",chardata"`
}

type Podmiot1 struct {
	PrefiksPodatnika    string `xml:",omitempty"`
	DaneIdentyfikacyjne DaneSprzedawcy
	Adres               Adres
	DaneKontaktowe      []DaneKontaktowe
}

type DaneSprzedawcy struct {
	NIP   string
	Nazwa string
}

type Podmiot2 struct {
	DaneIdentyfikacyjne DaneNabywcy
	Adres               *Adres
	DaneKontaktowe      []DaneKontaktowe
	NrKlienta           string `xml:",omitempty"`
	JST                 string
	GV                  string
}

// DaneNabywcy: dokładnie jeden wariant identyfikatora.
type DaneNabywcy struct {
	NIP      string `xml:",omitempty"`
	KodUE    string `xml:",omitempty"`
	NrVatUE  string `xml:",omitempty"`
	KodKraju string `xml:",omitempty"`
	NrID     string `xml:",omitempty"`
	BrakID   string `xml:",omitempty"`
	Nazwa    string `xml:",omitempty"`
}

type Adres struct {
	KodKraju string
	AdresL1  string
	AdresL2  string `xml:",omitempty"`
}

type DaneKontaktowe struct {
	Email   string `xml:",omitempty"`
	Telefon string `xml:",omitempty"`
}

type Fa struct {
	KodWaluty string
	P1        string   `xml:"P_1"`
	P1M       string   `xml:"P_1M,omitempty"`
	P2        string   `xml:"P_2"`
	P6        string   `xml:"P_6,omitempty"`
	OkresFa   *OkresFa // wyklucza się z P_6
	P13_1     string   `xml:"P_13_1,omitempty"`
	P14_1     string   `xml:"P_14_1,omitempty"`
	P14_1W    string   `xml:"P_14_1W,omitempty"`
	P13_2     string   `xml:"P_13_2,omitempty"`
	P14_2     string   `xml:"P_14_2,omitempty"`
	P14_2W    string   `xml:"P_14_2W,omitempty"`
	P13_3     string   `xml:"P_13_3,omitempty"`
	P14_3     string   `xml:"P_14_3,omitempty"`
	P14_3W    string   `xml:"P_14_3W,omitempty"`
	P13_4     string   `xml:"P_13_4,omitempty"`
	P14_4     string   `xml:"P_14_4,omitempty"`
	P14_4W    string   `xml:"P_14_4W,omitempty"`
	P13_6_1   string   `xml:"P_13_6_1,omitempty"`
	P13_6_2   string   `xml:"P_13_6_2,omitempty"`
	P13_6_3   string   `xml:"P_13_6_3,omitempty"`
	P13_7     string   `xml:"P_13_7,omitempty"`
	P13_8     string   `xml:"P_13_8,omitempty"`
	P13_9     string   `xml:"P_13_9,omitempty"`
	P13_10    string   `xml:"P_13_10,omitempty"`
	P15       string   `xml:"P_15"`
	Adnotacje Adnotacje

	RodzajFaktury string
	DodatkowyOpis []DodatkowyOpis
	FaWiersz      []FaWiersz
	Platnosc      *Platnosc
}

type OkresFa struct {
	Od string `xml:"P_6_Od"`
	Do string `xml:"P_6_Do"`
}

type Adnotacje struct {
	P16                  string `xml:"P_16"`
	P17                  string `xml:"P_17"`
	P18                  string `xml:"P_18"`
	P18A                 string `xml:"P_18A"`
	Zwolnienie           Zwolnienie
	NoweSrodkiTransportu NoweSrodkiTransportu
	P23                  string `xml:"P_23"`
	PMarzy               PMarzy
}

type Zwolnienie struct {
	P19  string `xml:"P_19,omitempty"`
	P19A string `xml:"P_19A,omitempty"`
	P19B string `xml:"P_19B,omitempty"`
	P19C string `xml:"P_19C,omitempty"`
	P19N string `xml:"P_19N,omitempty"`
}

type NoweSrodkiTransportu struct {
	P22N string `xml:"P_22N,omitempty"`
}

type PMarzy struct {
	PMarzyN string `xml:"P_PMarzyN,omitempty"`
}

type DodatkowyOpis struct {
	NrWiersza string `xml:",omitempty"`
	Klucz     string
	Wartosc   string
}

type FaWiersz struct {
	NrWierszaFa string
	P7          string `xml:"P_7,omitempty"`
	PKWiU       string `xml:",omitempty"`
	CN          string `xml:",omitempty"`
	P8A         string `xml:"P_8A,omitempty"`
	P8B         string `xml:"P_8B,omitempty"`
	P9A         string `xml:"P_9A,omitempty"`
	P11         string `xml:"P_11,omitempty"`
	P12         string `xml:"P_12,omitempty"`
	GTU         string `xml:",omitempty"`
	KursWaluty  string `xml:",omitempty"`
}

type Platnosc struct {
	Zaplacono       string `xml:",omitempty"`
	DataZaplaty     string `xml:",omitempty"`
	TerminPlatnosci []TerminPlatnosci
	FormaPlatnosci  string `xml:",omitempty"`
	RachunekBankowy []RachunekBankowy
}

type TerminPlatnosci struct {
	Termin string
}

type RachunekBankowy struct {
	NrRB       string
	SWIFT      string `xml:",omitempty"`
	NazwaBanku string `xml:",omitempty"`
}

// Marshal zapisuje fakturę jako UTF-8 bez BOM. Wynik zapisujemy i wysyłamy
// bajt w bajt: z niego liczony jest skrót w kodzie QR.
func Marshal(f Faktura) ([]byte, error) {
	f.Etd, f.Xsi = etdNS, xsiNS
	var buf bytes.Buffer
	buf.WriteString(xml.Header)
	enc := xml.NewEncoder(&buf)
	enc.Indent("", "\t")
	if err := enc.Encode(f); err != nil {
		return nil, fmt.Errorf("budowa XML: %w", err)
	}
	buf.WriteByte('\n')
	return buf.Bytes(), nil
}

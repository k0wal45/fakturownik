package ksef

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"io"
)

// MaxUPOSize: UPO zbiorcze dla sesji może obejmować wiele faktur.
const MaxUPOSize = 5 << 20

const upoNamespacePrefix = "http://upo.schematy.mf.gov.pl/KSeF/"

// Receipt to potwierdzenie przyjęcia jednej faktury.
type Receipt struct {
	SellerNIP     string `xml:"NipSprzedawcy"`
	KsefNumber    string `xml:"NumerKSeFDokumentu"`
	InvoiceNumber string `xml:"NumerFaktury"`
	IssueDate     string `xml:"DataWystawieniaFaktury"`
	Digest        string `xml:"SkrotDokumentu"` // SHA-256 w zwykłym Base64
}

// Hash zwraca skrót faktury przyjętej przez KSeF w tym samym zapisie co Hash.
func (r Receipt) Hash() string {
	b, err := base64.StdEncoding.DecodeString(r.Digest)
	if err != nil {
		return ""
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// ErrUPO: plik nie jest poświadczeniem odbioru z KSeF.
var ErrUPO = errors.New("plik nie jest UPO z KSeF")

// ParseUPO czyta potwierdzenia z pliku UPO (pojedynczego lub zbiorczego).
func ParseUPO(data []byte) ([]Receipt, error) {
	if len(data) > MaxUPOSize {
		return nil, ErrUPO
	}
	// DOCTYPE nie jest potrzebny w UPO, a otwiera drogę do ataków na parser
	dec := xml.NewDecoder(bytes.NewReader(data))
	for {
		tok, err := dec.RawToken()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, ErrUPO
		}
		if _, bad := tok.(xml.Directive); bad {
			return nil, ErrUPO
		}
	}
	var doc struct {
		XMLName  xml.Name
		Receipts []Receipt `xml:"Dokument"`
	}
	if err := xml.Unmarshal(data, &doc); err != nil || doc.XMLName.Local != "Potwierdzenie" ||
		len(doc.XMLName.Space) < len(upoNamespacePrefix) || doc.XMLName.Space[:len(upoNamespacePrefix)] != upoNamespacePrefix || len(doc.Receipts) == 0 {
		return nil, ErrUPO
	}
	return doc.Receipts, nil
}

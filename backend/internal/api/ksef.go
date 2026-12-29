package api

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"strings"

	"github.com/shopspring/decimal"

	"github.com/k0wal45/fakturownik/internal/fa3"
	"github.com/k0wal45/fakturownik/internal/ksef"
	"github.com/k0wal45/fakturownik/internal/msg"
	"github.com/k0wal45/fakturownik/internal/store"
	"github.com/k0wal45/fakturownik/internal/validate"
)

// limit całego formularza: numer, UPO i XML razem z narzutem multipart
const maxKsefBytes = ksef.MaxUPOSize + validate.MaxSize + 64<<10

// addKsef przyjmuje numer KSeF oraz opcjonalnie UPO i XML pobrany z KSeF.
// Pilnuje, żeby kod QR na PDF pasował do pliku, który naprawdę jest w KSeF.
func (s *Server) addKsef(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	number, upo, ksefXML, err := readKsefForm(w, r)
	if err != nil {
		return err
	}
	v, err := s.store.Invoice(r.Context(), id)
	if err != nil {
		return invoiceError(err)
	}
	if v.Status == store.Draft {
		return fail(http.StatusConflict, "draft", msg.T("Najpierw wygeneruj XML i wyślij go do KSeF.", "Generate the XML and send it to KSeF first."))
	}
	if v.Data.OutsideKsef {
		return fail(http.StatusConflict, "outside_ksef", msg.T("Ta faktura jest wystawiona poza KSeF.", "This invoice was issued outside KSeF."))
	}
	// pliki wgrane wcześniej zostają, dopóki użytkownik nie poda nowych
	if ksefXML == nil {
		ksefXML = v.KsefXML
	}
	if upo == nil {
		upo = v.UPO
	}
	if ksefXML != nil {
		if err := checkKsefXML(r.Context(), v, ksefXML); err != nil {
			return err
		}
		if bytes.Equal(ksefXML, v.XML) {
			ksefXML = nil // ten sam plik: nie ma potrzeby trzymać dwóch kopii
		}
	}
	read := v // zapis się uda tylko wtedy, gdy faktura nadal jest taka jak przy odczycie
	v.KsefXML = ksefXML
	if upo != nil {
		if number, err = checkUPO(v, number, upo); err != nil {
			return err
		}
	}
	doc, err := fa3.Parse(v.ValidXML())
	if err != nil {
		return err
	}
	if err := checkNumber(doc, number); err != nil {
		return err
	}
	gross, err := decimal.NewFromString(doc.Fa.P15)
	if err != nil {
		return err
	}
	err = s.store.SetKsef(r.Context(), read, store.Ksef{
		Number: number, XML: ksefXML, UPO: upo,
		IssueDate: doc.Fa.P1, BuyerName: doc.Podmiot2.DaneIdentyfikacyjne.Nazwa, Currency: doc.Fa.KodWaluty, Gross: gross.StringFixed(2),
	})
	switch {
	case errors.Is(err, store.ErrDuplicate):
		return invalid(msg.Fields{"ksefNumber": msg.T("Ten numer KSeF jest już przypisany do innej faktury.", "This KSeF number is already assigned to another invoice.")})
	case errors.Is(err, store.ErrChanged):
		return fail(http.StatusConflict, "changed", msg.T("Faktura zmieniła się w międzyczasie. Odśwież stronę i sprawdź, czy to ta sama wersja, która jest w KSeF.",
			"The invoice has changed in the meantime. Refresh the page and check that it is the version sent to KSeF."))
	case err != nil:
		return err
	}
	return s.writeInvoice(w, r, id, http.StatusOK, nil)
}

func (s *Server) removeKsef(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	if err := s.store.ClearKsef(r.Context(), id); err != nil {
		return invoiceError(err)
	}
	return s.writeInvoice(w, r, id, http.StatusOK, nil)
}

func (s *Server) invoiceUPO(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	v, err := s.store.Invoice(r.Context(), id)
	if err != nil {
		return invoiceError(err)
	}
	if len(v.UPO) == 0 {
		return notFound(msg.T("Faktura nie ma zapisanego UPO.", "The invoice has no saved UPO."))
	}
	return sendFile(w, "application/xml", "attachment", "UPO_"+fa3.SafeName(v.KsefNumber)+".xml", v.UPO)
}

func (s *Server) qrLink(v store.Invoice) (string, error) {
	doc, err := fa3.Parse(v.ValidXML())
	if err != nil {
		return "", err
	}
	return s.ksef.InvoiceLink(doc.Podmiot1.DaneIdentyfikacyjne.NIP, doc.Fa.P1, ksef.Hash(v.ValidXML()))
}

// readKsefForm czyta formularz bez zapisywania plików na dysku.
func readKsefForm(w http.ResponseWriter, r *http.Request) (number string, upo, xml []byte, err error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxKsefBytes)
	form, err := r.MultipartReader()
	if err != nil {
		return "", nil, nil, fail(http.StatusUnsupportedMediaType, "unsupported_media_type",
			msg.T("Oczekiwano formularza z plikami (multipart/form-data).", "A multipart/form-data form was expected."))
	}
	for {
		part, err := form.NextPart()
		if errors.Is(err, io.EOF) {
			return ksef.CleanNumber(number), upo, xml, nil
		}
		if err != nil {
			return "", nil, nil, formError(err)
		}
		switch part.FormName() {
		case "ksefNumber":
			b, err := readPart(part, 100)
			if err != nil {
				return "", nil, nil, err
			}
			number = string(b)
		case "upo":
			if upo, err = readPart(part, ksef.MaxUPOSize); err != nil {
				return "", nil, nil, err
			}
		case "xml":
			if xml, err = readPart(part, validate.MaxSize); err != nil {
				return "", nil, nil, err
			}
		default:
			return "", nil, nil, badRequest(msg.T("Nieznane pole formularza.", "Unknown form field."))
		}
	}
}

// readPart czyta pole; puste traktuje jak nieprzesłane.
func readPart(part *multipart.Part, limit int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(part, limit+1))
	if err != nil {
		return nil, formError(err)
	}
	if int64(len(b)) > limit {
		return nil, errTooLarge()
	}
	if len(b) == 0 {
		return nil, nil
	}
	return b, nil
}

func formError(err error) error {
	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) {
		return errTooLarge()
	}
	return badRequest(msg.T("Nieprawidłowy formularz.", "Invalid form."))
}

// checkKsefXML sprawdza, czy plik pobrany z KSeF to ta sama faktura i czy umiemy ją pokazać na PDF.
func checkKsefXML(ctx context.Context, v store.Invoice, xml []byte) error {
	if err := validate.Invoice(ctx, xml); err != nil {
		return xmlError(err, msg.T("Wgrany XML nie jest poprawną fakturą FA(3).", "The uploaded XML is not a valid FA(3) invoice."))
	}
	doc, err := fa3.Parse(xml)
	var unsupported *fa3.UnsupportedError
	if errors.As(err, &unsupported) {
		e := fail(http.StatusUnprocessableEntity, "xml_unsupported", msg.T(
			"Ten XML zawiera dane, których aplikacja nie umie pokazać na PDF, więc PDF byłby niezgodny z fakturą.",
			"This XML contains data the application cannot show on the PDF, so the PDF would not match the invoice."))
		e.details = unsupported.Elements[:min(len(unsupported.Elements), 20)]
		return e
	}
	if err != nil {
		return err
	}
	if doc.Podmiot1.DaneIdentyfikacyjne.NIP != v.Seller.NIP || doc.Fa.P2 != v.Number || doc.Fa.RodzajFaktury != v.Data.InvoiceType {
		return invalid(msg.Fields{"xml": msg.T("To plik innej faktury: nie zgadza się NIP sprzedawcy, numer albo rodzaj faktury.",
			"This is a different invoice: the seller's NIP, the number or the invoice type does not match.")})
	}
	return nil
}

// ksefDifferences ostrzega, że obowiązujący plik z KSeF ma inne dane niż formularz.
func ksefDifferences(v store.Invoice) ([]msg.Text, error) {
	if len(v.KsefXML) == 0 {
		return nil, nil
	}
	diff, err := fa3.Diff(v.XML, v.KsefXML)
	if err != nil || len(diff) == 0 {
		return nil, err
	}
	shown := strings.Join(diff[:min(len(diff), 10)], ", ")
	return []msg.Text{msg.Tf("Plik z KSeF różni się od wygenerowanego. Na PDF trafią dane z KSeF. Różnice: %s.",
		"The file from KSeF differs from the generated one. The PDF will use the data from KSeF. Differences: %s.", shown)}, nil
}

// checkUPO znajduje potwierdzenie tej faktury i porównuje skrót przyjętego pliku
// z naszym. Zwraca numer KSeF (z UPO, jeśli użytkownik go nie wpisał).
func checkUPO(v store.Invoice, number string, upo []byte) (string, error) {
	receipts, err := ksef.ParseUPO(upo)
	if err != nil {
		return "", invalid(msg.Fields{"upo": msg.T("To nie jest plik UPO z KSeF.", "This is not a UPO file from KSeF.")})
	}
	for _, rc := range receipts {
		if rc.SellerNIP != v.Seller.NIP || rc.InvoiceNumber != v.Number || number != "" && rc.KsefNumber != number {
			continue
		}
		if rc.Hash() != ksef.Hash(v.ValidXML()) {
			return "", fail(http.StatusConflict, "hash_mismatch", msg.T(
				"W KSeF jest inny plik niż zapisany w aplikacji, więc kod QR byłby błędny. Pobierz XML tej faktury z KSeF i wgraj go razem z UPO.",
				"The file in KSeF differs from the one stored here, so the QR code would be wrong. Download the XML of this invoice from KSeF and upload it together with the UPO."))
		}
		return rc.KsefNumber, nil
	}
	return "", invalid(msg.Fields{"upo": msg.T("UPO nie dotyczy tej faktury: nie zgadza się NIP, numer faktury albo numer KSeF.",
		"The UPO is not for this invoice: the NIP, invoice number or KSeF number does not match.")})
}

func checkNumber(doc fa3.Faktura, number string) error {
	bad := func(text msg.Text) error { return invalid(msg.Fields{"ksefNumber": text}) }
	if number == "" {
		return bad(msg.T("Wpisz numer KSeF albo wgraj UPO.", "Enter the KSeF number or upload the UPO."))
	}
	n, err := ksef.ParseNumber(number)
	switch {
	case err != nil:
		return bad(msg.T("Nieprawidłowy numer KSeF: sprawdź, czy jest przepisany bez pomyłki (np. 5265877635-20250826-0100001AF629-AF).",
			"Invalid KSeF number: check it for typos (e.g. 5265877635-20250826-0100001AF629-AF)."))
	case n.NIP != doc.Podmiot1.DaneIdentyfikacyjne.NIP:
		return bad(msg.T("Numer KSeF zaczyna się od innego NIP-u niż Twój.", "The KSeF number starts with a NIP other than yours."))
	case n.Date < doc.Fa.P1:
		return bad(msg.T("Numer KSeF ma datę wcześniejszą niż data wystawienia faktury.", "The date in the KSeF number is earlier than the invoice issue date."))
	}
	return nil
}

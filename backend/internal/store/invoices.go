package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"regexp"
	"strconv"

	"github.com/k0wal45/fakturownik/internal/model"
)

// Status faktury.
type Status string

const (
	Draft           Status = "DRAFT"
	XMLGenerated    Status = "XML_GENERATED"
	KsefNumberAdded Status = "KSEF_NUMBER_ADDED"
	PDFGenerated    Status = "PDF_GENERATED"
)

// Rate to kurs zapisany z fakturą. Table i Date są puste dla kursu ręcznego.
type Rate struct {
	Rate        string `json:"rate"`
	Table       string `json:"table,omitempty"`
	Date        string `json:"date,omitempty"`
	Provisional bool   `json:"provisional,omitempty"`
}

// Summary to wiersz historii faktur.
type Summary struct {
	ID          int64  `json:"id"`
	Status      Status `json:"status"`
	OutsideKsef bool   `json:"outsideKsef"`
	Number      string `json:"number"`
	IssueDate   string `json:"issueDate"`
	BuyerName   string `json:"buyerName"`
	Currency    string `json:"currency"`
	Gross       string `json:"gross"`
	KsefNumber  string `json:"ksefNumber"`
}

// Invoice to pełny zapis faktury.
type Invoice struct {
	Summary
	Data      model.Invoice
	Seller    model.Seller    // z chwili wystawienia
	Totals    json.RawMessage // calc.Result
	Rate      *Rate
	XML       []byte
	KsefXML   []byte
	UPO       []byte
	Files     []File // bez treści
	CreatedAt string
	UpdatedAt string
}

// ValidXML zwraca plik obowiązujący: ten z KSeF, a jeśli go nie wgrano, nasz.
func (i Invoice) ValidXML() []byte {
	if len(i.KsefXML) > 0 {
		return i.KsefXML
	}
	return i.XML
}

// File to wygenerowany PDF.
type File struct {
	Lang      string `json:"lang"`
	CreatedAt string `json:"createdAt"`
}

const summaryColumns = `id, status, outside_ksef, number, issue_date, buyer_name, currency, gross, COALESCE(ksef_number, '')`

func (v *Summary) targets() []any {
	return []any{&v.ID, &v.Status, &v.OutsideKsef, &v.Number, &v.IssueDate, &v.BuyerName, &v.Currency, &v.Gross, &v.KsefNumber}
}

// Invoices zwraca historię od najnowszych.
func (s *Store) Invoices(ctx context.Context) ([]Summary, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+summaryColumns+` FROM invoices ORDER BY issue_date DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Summary{}
	for rows.Next() {
		var v Summary
		if err := rows.Scan(v.targets()...); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// Issued to wystawiona faktura w zakresie potrzebnym do podsumowań.
type Issued struct {
	ID   int64
	XML  []byte // plik obowiązujący
	Rate *Rate  // nil, gdy nie zapisano kursu albo obowiązuje inny plik z KSeF
}

// Issued zwraca wszystkie faktury oprócz wersji roboczych.
func (s *Store) Issued(ctx context.Context) ([]Issued, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, COALESCE(ksef_xml, xml), CASE WHEN ksef_xml IS NULL THEN rate END
		FROM invoices WHERE status <> 'DRAFT' ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Issued
	for rows.Next() {
		var v Issued
		var rate sql.NullString
		if err := rows.Scan(&v.ID, &v.XML, &rate); err != nil {
			return nil, err
		}
		if rate.Valid {
			if err := json.Unmarshal([]byte(rate.String), &v.Rate); err != nil {
				return nil, err
			}
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// Invoice zwraca jedną fakturę.
func (s *Store) Invoice(ctx context.Context, id int64) (Invoice, error) {
	var v Invoice
	var data string
	var seller, totals, rate sql.NullString
	row := s.db.QueryRowContext(ctx, `SELECT `+summaryColumns+`, data, seller, totals, rate, xml, ksef_xml, upo, created_at, updated_at
		FROM invoices WHERE id = ?`, id)
	err := row.Scan(append(v.targets(), &data, &seller, &totals, &rate, &v.XML, &v.KsefXML, &v.UPO, &v.CreatedAt, &v.UpdatedAt)...)
	if errors.Is(err, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	if err != nil {
		return v, err
	}
	if err := json.Unmarshal([]byte(data), &v.Data); err != nil {
		return v, err
	}
	if seller.Valid {
		if err := json.Unmarshal([]byte(seller.String), &v.Seller); err != nil {
			return v, err
		}
	}
	if totals.Valid {
		v.Totals = json.RawMessage(totals.String)
	}
	if rate.Valid {
		v.Rate = &Rate{}
		if err := json.Unmarshal([]byte(rate.String), v.Rate); err != nil {
			return v, err
		}
	}
	v.Files, err = s.files(ctx, id)
	return v, err
}

func (s *Store) files(ctx context.Context, id int64) ([]File, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT lang, created_at FROM invoice_files WHERE invoice_id = ? ORDER BY lang`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []File{}
	for rows.Next() {
		var f File
		if err := rows.Scan(&f.Lang, &f.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// SaveInvoice tworzy fakturę (ID == 0) albo zastępuje istniejącą, o ile nie ma
// numeru KSeF. Usuwa stare PDF-y, bo pokazywałyby nieaktualne dane.
func (s *Store) SaveInvoice(ctx context.Context, v Invoice) (int64, error) {
	data, err := toJSON(v.Data)
	if err != nil {
		return 0, err
	}
	var seller, totals, rate any
	if v.Status != Draft {
		if seller, err = toJSON(v.Seller); err != nil {
			return 0, err
		}
		totals = string(v.Totals)
	}
	if v.Rate != nil {
		if rate, err = toJSON(v.Rate); err != nil {
			return 0, err
		}
	}
	now := s.timestamp()
	id := v.ID
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		if id == 0 {
			res, err := tx.ExecContext(ctx, `INSERT INTO invoices(status, outside_ksef, seller_nip, number, issue_date, buyer_name, currency, gross,
				data, seller, totals, rate, xml, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				v.Status, v.Data.OutsideKsef, v.Seller.NIP, v.Data.Number, v.Data.IssueDate, v.Data.Buyer.Name, v.Data.Currency, v.Gross,
				data, seller, totals, rate, v.XML, now, now)
			if err != nil {
				return err
			}
			id, err = res.LastInsertId()
			return err
		}
		if err := unlocked(ctx, tx, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE invoices SET status = ?, outside_ksef = ?, seller_nip = ?, number = ?, issue_date = ?,
			buyer_name = ?, currency = ?, gross = ?, data = ?, seller = ?, totals = ?, rate = ?, xml = ?, updated_at = ? WHERE id = ?`,
			v.Status, v.Data.OutsideKsef, v.Seller.NIP, v.Data.Number, v.Data.IssueDate, v.Data.Buyer.Name, v.Data.Currency, v.Gross,
			data, seller, totals, rate, v.XML, now, id); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM invoice_files WHERE invoice_id = ?`, id)
		return err
	})
	if isDuplicate(err) {
		return 0, ErrDuplicate
	}
	return id, err
}

// unlocked sprawdza w transakcji, czy fakturę wolno jeszcze zmienić.
func unlocked(ctx context.Context, tx *sql.Tx, id int64) error {
	var locked bool
	err := tx.QueryRowContext(ctx, `SELECT ksef_number IS NOT NULL FROM invoices WHERE id = ?`, id).Scan(&locked)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return ErrNotFound
	case err != nil:
		return err
	case locked:
		return ErrLocked
	}
	return nil
}

// Ksef to numer i pliki z KSeF (puste = brak) oraz dane do historii odczytane
// z obowiązującego pliku XML.
type Ksef struct {
	Number                                string
	XML, UPO                              []byte
	IssueDate, BuyerName, Currency, Gross string
}

// SetKsef zapisuje numer KSeF i usuwa stare PDF-y. Zwraca ErrChanged, jeśli od
// odczytu v zmieniła się faktura: numer i UPO były sprawdzane z jej poprzednią treścią.
func (s *Store) SetKsef(ctx context.Context, v Invoice, k Ksef) error {
	err := s.changeKsef(ctx, v.ID, `UPDATE invoices SET status = ?, ksef_number = ?, ksef_xml = ?, upo = ?,
		issue_date = ?, buyer_name = ?, currency = ?, gross = ?, updated_at = ?
		WHERE id = ? AND NOT outside_ksef AND xml = ? AND ksef_xml IS ? AND upo IS ? AND COALESCE(ksef_number, '') = ?`,
		KsefNumberAdded, k.Number, nilIfEmpty(k.XML), nilIfEmpty(k.UPO), k.IssueDate, k.BuyerName, k.Currency, k.Gross, s.timestamp(),
		v.ID, v.XML, nilIfEmpty(v.KsefXML), nilIfEmpty(v.UPO), v.KsefNumber)
	switch {
	case isDuplicate(err):
		return ErrDuplicate
	case errors.Is(err, ErrNotFound):
		return ErrChanged
	}
	return err
}

// ClearKsef cofa wpisanie numeru, np. gdy trafił do niewłaściwej faktury. Historia
// znowu pokazuje dane z formularza, bo obowiązuje nasz plik.
func (s *Store) ClearKsef(ctx context.Context, id int64) error {
	return s.changeKsef(ctx, id, `UPDATE invoices SET status = ?, ksef_number = NULL, ksef_xml = NULL, upo = NULL,
		issue_date = data ->> '$.issueDate', buyer_name = data ->> '$.buyer.name', currency = data ->> '$.currency',
		gross = totals ->> '$.gross', updated_at = ?
		WHERE id = ? AND status <> 'DRAFT' AND NOT outside_ksef`, XMLGenerated, s.timestamp(), id)
}

func (s *Store) changeKsef(ctx context.Context, id int64, query string, args ...any) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if err := changed(tx.ExecContext(ctx, query, args...)); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM invoice_files WHERE invoice_id = ?`, id)
		return err
	})
}

// SavePDFs zapisuje pliki PDF (klucz: język, np. "en" albo "en-pl") i kurs, z którym
// powstały. Pliki w innych językach zostają. Zwraca ErrChanged, jeśli od odczytu v
// zmieniła się treść faktury albo numer KSeF.
func (s *Store) SavePDFs(ctx context.Context, v Invoice, rate *Rate, files map[string][]byte) error {
	var rateJSON any
	if rate != nil {
		var err error
		if rateJSON, err = toJSON(rate); err != nil {
			return err
		}
	}
	now := s.timestamp()
	return s.inTx(ctx, func(tx *sql.Tx) error {
		err := changed(tx.ExecContext(ctx, `UPDATE invoices SET status = ?, rate = COALESCE(?, rate), updated_at = ?
			WHERE id = ? AND COALESCE(ksef_xml, xml) = ? AND COALESCE(ksef_number, '') = ?`,
			PDFGenerated, rateJSON, now, v.ID, v.ValidXML(), v.KsefNumber))
		if errors.Is(err, ErrNotFound) {
			return ErrChanged
		}
		if err != nil {
			return err
		}
		for lang, content := range files {
			if _, err := tx.ExecContext(ctx, `INSERT INTO invoice_files(invoice_id, lang, content, created_at) VALUES (?, ?, ?, ?)
				ON CONFLICT(invoice_id, lang) DO UPDATE SET content = excluded.content, created_at = excluded.created_at`, v.ID, lang, content, now); err != nil {
				return err
			}
		}
		return nil
	})
}

// SaveRate dopisuje kurs do faktury odczytanej jako v. Treść się nie zmienia, więc PDF-y i data zmiany zostają.
// Zwraca ErrChanged, jeśli faktura zmieniła się od odczytu.
func (s *Store) SaveRate(ctx context.Context, v Invoice, rate Rate) error {
	raw, err := toJSON(rate)
	if err != nil {
		return err
	}
	var old any
	if v.Rate != nil {
		if old, err = toJSON(v.Rate); err != nil {
			return err
		}
	}
	err = changed(s.db.ExecContext(ctx, `UPDATE invoices SET rate = ? WHERE id = ? AND xml = ? AND ksef_xml IS NULL AND rate IS ?`,
		raw, v.ID, v.XML, old))
	if errors.Is(err, ErrNotFound) {
		return ErrChanged
	}
	return err
}

// PDF zwraca zapisany plik.
func (s *Store) PDF(ctx context.Context, id int64, lang string) ([]byte, error) {
	var content []byte
	err := s.db.QueryRowContext(ctx, `SELECT content FROM invoice_files WHERE invoice_id = ? AND lang = ?`, id, lang).Scan(&content)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return content, err
}

func nilIfEmpty(b []byte) any {
	if len(b) == 0 {
		return nil
	}
	return b
}

// DeleteInvoice usuwa fakturę, której nie ma w KSeF.
func (s *Store) DeleteInvoice(ctx context.Context, id int64) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if err := unlocked(ctx, tx, id); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM invoices WHERE id = ?`, id)
		return err
	})
}

// NumberTaken mówi, czy inna wystawiona faktura sprzedawcy ma już ten numer.
func (s *Store) NumberTaken(ctx context.Context, nip, number string, exceptID int64) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM invoices WHERE seller_nip = ? AND number = ? AND id <> ? AND status <> 'DRAFT'`,
		nip, number, exceptID).Scan(&n)
	return n > 0, err
}

var numberPattern = regexp.MustCompile(`^(\d{1,9})/(\d{2}/\d{4})$`)

// NextNumber proponuje kolejny numer {nr}/{MM}/{RRRR} dla miesiąca daty RRRR-MM-DD.
// Uwzględnia też wersje robocze, żeby dwie nie dostały tego samego numeru.
func (s *Store) NextNumber(ctx context.Context, date string) (string, error) {
	month := date[5:7] + "/" + date[:4]
	rows, err := s.db.QueryContext(ctx, `SELECT number FROM invoices WHERE number LIKE ?`, "%/"+month)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	highest := 0
	for rows.Next() {
		var number string
		if err := rows.Scan(&number); err != nil {
			return "", err
		}
		if m := numberPattern.FindStringSubmatch(number); m != nil && m[2] == month {
			if n, err := strconv.Atoi(m[1]); err == nil {
				highest = max(highest, n)
			}
		}
	}
	return strconv.Itoa(highest+1) + "/" + month, rows.Err()
}

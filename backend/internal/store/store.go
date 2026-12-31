// Package store zapisuje sprzedawcę, kontrahentów i faktury w SQLite.
//
// Baza ma jedno połączenie (db.Open), więc nie wolno wykonywać zapytania, gdy
// otwarty jest wynik poprzedniego: program by się zakleszczył.
package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"github.com/k0wal45/fakturownik/internal/model"
)

var (
	ErrNotFound  = errors.New("nie znaleziono")
	ErrDuplicate = errors.New("taki wpis już istnieje")
	// ErrLocked: faktura ma numer KSeF, więc nie można jej zmienić ani usunąć.
	ErrLocked = errors.New("faktura jest już w KSeF")
	// ErrChanged: faktura zmieniła się między odczytem a zapisem.
	ErrChanged = errors.New("faktura zmieniła się w międzyczasie")
)

type Store struct {
	db  *sql.DB
	now func() time.Time
}

func New(db *sql.DB, now func() time.Time) *Store { return &Store{db: db, now: now} }

func (s *Store) timestamp() string { return s.now().UTC().Format(time.RFC3339) }

func toJSON(v any) (string, error) {
	b, err := json.Marshal(v)
	return string(b), err
}

func isDuplicate(err error) bool {
	var e *sqlite.Error
	return errors.As(err, &e) && e.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE
}

// ---------- sprzedawca ----------

// Seller zwraca profil sprzedawcy albo ErrNotFound.
func (s *Store) Seller(ctx context.Context) (model.Seller, error) {
	var raw string
	var out model.Seller
	err := s.db.QueryRowContext(ctx, `SELECT data FROM seller WHERE id = 1`).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return out, ErrNotFound
	}
	if err != nil {
		return out, err
	}
	return out, json.Unmarshal([]byte(raw), &out)
}

func (s *Store) SaveSeller(ctx context.Context, seller model.Seller) error {
	raw, err := toJSON(seller)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO seller(id, data) VALUES (1, ?) ON CONFLICT(id) DO UPDATE SET data = excluded.data`, raw)
	return err
}

// ---------- kontrahenci ----------

// Contractor to zapisany nabywca.
type Contractor struct {
	ID int64 `json:"id"`
	model.Buyer
}

// ident to klucz, po którym rozpoznajemy tego samego kontrahenta.
func ident(b model.Buyer) any {
	switch b.IDType {
	case model.BuyerPLNIP:
		return "PL:" + b.NIP
	case model.BuyerEUVAT:
		return "UE:" + b.KodUE + b.NrVatUE
	case model.BuyerOtherID:
		return "ID:" + b.IDCountry + ":" + b.NrID
	default:
		return nil
	}
}

// SameContractor mówi, czy obaj nabywcy to ten sam zapisany kontrahent.
func SameContractor(a, b model.Buyer) bool { return ident(a) == ident(b) }

func (s *Store) Contractors(ctx context.Context) ([]Contractor, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, data FROM contractors ORDER BY name COLLATE NOCASE, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Contractor{}
	for rows.Next() {
		var c Contractor
		var raw string
		if err := rows.Scan(&c.ID, &raw); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(raw), &c.Buyer); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) CreateContractor(ctx context.Context, b model.Buyer) (Contractor, error) {
	raw, err := toJSON(b)
	if err != nil {
		return Contractor{}, err
	}
	res, err := s.db.ExecContext(ctx, `INSERT INTO contractors(ident, name, data) VALUES (?, ?, ?)`, ident(b), b.Name, raw)
	if isDuplicate(err) {
		return Contractor{}, ErrDuplicate
	}
	if err != nil {
		return Contractor{}, err
	}
	id, err := res.LastInsertId()
	return Contractor{ID: id, Buyer: b}, err
}

func (s *Store) UpdateContractor(ctx context.Context, id int64, b model.Buyer) error {
	raw, err := toJSON(b)
	if err != nil {
		return err
	}
	res, err := s.db.ExecContext(ctx, `UPDATE contractors SET ident = ?, name = ?, data = ? WHERE id = ?`, ident(b), b.Name, raw, id)
	if isDuplicate(err) {
		return ErrDuplicate
	}
	return changed(res, err)
}

func (s *Store) DeleteContractor(ctx context.Context, id int64) error {
	return changed(s.db.ExecContext(ctx, `DELETE FROM contractors WHERE id = ?`, id))
}

// PlnChoice zwraca wybór zapamiętany dla nabywcy; pusty, gdy nie ma go wśród kontrahentów.
func (s *Store) PlnChoice(ctx context.Context, b model.Buyer) (model.PlnChoice, error) {
	var c model.PlnChoice
	err := s.db.QueryRowContext(ctx, `SELECT pln_main, pln_polish FROM contractors WHERE ident = ?`, ident(b)).Scan(&c.Main, &c.Polish)
	if errors.Is(err, sql.ErrNoRows) {
		return model.PlnChoice{}, nil
	}
	return c, err
}

// SavePlnChoice zapamiętuje wybór; nil zostawia poprzedni. Nabywcy bez identyfikatora nie da się rozpoznać.
func (s *Store) SavePlnChoice(ctx context.Context, b model.Buyer, c model.PlnChoice) error {
	_, err := s.db.ExecContext(ctx, `UPDATE contractors SET pln_main = COALESCE(?, pln_main), pln_polish = COALESCE(?, pln_polish)
		WHERE ident = ?`, c.Main, c.Polish, ident(b))
	return err
}

func changed(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return ErrNotFound
	}
	return err
}

// inTx wykonuje fn w transakcji.
func (s *Store) inTx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return fmt.Errorf("%w (wycofanie transakcji: %w)", err, rbErr)
		}
		return err
	}
	return tx.Commit()
}

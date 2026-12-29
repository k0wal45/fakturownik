package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/k0wal45/fakturownik/internal/model"
)

// seedData to dane startowe (wzór: seed.example.json w katalogu głównym repo).
type seedData struct {
	Seller      model.Seller   `json:"seller"`
	Contractors []model.Buyer  `json:"contractors"`
	Invoice     *model.Invoice `json:"invoice"` // wersja robocza, może być niepełna
}

// Seed wczytuje dane startowe do pustej bazy. Zwraca false, gdy sprzedawca już
// jest zapisany: istniejących danych nigdy nie nadpisuje.
func (s *Store) Seed(ctx context.Context, r io.Reader) (bool, error) {
	if _, err := s.Seller(ctx); !errors.Is(err, ErrNotFound) {
		return false, err
	}
	var in seedData
	dec := json.NewDecoder(io.LimitReader(r, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		return false, fmt.Errorf("dane startowe: %w", err)
	}
	in.Seller.Normalize()
	for field, text := range in.Seller.Validate() {
		return false, fmt.Errorf("dane startowe: seller.%s: %w", field, text)
	}
	for i := range in.Contractors {
		in.Contractors[i].Normalize()
		for field, text := range in.Contractors[i].Validate("") {
			return false, fmt.Errorf("dane startowe: contractors.%d.%s: %w", i, field, text)
		}
	}
	for _, c := range in.Contractors {
		if _, err := s.CreateContractor(ctx, c); err != nil && !errors.Is(err, ErrDuplicate) {
			return false, err
		}
	}
	if in.Invoice != nil {
		in.Invoice.Normalize()
		if _, err := s.SaveInvoice(ctx, Invoice{Summary: Summary{Status: Draft}, Data: *in.Invoice}); err != nil {
			return false, err
		}
	}
	// sprzedawca na końcu: jeśli coś wyżej się nie uda, następny start spróbuje ponownie
	return true, s.SaveSeller(ctx, in.Seller)
}

package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/k0wal45/fakturownik/internal/db"
	"github.com/k0wal45/fakturownik/internal/model"
)

func open(t *testing.T) *Store {
	t.Helper()
	conn, err := db.Open(t.Context(), filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return New(conn, func() time.Time { return time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC) })
}

func issued(number string) Invoice {
	return Invoice{
		Summary: Summary{Status: XMLGenerated, Gross: "1920.00"},
		Data:    model.Invoice{Number: number, IssueDate: "2026-12-29", Currency: "EUR", Buyer: model.Buyer{Name: "Klient"}},
		Seller:  model.Seller{NIP: "5265877635"}, Totals: json.RawMessage(`{"gross":"1920.00"}`),
		Rate: &Rate{Rate: "4.4313", Table: "251/A/NBP/2026", Date: "2026-12-29"}, XML: []byte("<x>\r\n\x00ż</x>\n"),
	}
}

func TestSeller(t *testing.T) {
	s := open(t)
	if _, err := s.Seller(t.Context()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("pusta baza: %v", err)
	}
	for _, name := range []string{"Pierwsza", "Druga"} {
		if err := s.SaveSeller(t.Context(), model.Seller{Name: name}); err != nil {
			t.Fatal(err)
		}
		if got, err := s.Seller(t.Context()); err != nil || got.Name != name {
			t.Fatalf("%+v %v", got, err)
		}
	}
}

func TestContractors(t *testing.T) {
	s := open(t)
	b := model.Buyer{IDType: model.BuyerPLNIP, NIP: "1111111111", Name: "Beta"}
	c, err := s.CreateContractor(t.Context(), b)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateContractor(t.Context(), b); !errors.Is(err, ErrDuplicate) {
		t.Errorf("ten sam NIP: %v", err)
	}
	// nabywcy bez identyfikatora mogą się powtarzać
	for range 2 {
		if _, err := s.CreateContractor(t.Context(), model.Buyer{IDType: model.BuyerNone, Name: "alfa"}); err != nil {
			t.Error(err)
		}
	}
	list, err := s.Contractors(t.Context())
	if err != nil || len(list) != 3 || list[0].Name != "alfa" || list[2].Name != "Beta" {
		t.Fatalf("lista: %+v %v", list, err)
	}
	b.Name = "Gamma"
	if err := s.UpdateContractor(t.Context(), c.ID, b); err != nil {
		t.Error(err)
	}
	if err := s.UpdateContractor(t.Context(), list[0].ID, b); !errors.Is(err, ErrDuplicate) {
		t.Errorf("zmiana na zajęty NIP: %v", err)
	}
	if err := s.DeleteContractor(t.Context(), c.ID); err != nil {
		t.Error(err)
	}
	if err := s.DeleteContractor(t.Context(), c.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("ponowne usunięcie: %v", err)
	}
}

func TestInvoiceRoundTrip(t *testing.T) {
	s := open(t)
	in := issued("1/12/2026")
	id, err := s.SaveInvoice(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Invoice(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got.XML, in.XML) {
		t.Errorf("XML musi wrócić bajt w bajt: %q", got.XML)
	}
	if got.Seller.NIP != "5265877635" || got.Rate.Table != "251/A/NBP/2026" || got.BuyerName != "Klient" || got.KsefNumber != "" || got.Files == nil {
		t.Errorf("%+v", got)
	}
	if _, err := s.Invoice(t.Context(), 999); !errors.Is(err, ErrNotFound) {
		t.Errorf("brak faktury: %v", err)
	}
}

func TestNumberIsUniqueExceptDrafts(t *testing.T) {
	s := open(t)
	id, err := s.SaveInvoice(t.Context(), issued("1/12/2026"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveInvoice(t.Context(), issued("1/12/2026")); !errors.Is(err, ErrDuplicate) {
		t.Errorf("powtórzony numer: %v", err)
	}
	draft := issued("1/12/2026")
	draft.Status, draft.XML = Draft, nil
	if _, err := s.SaveInvoice(t.Context(), draft); err != nil {
		t.Errorf("wersja robocza z tym samym numerem: %v", err)
	}
	for except, want := range map[int64]bool{0: true, id: false} {
		if taken, err := s.NumberTaken(t.Context(), "5265877635", "1/12/2026", except); err != nil || taken != want {
			t.Errorf("NumberTaken poza %d: %v %v", except, taken, err)
		}
	}
}

func TestLockedInvoice(t *testing.T) {
	s := open(t)
	v := issued("1/12/2026")
	id, err := s.SaveInvoice(t.Context(), v)
	if err != nil {
		t.Fatal(err)
	}
	v.ID = id
	if _, err := s.SaveInvoice(t.Context(), v); err != nil {
		t.Fatalf("zmiana przed KSeF: %v", err)
	}
	if _, err := s.db.ExecContext(t.Context(), `UPDATE invoices SET ksef_number = 'x' WHERE id = ?`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveInvoice(t.Context(), v); !errors.Is(err, ErrLocked) {
		t.Errorf("zmiana po KSeF: %v", err)
	}
	if err := s.DeleteInvoice(t.Context(), id); !errors.Is(err, ErrLocked) {
		t.Errorf("usunięcie po KSeF: %v", err)
	}
	if err := s.DeleteInvoice(t.Context(), 999); !errors.Is(err, ErrNotFound) {
		t.Errorf("usunięcie nieistniejącej: %v", err)
	}
}

func TestNextNumber(t *testing.T) {
	s := open(t)
	next := func(date, want string) {
		t.Helper()
		if got, err := s.NextNumber(t.Context(), date); err != nil || got != want {
			t.Errorf("%s: %q %v, oczekiwano %q", date, got, err, want)
		}
	}
	next("2026-12-29", "1/12/2026")
	for _, n := range []string{"2/12/2026", "10/12/2026", "FV/99/12/2026", "7/11/2026", "500/12/2025"} {
		if _, err := s.SaveInvoice(t.Context(), issued(n)); err != nil {
			t.Fatal(err)
		}
	}
	next("2026-12-29", "11/12/2026")
	next("2026-11-02", "8/11/2026")
	next("2027-01-02", "1/01/2027")
}

func TestSeed(t *testing.T) {
	example, err := os.ReadFile("../../../seed.example.json")
	if err != nil {
		t.Fatal(err)
	}
	s := open(t)
	if loaded, err := s.Seed(t.Context(), bytes.NewReader(example)); err != nil || !loaded {
		t.Fatalf("wzór danych startowych: %v %v", loaded, err)
	}
	list, err := s.Invoices(t.Context())
	if err != nil || len(list) != 1 || list[0].Status != Draft {
		t.Fatalf("%+v %v", list, err)
	}
	// drugi start niczego nie zmienia
	if err := s.SaveSeller(t.Context(), model.Seller{Name: "Zmieniona"}); err != nil {
		t.Fatal(err)
	}
	if loaded, err := s.Seed(t.Context(), bytes.NewReader(example)); err != nil || loaded {
		t.Fatalf("ponowne wczytanie: %v %v", loaded, err)
	}
	if got, _ := s.Seller(t.Context()); got.Name != "Zmieniona" {
		t.Error("dane startowe nadpisały profil")
	}
	for _, bad := range []string{`{`, `{"nieznane":1}`, `{"seller":{"nip":"1"}}`} {
		if loaded, err := open(t).Seed(t.Context(), strings.NewReader(bad)); err == nil || loaded {
			t.Errorf("%s: oczekiwano błędu", bad)
		}
	}
}

func TestPDFsBelongToOneVersion(t *testing.T) {
	s := open(t)
	id, err := s.SaveInvoice(t.Context(), issued("1/12/2026"))
	if err != nil {
		t.Fatal(err)
	}
	v, err := s.Invoice(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{"en": []byte("a"), "pl": []byte("b")}
	if err := s.SavePDFs(t.Context(), v, nil, files); err != nil {
		t.Fatal(err)
	}
	if err := s.SavePDFs(t.Context(), v, &Rate{Rate: "4.5"}, map[string][]byte{"en": []byte("c")}); err != nil {
		t.Fatal(err)
	}
	got, err := s.Invoice(t.Context(), id)
	if err != nil || got.Status != PDFGenerated || len(got.Files) != 2 || got.Rate.Rate != "4.5" {
		t.Fatalf("%+v %v", got, err)
	}
	if b, err := s.PDF(t.Context(), id, "en"); err != nil || string(b) != "c" {
		t.Errorf("%q %v", b, err)
	}
	// numer KSeF wpisany w trakcie tworzenia PDF: plik ze starymi danymi nie może się zapisać
	if err := s.SetKsef(t.Context(), got, Ksef{Number: "5265877635-20261229-0100001AF629-43"}); err != nil {
		t.Fatal(err)
	}
	if err := s.SavePDFs(t.Context(), v, nil, files); !errors.Is(err, ErrChanged) {
		t.Errorf("oczekiwano ErrChanged: %v", err)
	}
	if _, err := s.PDF(t.Context(), id, "en"); !errors.Is(err, ErrNotFound) {
		t.Errorf("stare PDF-y powinny zniknąć: %v", err)
	}
}

func TestKsefBelongsToOneVersion(t *testing.T) {
	const number = "5265877635-20261229-0100001AF629-43"
	for name, change := range map[string]func(s *Store, v Invoice) error{
		"nowa treść": func(s *Store, v Invoice) error {
			edited := issued(v.Number)
			edited.ID, edited.XML = v.ID, []byte("<y/>")
			_, err := s.SaveInvoice(t.Context(), edited)
			return err
		},
		"powrót do wersji roboczej": func(s *Store, v Invoice) error {
			_, err := s.SaveInvoice(t.Context(), Invoice{Summary: Summary{ID: v.ID, Status: Draft}, Data: v.Data})
			return err
		},
		"numer i UPO z innej karty": func(s *Store, v Invoice) error {
			return s.SetKsef(t.Context(), v, Ksef{Number: number, UPO: []byte("<upo/>")})
		},
		"plik z innej karty": func(s *Store, v Invoice) error {
			return s.SetKsef(t.Context(), v, Ksef{Number: number, XML: []byte("<z/>")})
		},
		"usunięcie": func(s *Store, v Invoice) error { return s.DeleteInvoice(t.Context(), v.ID) },
	} {
		t.Run(name, func(t *testing.T) {
			s := open(t)
			id, err := s.SaveInvoice(t.Context(), issued("1/12/2026"))
			if err != nil {
				t.Fatal(err)
			}
			read, err := s.Invoice(t.Context(), id)
			if err != nil {
				t.Fatal(err)
			}
			if err := change(s, read); err != nil {
				t.Fatal(err)
			}
			before, _ := s.Invoice(t.Context(), id)
			if err := s.SetKsef(t.Context(), read, Ksef{Number: number}); !errors.Is(err, ErrChanged) {
				t.Errorf("oczekiwano ErrChanged: %v", err)
			}
			after, _ := s.Invoice(t.Context(), id)
			if after.KsefNumber != before.KsefNumber || !bytes.Equal(after.XML, before.XML) || !bytes.Equal(after.UPO, before.UPO) || !bytes.Equal(after.KsefXML, before.KsefXML) {
				t.Errorf("faktura się zmieniła: %+v", after.Summary)
			}
		})
	}
}

// Kurs dopisywany przy otwarciu strony nie może trafić do faktury, którą ktoś właśnie zmienił.
func TestSaveRate(t *testing.T) {
	s := open(t)
	in := issued("1/12/2026")
	in.Rate = nil
	id, err := s.SaveInvoice(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	read, err := s.Invoice(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SaveRate(t.Context(), read, Rate{Rate: "4.4", Provisional: true}); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveRate(t.Context(), read, Rate{Rate: "4.5"}); !errors.Is(err, ErrChanged) {
		t.Errorf("kurs zmieniony od odczytu: %v", err)
	}
	if read, err = s.Invoice(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveRate(t.Context(), read, Rate{Rate: "4.5"}); err != nil {
		t.Errorf("zastąpienie kursu tymczasowego: %v", err)
	}
	read.Rate, read.XML = &Rate{Rate: "4.5"}, []byte("<stary/>")
	if err := s.SaveRate(t.Context(), read, Rate{Rate: "4.6"}); !errors.Is(err, ErrChanged) {
		t.Errorf("inny XML: %v", err)
	}
}

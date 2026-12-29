// Package backup tworzy kopie zapasowe w plikach ZIP i przywraca z nich dane.
//
// Kopia zawiera spójny zrzut bazy (app.db), czytelne kopie plików faktur i manifest z sumami kontrolnymi.
// Przywracany jest tylko zrzut bazy: pliki faktur są w niej zapisane.
package backup

import (
	"archive/zip"
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sync"
	"time"

	"github.com/k0wal45/fakturownik/internal/db"
	"github.com/k0wal45/fakturownik/internal/fa3"
	"github.com/k0wal45/fakturownik/internal/msg"
)

const (
	appName      = "fakturownik"
	format       = 1
	manifestName = "manifest.json"
	dbName       = "app.db"
	tempPrefix   = "tmp-"
	stamp        = "2006-01-02-150405"
)

// Rodzaje kopii trzymanych na serwerze.
const (
	Auto          = "auto"
	BeforeRestore = "przed-przywroceniem"
)

var fileName = regexp.MustCompile(`^fakturownik-(` + Auto + `|` + BeforeRestore + `)-(\d{4}-\d\d-\d\d-\d{6})\.zip$`)

// Error to błąd, który wolno pokazać użytkownikowi.
type Error struct {
	Code string
	Text msg.Text
}

func (e *Error) Error() string { return e.Code + ": " + e.Text.PL }

// ErrBusy: druga kopia albo przywracanie w tym samym czasie.
var ErrBusy = &Error{"backup_busy", msg.T("Trwa już tworzenie kopii albo przywracanie. Spróbuj za chwilę.",
	"A backup or restore is already in progress. Try again in a moment.")}

type Counts struct {
	Invoices    int `json:"invoices"` // razem z wersjami roboczymi
	Costs       int `json:"costs"`
	Contractors int `json:"contractors"`
}

type Manifest struct {
	App           string    `json:"app"`
	Format        int       `json:"format"`
	AppVersion    string    `json:"appVersion"`
	SchemaVersion int       `json:"schemaVersion"`
	CreatedAt     time.Time `json:"createdAt"`
	KsefEnv       string    `json:"ksefEnv"`
	Counts        Counts    `json:"counts"`
	Files         []File    `json:"files"`
}

type File struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// Stored to kopia na serwerze.
type Stored struct {
	Name      string    `json:"name"`
	Kind      string    `json:"kind"`
	Size      int64     `json:"size"`
	CreatedAt time.Time `json:"createdAt"`
}

type Config struct {
	DB         *sql.DB
	Dir        string // katalog kopii i plików tymczasowych
	Keep       int    // ile kopii każdego rodzaju zostawiać; 0 = bez kopii dziennych i bez kasowania
	AppVersion string
	KsefEnv    string
	Now        func() time.Time // nil = time.Now
}

type Service struct {
	Config
	zone *time.Location

	mu      sync.Mutex // jedna operacja naraz
	pending *pending   // sprawdzona kopia, która czeka na potwierdzenie
}

// New usuwa też pliki tymczasowe po przerwanym działaniu.
func New(cfg Config) (*Service, error) {
	zone, err := time.LoadLocation("Europe/Warsaw")
	if err != nil {
		return nil, err
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	left, err := filepath.Glob(filepath.Join(cfg.Dir, tempPrefix+"*"))
	if err != nil {
		return nil, err
	}
	for _, path := range left {
		remove(path)
	}
	return &Service{Config: cfg, zone: zone}, nil
}

// Download tworzy nową kopię w pliku tymczasowym. Po wysłaniu trzeba wywołać done.
func (s *Service) Download(ctx context.Context) (name string, f *os.File, done func(), err error) {
	if !s.mu.TryLock() {
		return "", nil, nil, ErrBusy
	}
	defer s.mu.Unlock()
	path, err := s.build(ctx)
	if err != nil {
		return "", nil, nil, err
	}
	if f, err = os.Open(path); err != nil { //nolint:gosec // własny plik tymczasowy
		remove(path)
		return "", nil, nil, err
	}
	name = "fakturownik-backup-" + s.Now().In(s.zone).Format("2006-01-02-1504") + ".zip"
	return name, f, func() { _ = f.Close(); remove(path) }, nil
}

// Daily robi jedną kopię dziennie, dopóki ctx nie zostanie zakończony.
func (s *Service) Daily(ctx context.Context) {
	if s.Keep == 0 {
		return
	}
	for {
		if err := s.today(ctx); err != nil && ctx.Err() == nil {
			log.Printf("kopia dzienna: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Hour):
		}
	}
}

// today tworzy dzisiejszą kopię, jeśli jeszcze jej nie ma.
func (s *Service) today(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	list, err := s.List()
	if err != nil {
		return err
	}
	today := s.Now().In(s.zone).Format(time.DateOnly)
	if slices.ContainsFunc(list, func(b Stored) bool { return b.Kind == Auto && b.CreatedAt.Format(time.DateOnly) == today }) {
		return nil
	}
	_, err = s.store(ctx, Auto)
	return err
}

// store zapisuje kopię na serwerze i usuwa najstarsze tego samego rodzaju.
func (s *Service) store(ctx context.Context, kind string) (string, error) {
	path, err := s.build(ctx)
	if err != nil {
		return "", err
	}
	name := s.freeName(kind)
	if err := os.Rename(path, filepath.Join(s.Dir, name)); err != nil {
		remove(path)
		return "", err
	}
	if s.Keep == 0 {
		return name, nil
	}
	list, err := s.List()
	if err != nil {
		return "", err
	}
	kept := 0
	for _, b := range list {
		if b.Kind != kind {
			continue
		}
		if kept++; kept > s.Keep {
			remove(filepath.Join(s.Dir, b.Name))
		}
	}
	return name, nil
}

// freeName bierze następną wolną sekundę, żeby nigdy nie nadpisać istniejącej kopii.
func (s *Service) freeName(kind string) string {
	for at := s.Now().In(s.zone); ; at = at.Add(time.Second) {
		name := "fakturownik-" + kind + "-" + at.Format(stamp) + ".zip"
		if _, err := os.Lstat(filepath.Join(s.Dir, name)); err != nil {
			return name
		}
	}
}

// List zwraca kopie na serwerze od najnowszej.
func (s *Service) List() ([]Stored, error) {
	out := []Stored{}
	entries, err := os.ReadDir(s.Dir)
	if errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		m := fileName.FindStringSubmatch(e.Name())
		if m == nil || !e.Type().IsRegular() {
			continue
		}
		created, err := time.ParseInLocation(stamp, m[2], s.zone)
		if err != nil {
			continue
		}
		info, err := e.Info()
		if err != nil {
			return nil, err
		}
		out = append(out, Stored{Name: e.Name(), Kind: m[1], Size: info.Size(), CreatedAt: created})
	}
	slices.SortFunc(out, func(a, b Stored) int {
		return cmp.Or(b.CreatedAt.Compare(a.CreatedAt), cmp.Compare(a.Name, b.Name))
	})
	return out, nil
}

// Open otwiera kopię z listy. Inne nazwy, także ze ścieżką, dają os.ErrNotExist.
func (s *Service) Open(name string) (*os.File, error) {
	if !fileName.MatchString(name) {
		return nil, os.ErrNotExist
	}
	return os.OpenInRoot(s.Dir, name)
}

// Counts liczy bieżące dane.
func (s *Service) Counts(ctx context.Context) (Counts, error) { return count(ctx, s.DB) }

func count(ctx context.Context, conn *sql.DB) (c Counts, err error) {
	err = conn.QueryRowContext(ctx, `SELECT (SELECT COUNT(*) FROM invoices), (SELECT COUNT(*) FROM costs), (SELECT COUNT(*) FROM contractors)`).
		Scan(&c.Invoices, &c.Costs, &c.Contractors)
	return c, err
}

// build tworzy ZIP w pliku tymczasowym. Katalog kopii leży w wolumenie, a /tmp w kontenerze zajmuje pamięć RAM.
func (s *Service) build(ctx context.Context) (path string, err error) {
	snapshot, err := s.temp()
	if err != nil {
		return "", err
	}
	defer func() { remove(snapshot.Name()) }()
	if err := snapshot.Close(); err != nil {
		return "", err
	}
	if _, err := s.DB.ExecContext(ctx, `VACUUM INTO ?`, snapshot.Name()); err != nil {
		return "", fmt.Errorf("zrzut bazy: %w", err)
	}

	out, err := s.temp()
	if err != nil {
		return "", err
	}
	defer func() {
		err = errors.Join(err, out.Close())
		if err != nil {
			remove(out.Name())
		}
	}()
	if err := s.write(ctx, out, snapshot.Name()); err != nil {
		return "", err
	}
	return out.Name(), out.Sync()
}

func (s *Service) write(ctx context.Context, out io.Writer, snapshot string) error {
	m := Manifest{App: appName, Format: format, AppVersion: s.AppVersion, SchemaVersion: db.Version, CreatedAt: s.Now().In(s.zone).Truncate(time.Second), KsefEnv: s.KsefEnv}
	z := zip.NewWriter(out)
	add := func(name string, method uint16, content io.Reader) error {
		w, err := z.CreateHeader(&zip.FileHeader{Name: name, Method: method, Modified: m.CreatedAt})
		if err != nil {
			return err
		}
		sum := sha256.New()
		size, err := io.Copy(io.MultiWriter(w, sum), content)
		m.Files = append(m.Files, File{Name: name, Size: size, SHA256: hexSum(sum)})
		return err
	}
	if err := addInvoices(ctx, snapshot, &m, add); err != nil {
		return err
	}
	f, err := os.Open(snapshot) //nolint:gosec // własny plik tymczasowy
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	if err := add(dbName, zip.Deflate, f); err != nil {
		return err
	}
	w, err := z.CreateHeader(&zip.FileHeader{Name: manifestName, Method: zip.Deflate, Modified: m.CreatedAt})
	if err != nil {
		return err
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(m); err != nil {
		return err
	}
	return z.Close()
}

// addInvoices kasuje ze zrzutu sesje logowania i dodaje do kopii pliki faktur.
func addInvoices(ctx context.Context, snapshot string, m *Manifest, add func(string, uint16, io.Reader) error) (err error) {
	conn, err := db.OpenCopy(snapshot)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, conn.Close()) }()
	if _, err := conn.ExecContext(ctx, `DELETE FROM sessions`); err != nil {
		return err
	}
	if m.Counts, err = count(ctx, conn); err != nil {
		return err
	}
	// bez ORDER BY: sortowanie trzymałoby wszystkie pliki w pamięci
	rows, err := conn.QueryContext(ctx, `
		SELECT id, number, 'faktura.xml', xml FROM invoices WHERE xml IS NOT NULL
		UNION ALL SELECT id, number, 'z-KSeF.xml', ksef_xml FROM invoices WHERE ksef_xml IS NOT NULL
		UNION ALL SELECT id, number, 'UPO.xml', upo FROM invoices WHERE upo IS NOT NULL
		UNION ALL SELECT i.id, i.number, f.lang || '.pdf', f.content FROM invoice_files f JOIN invoices i ON i.id = f.invoice_id`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var number, name string
		var content sql.RawBytes
		if err := rows.Scan(&id, &number, &name, &content); err != nil {
			return err
		}
		method := zip.Deflate
		if filepath.Ext(name) == ".pdf" {
			method = zip.Store // PDF jest już skompresowany
		}
		if err := add(fmt.Sprintf("faktury/%04d_%s/%s", id, fa3.SafeName(number), name), method, bytes.NewReader(content)); err != nil {
			return err
		}
	}
	return rows.Err()
}

func (s *Service) temp() (*os.File, error) {
	// kopie zawierają dane kontrahentów, więc katalog i pliki są tylko dla właściciela
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return nil, fmt.Errorf("katalog kopii: %w", err)
	}
	return os.CreateTemp(s.Dir, tempPrefix+"*")
}

func remove(path string) {
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Printf("usuwanie pliku: %v", err)
	}
}

func hexSum(h hash.Hash) string { return hex.EncodeToString(h.Sum(nil)) }

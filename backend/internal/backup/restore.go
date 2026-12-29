package backup

import (
	"archive/zip"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"io"
	"log"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/k0wal45/fakturownik/internal/db"
	"github.com/k0wal45/fakturownik/internal/msg"
)

const (
	// MaxUpload to największy plik ZIP, jaki przyjmujemy.
	MaxUpload = 200 << 20

	// ochrona przed „bombą ZIP”
	maxUnpacked = 1 << 30
	maxEntries  = 100_000
	maxManifest = 32 << 20

	pendingFor = 15 * time.Minute
)

var (
	errExpired = &Error{"backup_expired", msg.T("Sprawdzona kopia już wygasła. Wybierz plik jeszcze raz.",
		"The checked backup has expired. Choose the file again.")}
	errNotZIP      = invalid("To nie jest plik ZIP albo jest uszkodzony.", "This is not a ZIP file or it is damaged.")
	errNotOurs     = invalid("To nie jest kopia zapasowa tej aplikacji: brakuje poprawnego pliku manifest.json.", "This is not a backup of this app: a valid manifest.json is missing.")
	errTooBig      = invalid("Plik po rozpakowaniu jest za duży.", "The unpacked file is too large.")
	errBadDatabase = invalid("Baza danych w kopii jest uszkodzona albo ma nieznaną budowę.", "The database in the backup is damaged or has an unknown structure.")
)

func invalid(pl, en string) *Error { return &Error{"backup_invalid", msg.T(pl, en)} }

// Preview opisuje sprawdzoną kopię przed przywróceniem.
type Preview struct {
	Token         string    `json:"token"`
	CreatedAt     time.Time `json:"createdAt"`
	AppVersion    string    `json:"appVersion"`
	SchemaVersion int       `json:"schemaVersion"`
	KsefEnv       string    `json:"ksefEnv"`
	OtherKsefEnv  bool      `json:"otherKsefEnv"` // kopia z innego środowiska KSeF niż serwer
	Counts        Counts    `json:"counts"`
	Current       Counts    `json:"current"` // dane, które zostaną zastąpione
}

type pending struct {
	token, path string // path: sprawdzona baza w bieżącej wersji schematu
	created     time.Time
	timer       *time.Timer
}

// Inspect sprawdza plik ZIP i zostawia jego bazę do potwierdzenia przez Restore. Niczego jeszcze nie zmienia.
func (s *Service) Inspect(ctx context.Context, body io.Reader) (p Preview, err error) {
	upload, err := s.temp()
	if err != nil {
		return p, err
	}
	defer remove(upload.Name())
	_, err = io.Copy(upload, body)
	if err := errors.Join(err, upload.Close()); err != nil {
		return p, err
	}
	// dopiero teraz: zerwane w połowie wysyłanie nie może blokować innych kopii
	s.mu.Lock()
	defer s.mu.Unlock()
	s.forget()

	database, err := s.temp()
	if err != nil {
		return p, err
	}
	defer func() {
		if err != nil {
			remove(database.Name())
		}
	}()
	m, err := unpack(upload.Name(), database)
	if err := errors.Join(err, database.Close()); err != nil {
		return p, err
	}
	p = Preview{Token: rand.Text(), CreatedAt: m.CreatedAt, AppVersion: m.AppVersion, SchemaVersion: m.SchemaVersion, KsefEnv: m.KsefEnv, OtherKsefEnv: m.KsefEnv != s.KsefEnv}
	if p.Counts, err = checkDatabase(ctx, database.Name(), m.SchemaVersion); err != nil {
		return p, err
	}
	if p.Current, err = s.Counts(ctx); err != nil {
		return p, err
	}
	s.pending = &pending{token: p.Token, path: database.Name(), created: m.CreatedAt}
	s.pending.timer = time.AfterFunc(pendingFor, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.pending != nil && s.pending.token == p.Token {
			s.forget()
		}
	})
	return p, nil
}

func (s *Service) forget() {
	if s.pending != nil {
		s.pending.timer.Stop()
		remove(s.pending.path)
		s.pending = nil
	}
}

// Restore zastępuje dane danymi ze sprawdzonej kopii. Najpierw zapisuje na serwerze kopię
// obecnych danych i zwraca jej nazwę. Sesje logowania zostają.
func (s *Service) Restore(ctx context.Context, token string) (saved string, err error) {
	if !s.mu.TryLock() {
		return "", ErrBusy
	}
	defer s.mu.Unlock()
	if s.pending == nil || s.pending.token != token {
		return "", errExpired
	}
	if saved, err = s.store(ctx, BeforeRestore); err != nil {
		return "", err
	}
	if err := s.replace(ctx, s.pending.path); err != nil {
		return "", err
	}
	log.Printf("przywrócono dane z kopii z %s, poprzednie dane: %s", s.pending.created.Format(time.RFC3339), saved)
	s.forget()
	return saved, nil
}

// replace kopiuje wszystkie tabele w jednej transakcji: przy błędzie zostają stare dane.
func (s *Service) replace(ctx context.Context, path string) (err error) {
	conn, err := s.DB.Conn(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	if _, err := conn.ExecContext(ctx, `ATTACH DATABASE ? AS copy`, path); err != nil {
		return err
	}
	defer func() {
		if _, failed := conn.ExecContext(context.WithoutCancel(ctx), `DETACH DATABASE copy`); failed != nil {
			log.Printf("odłączanie kopii: %v", failed)
			conn.Raw(func(any) error { return driver.ErrBadConn }) //nolint:errcheck // zamyka połączenie z podłączoną kopią
		}
	}()
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	tables, err := dataTables(ctx, tx)
	if err != nil {
		return err
	}
	steps := []string{`PRAGMA defer_foreign_keys = ON`}
	for _, t := range tables {
		steps = append(steps, `DELETE FROM main."`+t+`"`)
	}
	for _, t := range tables {
		steps = append(steps, `INSERT INTO main."`+t+`" SELECT * FROM copy."`+t+`"`)
	}
	// liczniki AUTOINCREMENT: numery usuniętych wierszy nie wracają do użycia
	steps = append(steps, `DELETE FROM main.sqlite_sequence`, `INSERT INTO main.sqlite_sequence SELECT * FROM copy.sqlite_sequence`)
	for _, q := range steps {
		if _, err := tx.ExecContext(ctx, q); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// dataTables zwraca tabele z danymi użytkownika, czyli wszystkie oprócz sesji i wersji schematu.
func dataTables(ctx context.Context, tx *sql.Tx) (out []string, err error) {
	rows, err := tx.QueryContext(ctx, `SELECT name FROM main.sqlite_schema WHERE type = 'table'
		AND name NOT LIKE 'sqlite\_%' ESCAPE '\' AND name NOT IN ('sessions', 'schema_migrations')`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out = append(out, name)
	}
	return out, rows.Err()
}

// unpack sprawdza cały ZIP i zapisuje z niego tylko bazę, zawsze do podanego pliku.
// Nazwy z archiwum nigdy nie stają się ścieżkami na dysku.
func unpack(path string, database io.Writer) (m Manifest, err error) {
	z, err := zip.OpenReader(path)
	if err != nil {
		return m, errNotZIP
	}
	defer func() { _ = z.Close() }()
	if len(z.File) > maxEntries {
		return m, errTooBig
	}
	entries := map[string]*zip.File{}
	var total uint64
	for _, f := range z.File {
		if strings.HasSuffix(f.Name, "/") && f.UncompressedSize64 == 0 {
			continue // sam katalog
		}
		if !filepath.IsLocal(f.Name) || strings.ContainsAny(f.Name, `\:`) {
			return m, invalid("Kopia zawiera plik o niedozwolonej nazwie.", "The backup contains a file with a forbidden name.")
		}
		if entries[f.Name] != nil {
			return m, errNotOurs
		}
		entries[f.Name] = f
		if f.UncompressedSize64 > maxUnpacked {
			return m, errTooBig
		}
		if total += f.UncompressedSize64; total > maxUnpacked {
			return m, errTooBig
		}
	}
	if m, err = readManifest(entries[manifestName]); err != nil {
		return m, err
	}
	delete(entries, manifestName)
	hasDatabase := false
	for _, want := range m.Files {
		f := entries[want.Name]
		if f == nil {
			return m, invalid("W kopii brakuje pliku "+want.Name+".", "The backup is missing the file "+want.Name+".")
		}
		delete(entries, want.Name)
		target := io.Discard
		if want.Name == dbName {
			target, hasDatabase = database, true
		}
		if err := verify(f, want, target); err != nil {
			return m, err
		}
	}
	if len(entries) > 0 || !hasDatabase {
		return m, invalid("Zawartość kopii nie zgadza się z manifestem.", "The backup contents do not match the manifest.")
	}
	return m, nil
}

func readManifest(f *zip.File) (m Manifest, err error) {
	if f == nil || f.UncompressedSize64 > maxManifest {
		return m, errNotOurs
	}
	r, err := f.Open()
	if err != nil {
		return m, errNotZIP
	}
	defer r.Close()
	if err := json.NewDecoder(io.LimitReader(r, maxManifest)).Decode(&m); err != nil || m.App != appName || m.Format < 1 || m.SchemaVersion < 1 {
		return m, errNotOurs
	}
	if m.Format > format || m.SchemaVersion > db.Version {
		return m, &Error{"backup_too_new", msg.Tf(
			"Kopia pochodzi z nowszej wersji aplikacji (%s). Najpierw zaktualizuj aplikację.",
			"The backup was made by a newer version of the app (%s). Update the app first.", m.AppVersion)}
	}
	return m, nil
}

func verify(f *zip.File, want File, target io.Writer) error {
	damaged := invalid("Plik "+want.Name+" w kopii jest uszkodzony: suma kontrolna się nie zgadza.",
		"The file "+want.Name+" in the backup is damaged: its checksum does not match.")
	r, err := f.Open()
	if err != nil {
		return damaged
	}
	defer r.Close()
	sum := sha256.New()
	// limit: nagłówek może podawać mniejszy rozmiar niż prawdziwy
	source := &reader{r: io.LimitReader(r, want.Size+1)}
	size, err := io.Copy(io.MultiWriter(target, sum), source)
	if err != nil && source.err == nil {
		return err // błąd zapisu na dysk, a nie uszkodzony plik
	}
	if err != nil || size != want.Size || hexSum(sum) != want.SHA256 {
		return damaged
	}
	return nil
}

// reader zapamiętuje błąd odczytu, żeby odróżnić go od błędu zapisu.
type reader struct {
	r   io.Reader
	err error
}

func (r *reader) Read(p []byte) (int, error) {
	n, err := r.r.Read(p)
	if err != nil && !errors.Is(err, io.EOF) {
		r.err = err
	}
	return n, err
}

// checkDatabase sprawdza bazę z kopii i doprowadza ją do bieżącej wersji schematu.
func checkDatabase(ctx context.Context, path string, version int) (c Counts, err error) {
	conn, err := db.OpenCopy(path)
	if err != nil {
		return c, err
	}
	defer func() { err = errors.Join(err, conn.Close()) }()
	bad := func(err error) (Counts, error) {
		if ctx.Err() != nil {
			return c, ctx.Err()
		}
		log.Printf("baza w kopii: %v", err)
		return c, errBadDatabase
	}
	var found int
	var state string
	if err := conn.QueryRowContext(ctx, `PRAGMA integrity_check(1)`).Scan(&state); err != nil || state != "ok" {
		return bad(errors.Join(err, errors.New(state)))
	}
	if err := conn.QueryRowContext(ctx, `SELECT MAX(version) FROM schema_migrations`).Scan(&found); err != nil {
		return bad(err)
	}
	if found != version {
		return bad(errors.New("inna wersja schematu niż w manifeście"))
	}
	if err := db.Migrate(ctx, conn); err != nil {
		return bad(err)
	}
	// dokładnie taki sam schemat: bez dodatkowych wyzwalaczy, widoków i zmienionych tabel
	schema, err := db.Schema(ctx, conn)
	if err != nil {
		return bad(err)
	}
	expected, err := db.CurrentSchema(ctx)
	if err != nil {
		return c, err
	}
	if !slices.Equal(schema, expected) {
		return bad(errors.New("inny schemat"))
	}
	var broken int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM pragma_foreign_key_check`).Scan(&broken); err != nil || broken > 0 {
		return bad(errors.Join(err, errors.New("błędne powiązania tabel")))
	}
	if c, err = count(ctx, conn); err != nil {
		return bad(err)
	}
	return c, nil
}

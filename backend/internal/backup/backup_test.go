package backup

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/k0wal45/fakturownik/internal/db"
)

type env struct {
	*Service
	t   *testing.T
	now time.Time
}

func newEnv(t *testing.T) *env {
	t.Helper()
	conn, err := db.Open(t.Context(), filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	e := &env{t: t, now: time.Date(2026, 12, 29, 3, 4, 5, 0, time.UTC)} // 4:04:05 w Polsce
	e.Service, err = New(Config{DB: conn, Dir: filepath.Join(t.TempDir(), "kopie"), Keep: 2, AppVersion: "0.2.0", KsefEnv: "test", Now: func() time.Time { return e.now }})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func (e *env) exec(q string, args ...any) {
	e.t.Helper()
	if _, err := e.DB.ExecContext(e.t.Context(), q, args...); err != nil {
		e.t.Fatalf("%s: %v", q, err)
	}
}

func (e *env) fill() {
	e.t.Helper()
	e.exec(`INSERT INTO seller VALUES (1, '{"name":"Testowa Firma"}')`)
	e.exec(`INSERT INTO contractors(ident, name, data) VALUES ('EU:CZ1', 'Example s.r.o.', '{}'), (NULL, 'Bez numeru', '{}')`)
	e.exec(`INSERT INTO costs(date, description, category, amount_grosze) VALUES ('2026-12-01', 'Papier „A4”', 'Biuro', 1234), ('2026-12-02', 'x', 'Inne', 1)`)
	e.exec(`DELETE FROM costs WHERE description = 'x'`) // numer 2 jest zużyty
	e.exec(`INSERT INTO invoices(status, outside_ksef, seller_nip, number, issue_date, buyer_name, currency, gross, data, xml, ksef_number, ksef_xml, upo, created_at, updated_at)
		VALUES ('PDF_GENERATED', 0, '1', '1/12/2026', '2026-12-15', 'B', 'EUR', '1920.00', '{}', ?, 'nr-ksef', ?, ?, 'c', 'u')`,
		[]byte("<Faktura>\r\nżółć</Faktura>\n"), []byte("<Faktura/>"), []byte("<UPO/>"))
	e.exec(`INSERT INTO invoices(status, outside_ksef, seller_nip, number, issue_date, buyer_name, currency, gross, data, created_at, updated_at)
		VALUES ('DRAFT', 0, '1', '', '', '', 'PLN', '', '{}', 'c', 'u')`)
	e.exec(`INSERT INTO invoice_files VALUES (1, 'en-pl', ?, 'c')`, []byte("%PDF-1.4\x00\x01\xff"))
	e.exec(`INSERT INTO sessions VALUES ('skrot-sesji-przed-kopia', 1)`)
}

// dump zwraca całą zawartość bazy oprócz sesji.
func (e *env) dump() string {
	e.t.Helper()
	var out strings.Builder
	for _, table := range []string{"seller", "contractors", "costs", "invoices", "invoice_files", "sqlite_sequence"} {
		e.dumpTable(&out, table)
	}
	return out.String()
}

func (e *env) dumpTable(out io.Writer, table string) {
	e.t.Helper()
	rows, err := e.DB.QueryContext(e.t.Context(), `SELECT * FROM `+table+` ORDER BY 1, 2`)
	if err != nil {
		e.t.Fatal(err)
	}
	defer rows.Close()
	cols, _ := rows.Columns()
	for rows.Next() {
		values := make([]any, len(cols))
		for i := range values {
			values[i] = new(any)
		}
		if err := rows.Scan(values...); err != nil {
			e.t.Fatal(err)
		}
		fmt.Fprint(out, table)
		for i, v := range values {
			fmt.Fprintf(out, " %s=%#v", cols[i], *v.(*any))
		}
		fmt.Fprintln(out)
	}
	if err := rows.Err(); err != nil {
		e.t.Fatal(err)
	}
}

func (e *env) download() []byte {
	e.t.Helper()
	name, f, done, err := e.Download(e.t.Context())
	if err != nil {
		e.t.Fatal(err)
	}
	defer done()
	if name != "fakturownik-backup-2026-12-29-0404.zip" {
		e.t.Errorf("nazwa pliku: %s", name)
	}
	data, err := io.ReadAll(f)
	if err != nil {
		e.t.Fatal(err)
	}
	return data
}

// files zwraca nazwy plików w katalogu kopii.
func (e *env) files() (out []string) {
	entries, _ := os.ReadDir(e.Dir)
	for _, f := range entries {
		out = append(out, f.Name())
	}
	return out
}

func unzip(t *testing.T, data []byte) (names []string, files map[string][]byte) {
	t.Helper()
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	files = map[string][]byte{}
	for _, f := range z.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		if files[f.Name], err = io.ReadAll(r); err != nil {
			t.Fatal(err)
		}
		names = append(names, f.Name)
	}
	return names, files
}

func pack(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for name, data := range files {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write(data)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// signed pakuje pliki z poprawnym manifestem; change może go jeszcze zmienić.
func signed(t *testing.T, files map[string][]byte, change func(*Manifest)) []byte {
	t.Helper()
	m := Manifest{App: appName, Format: format, AppVersion: "9.9", SchemaVersion: db.Version, KsefEnv: "prod"}
	for name, data := range files {
		if name != manifestName {
			sum := sha256.Sum256(data)
			m.Files = append(m.Files, File{name, int64(len(data)), hex.EncodeToString(sum[:])})
		}
	}
	if change != nil {
		change(&m)
	}
	files[manifestName], _ = json.Marshal(m)
	return pack(t, files)
}

// alter zmienia bazę zapisaną w pliku i zwraca nową zawartość.
func alter(t *testing.T, data []byte, statements ...string) []byte {
	t.Helper()
	path := filepath.Join(t.TempDir(), "x.db")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	conn, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path))
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range statements {
		if _, err := conn.ExecContext(t.Context(), q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	if data, err = os.ReadFile(path); err != nil {
		t.Fatal(err)
	}
	return data
}

func (e *env) inspect(data []byte) (Preview, error) {
	return e.Inspect(e.t.Context(), bytes.NewReader(data))
}

func TestContents(t *testing.T) {
	e := newEnv(t)
	e.fill()
	names, files := unzip(t, e.download())
	want := []string{"faktury/0001_1-12-2026/faktura.xml", "faktury/0001_1-12-2026/z-KSeF.xml", "faktury/0001_1-12-2026/UPO.xml", "faktury/0001_1-12-2026/en-pl.pdf", "app.db", "manifest.json"}
	if !slices.Equal(names, want) {
		t.Fatalf("%q", names)
	}
	if got := string(files[names[0]]); got != "<Faktura>\r\nżółć</Faktura>\n" {
		t.Errorf("XML musi zostać bajt w bajt: %q", got)
	}
	var m Manifest
	if err := json.Unmarshal(files["manifest.json"], &m); err != nil {
		t.Fatal(err)
	}
	if m.AppVersion != "0.2.0" || m.SchemaVersion != db.Version || m.KsefEnv != "test" || m.Counts != (Counts{2, 1, 2}) || len(m.Files) != 5 || m.CreatedAt.Format(time.RFC3339) != "2026-12-29T04:04:05+01:00" {
		t.Errorf("%+v", m)
	}
	for _, f := range m.Files {
		sum := sha256.Sum256(files[f.Name])
		if f.SHA256 != hex.EncodeToString(sum[:]) || f.Size != int64(len(files[f.Name])) {
			t.Errorf("suma kontrolna %s", f.Name)
		}
	}
	if bytes.Contains(files["app.db"], []byte("skrot-sesji")) {
		t.Error("kopia nie może zawierać sesji logowania")
	}
	if left := e.files(); len(left) != 0 {
		t.Errorf("zostały pliki: %q", left)
	}
}

func TestRestore(t *testing.T) {
	e := newEnv(t)
	e.fill()
	before, data := e.dump(), e.download()

	e.exec(`DELETE FROM invoices`)
	e.exec(`DELETE FROM contractors WHERE id = 1`)
	e.exec(`UPDATE costs SET amount_grosze = 5`)
	e.exec(`INSERT INTO costs(date, description, category, amount_grosze) VALUES ('2026-12-03', 'nowy', 'Inne', 7)`)
	e.exec(`DELETE FROM sessions`)
	e.exec(`INSERT INTO sessions VALUES ('biezaca-sesja', 2)`)
	changed := e.dump()

	p, err := e.inspect(data)
	if err != nil {
		t.Fatal(err)
	}
	if p.Counts != (Counts{2, 1, 2}) || p.Current != (Counts{0, 2, 1}) || p.OtherKsefEnv || p.AppVersion != "0.2.0" {
		t.Errorf("%+v", p)
	}
	if e.dump() != changed {
		t.Fatal("samo sprawdzenie nie może zmieniać danych")
	}
	if _, err := e.Restore(t.Context(), "zly-token"); !errors.Is(err, errExpired) {
		t.Fatalf("zły token: %v", err)
	}
	saved, err := e.Restore(t.Context(), p.Token)
	if err != nil {
		t.Fatal(err)
	}
	if got := e.dump(); got != before {
		t.Errorf("dane po przywróceniu:\n%s\noczekiwano:\n%s", got, before)
	}
	var session string
	if e.DB.QueryRowContext(t.Context(), `SELECT group_concat(token_hash) FROM sessions`).Scan(&session); session != "biezaca-sesja" {
		t.Errorf("sesje: %q", session)
	}
	if _, err := e.Restore(t.Context(), p.Token); !errors.Is(err, errExpired) {
		t.Errorf("token działa tylko raz: %v", err)
	}

	// kopia sprzed przywrócenia pozwala wrócić
	if left := e.files(); !slices.Equal(left, []string{saved}) || saved != "fakturownik-przed-przywroceniem-2026-12-29-040405.zip" {
		t.Fatalf("pliki na serwerze: %q", left)
	}
	f, err := e.Open(saved)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if p, err = e.Inspect(t.Context(), f); err != nil {
		t.Fatal(err)
	}
	second, err := e.Restore(t.Context(), p.Token)
	if err != nil {
		t.Fatal(err)
	}
	if left := e.files(); !slices.Equal(left, []string{saved, second}) || second != "fakturownik-przed-przywroceniem-2026-12-29-040406.zip" {
		t.Errorf("kopia z tej samej sekundy nie może nadpisać poprzedniej: %q", left)
	}
	if e.dump() != changed {
		t.Error("powrót do danych sprzed przywrócenia")
	}
}

// Kopia ze starszego programu dostaje brakujące migracje.
func TestRestoreOlderSchema(t *testing.T) {
	e := newEnv(t)
	e.fill()
	_, files := unzip(t, e.download())
	old := alter(t, files[dbName], `DROP TABLE invoice_files`, `DROP TABLE invoices`, `DROP TABLE contractors`, `DROP TABLE seller`, `DELETE FROM schema_migrations WHERE version > 1`)
	p, err := e.inspect(signed(t, map[string][]byte{dbName: old}, func(m *Manifest) { m.SchemaVersion = 1 }))
	if err != nil {
		t.Fatal(err)
	}
	if !p.OtherKsefEnv || p.SchemaVersion != 1 || p.Counts != (Counts{0, 1, 0}) {
		t.Errorf("%+v", p)
	}
	if _, err := e.Restore(t.Context(), p.Token); err != nil {
		t.Fatal(err)
	}
	if c, err := e.Counts(t.Context()); err != nil || c != (Counts{0, 1, 0}) {
		t.Errorf("%+v %v", c, err)
	}
	e.exec(`INSERT INTO contractors(name, data) VALUES ('działa', '{}')`)
}

func TestInspectRejects(t *testing.T) {
	e := newEnv(t)
	e.fill()
	before, good := e.dump(), e.download()
	_, files := unzip(t, good)
	with := func(change func(map[string][]byte)) map[string][]byte {
		out := map[string][]byte{}
		for name, data := range files {
			out[name] = data
		}
		change(out)
		return out
	}
	same := func(map[string][]byte) {}
	broken := bytes.Clone(good)
	broken[len(broken)/3] ^= 0xff
	xml := "faktury/0001_1-12-2026/faktura.xml"
	database := func(q ...string) []byte {
		return signed(t, with(func(f map[string][]byte) { f[dbName] = alter(t, f[dbName], q...) }), nil)
	}
	for _, tt := range []struct {
		name, code, text string
		data             []byte
	}{
		{"nie ZIP", "backup_invalid", "nie jest plik ZIP", []byte("%PDF-1.4")},
		{"pusty plik", "backup_invalid", "nie jest plik ZIP", nil},
		{"ucięty ZIP", "backup_invalid", "nie jest plik ZIP", good[:len(good)/2]},
		{"przekłamany bajt", "backup_invalid", "uszkodzony", broken},
		{"zła suma kontrolna", "backup_invalid", "suma kontrolna", pack(t, with(func(f map[string][]byte) { f[xml] = []byte("<Faktura>inna</Faktura>") }))},
		{"brak manifestu", "backup_invalid", "manifest.json", pack(t, with(func(f map[string][]byte) { delete(f, manifestName) }))},
		{"inny program", "backup_invalid", "nie jest kopia zapasowa", signed(t, with(same), func(m *Manifest) { m.App = "inny" })},
		{"nowszy schemat", "backup_too_new", "nowszej wersji aplikacji (9.9)", signed(t, with(same), func(m *Manifest) { m.SchemaVersion = db.Version + 1 })},
		{"nowszy format", "backup_too_new", "zaktualizuj aplikację", signed(t, with(same), func(m *Manifest) { m.Format = format + 1 })},
		{"brak pliku", "backup_invalid", "brakuje pliku " + xml, pack(t, with(func(f map[string][]byte) { delete(f, xml) }))},
		{"dodatkowy plik", "backup_invalid", "nie zgadza się z manifestem", pack(t, with(func(f map[string][]byte) { f["obcy.txt"] = nil }))},
		{"brak bazy", "backup_invalid", "nie zgadza się z manifestem", signed(t, with(func(f map[string][]byte) { delete(f, dbName) }), nil)},
		{"zip-slip", "backup_invalid", "niedozwolonej nazwie", signed(t, with(func(f map[string][]byte) { f["../../app.db"] = []byte("x") }), nil)},
		{"ścieżka bezwzględna", "backup_invalid", "niedozwolonej nazwie", signed(t, with(func(f map[string][]byte) { f["/etc/passwd"] = []byte("x") }), nil)},
		{"ścieżka Windows", "backup_invalid", "niedozwolonej nazwie", signed(t, with(func(f map[string][]byte) { f[`..\app.db`] = []byte("x") }), nil)},
		{"to nie baza", "backup_invalid", "Baza danych", signed(t, with(func(f map[string][]byte) { f[dbName] = []byte("tekst") }), nil)},
		{"inna wersja niż w manifeście", "backup_invalid", "Baza danych", signed(t, with(same), func(m *Manifest) { m.SchemaVersion = 1 })},
		{"wyzwalacz", "backup_invalid", "Baza danych", database(`CREATE TRIGGER t AFTER INSERT ON costs BEGIN DELETE FROM invoices; END`)},
		{"dodatkowa tabela", "backup_invalid", "Baza danych", database(`CREATE TABLE obca(x)`)},
		{"zmieniona tabela", "backup_invalid", "Baza danych", database(`ALTER TABLE costs ADD COLUMN x`)},
		{"osierocony plik", "backup_invalid", "Baza danych", database(`INSERT INTO invoice_files VALUES (99, 'pl', x'00', 'c')`)},
	} {
		var got *Error
		if _, err := e.inspect(tt.data); !errors.As(err, &got) || got.Code != tt.code || !strings.Contains(got.Text.PL, tt.text) {
			t.Errorf("%s: %v", tt.name, err)
		}
		if left := e.files(); len(left) != 0 {
			t.Fatalf("%s: zostały pliki %q", tt.name, left)
		}
	}
	if e.dump() != before {
		t.Error("odrzucona kopia nie może zmieniać danych")
	}
	// katalogi dodane przy ponownym spakowaniu nie przeszkadzają
	if _, err := e.inspect(pack(t, with(func(f map[string][]byte) { f["faktury/"] = nil }))); err != nil {
		t.Errorf("wpis katalogu: %v", err)
	}
}

// „Bomba ZIP”: mały plik, który po rozpakowaniu zająłby cały dysk.
func TestInspectZipBomb(t *testing.T) {
	e := newEnv(t)
	var squeezed bytes.Buffer
	z := zip.NewWriter(&squeezed)
	w, _ := z.Create(dbName)
	w.Write(make([]byte, 5<<20))
	z.Close()
	r, _ := zip.NewReader(bytes.NewReader(squeezed.Bytes()), int64(squeezed.Len()))
	raw, _ := r.File[0].OpenRaw()
	content, _ := io.ReadAll(raw)

	bomb := func(declared uint64) []byte {
		var buf bytes.Buffer
		z := zip.NewWriter(&buf)
		h := r.File[0].FileHeader
		h.UncompressedSize64 = declared
		h.Flags &^= 8 // rozmiary w nagłówku, a nie za danymi
		w, err := z.CreateRaw(&h)
		if err != nil {
			t.Fatal(err)
		}
		w.Write(content)
		m, _ := json.Marshal(Manifest{App: appName, Format: 1, SchemaVersion: 1, Files: []File{{Name: dbName, Size: int64(declared)}}}) //nolint:gosec // małe liczby
		w, _ = z.Create(manifestName)
		w.Write(m)
		z.Close()
		return buf.Bytes()
	}
	for name, tt := range map[string]struct {
		declared uint64
		text     string
	}{
		"rozmiar ponad limit":    {maxUnpacked + 1, "za duży"},
		"zaniżony rozmiar pliku": {10, "uszkodzony"},
	} {
		var got *Error
		if _, err := e.inspect(bomb(tt.declared)); !errors.As(err, &got) || !strings.Contains(got.Text.PL, tt.text) {
			t.Errorf("%s: %v", name, err)
		}
	}
	// ile bajtów trafia na dysk przy zaniżonym rozmiarze
	path := filepath.Join(t.TempDir(), "bomba.zip")
	os.WriteFile(path, bomb(10), 0o600)
	var out bytes.Buffer
	if _, err := unpack(path, &out); err == nil || out.Len() > 11 {
		t.Errorf("zapisano %d bajtów, błąd %v", out.Len(), err)
	}
}

// Błąd w połowie przywracania zostawia stare dane i sprawne połączenie z bazą.
func TestRestoreRollsBack(t *testing.T) {
	e := newEnv(t)
	e.fill()
	p, err := e.inspect(e.download())
	if err != nil {
		t.Fatal(err)
	}
	e.exec(`UPDATE costs SET description = 'po kopii'`)
	before := e.dump()
	data, _ := os.ReadFile(e.pending.path)
	os.WriteFile(e.pending.path, alter(t, data, `DROP TABLE invoice_files`), 0o600)
	if _, err := e.Restore(t.Context(), p.Token); err == nil {
		t.Fatal("brak błędu")
	}
	if e.dump() != before {
		t.Error("dane zmienione mimo błędu")
	}
	e.exec(`ATTACH DATABASE ':memory:' AS copy`) // nazwa jest wolna, więc poprzednia kopia została odłączona
}

func TestBusyAndExpired(t *testing.T) {
	e := newEnv(t)
	data := e.download()
	e.mu.Lock()
	_, _, _, err1 := e.Download(t.Context())
	_, err2 := e.Restore(t.Context(), "x")
	e.mu.Unlock()
	for _, err := range []error{err1, err2} {
		if !errors.Is(err, ErrBusy) {
			t.Errorf("równoległa operacja: %v", err)
		}
	}
	// wysyłanie, które utknęło, nie blokuje kopii
	r, w := io.Pipe()
	stuck := make(chan error)
	go func() { _, err := e.Inspect(t.Context(), r); stuck <- err }()
	w.Write(data[:10])
	e.download()
	w.CloseWithError(io.ErrUnexpectedEOF)
	if err := <-stuck; !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("przerwane wysyłanie: %v", err)
	}
	first, err := e.inspect(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.inspect(data); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Restore(t.Context(), first.Token); !errors.Is(err, errExpired) {
		t.Errorf("liczy się ostatnio sprawdzony plik: %v", err)
	}
	if left := e.files(); len(left) != 1 {
		t.Errorf("na potwierdzenie czeka tylko jedna baza: %q", left)
	}
	e.pending.timer.Reset(0)
	for range 100 {
		if len(e.files()) == 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Error("niepotwierdzona kopia nie została usunięta")
}

func TestDaily(t *testing.T) {
	e := newEnv(t)
	day := func(d int, hour int) {
		t.Helper()
		e.now = time.Date(2026, 12, d, hour, 0, 0, 0, time.UTC)
		if err := e.today(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	day(10, 3)
	if _, err := e.store(t.Context(), BeforeRestore); err != nil {
		t.Fatal(err)
	}
	day(10, 20) // druga tego samego dnia nie powstaje
	day(10, 23) // w Polsce jest już 11.12
	day(12, 1)
	want := []string{"fakturownik-auto-2026-12-11-000000.zip", "fakturownik-auto-2026-12-12-020000.zip", "fakturownik-przed-przywroceniem-2026-12-10-040000.zip"}
	if got := e.files(); !slices.Equal(got, want) {
		t.Errorf("%q", got)
	}
	os.WriteFile(filepath.Join(e.Dir, "notatki.zip"), nil, 0o600)
	list, err := e.List()
	if err != nil || len(list) != 3 || list[0].Name != want[1] || list[0].Kind != Auto || list[0].Size == 0 || list[2].Kind != BeforeRestore {
		t.Errorf("%+v %v", list, err)
	}

	e.Keep = 0
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	e.now = e.now.AddDate(0, 0, 5)
	e.Daily(ctx) // wyłączone: wraca od razu i nic nie tworzy
	if ctx.Err() != nil || len(e.files()) != 4 {
		t.Errorf("BACKUP_KEEP=0: %q", e.files())
	}
}

func TestOpenOnlyListedFiles(t *testing.T) {
	e := newEnv(t)
	name, err := e.store(t.Context(), Auto)
	if err != nil {
		t.Fatal(err)
	}
	f, err := e.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	if runtime.GOOS != "windows" {
		for path, want := range map[string]os.FileMode{e.Dir: 0o700, filepath.Join(e.Dir, name): 0o600} {
			if info, err := os.Stat(path); err != nil || info.Mode().Perm() != want {
				t.Errorf("uprawnienia %s: %v %v", path, info.Mode(), err)
			}
		}
	}
	for _, bad := range []string{"", "..", "../app.db", "tmp-1", "x/" + name, `..\` + name, name + "/..", "fakturownik-auto-2026-12-29-000000.zip"} {
		if f, err := e.Open(bad); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%q: %v %v", bad, f, err)
		}
	}
}

func TestNewRemovesLeftovers(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "tmp-123"), nil, 0o600)
	os.WriteFile(filepath.Join(dir, "inny"), nil, 0o600)
	if _, err := New(Config{Dir: dir}); err != nil {
		t.Fatal(err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 || entries[0].Name() != "inny" {
		t.Errorf("%v", entries)
	}
}

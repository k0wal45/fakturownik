package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/k0wal45/fakturownik/internal/backup"
)

func (e *env) sendZIP(data []byte) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", "/api/backup/inspect", bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/zip")
	if e.cookie != nil {
		req.AddCookie(e.cookie)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	return rec
}

func TestBackupAndRestore(t *testing.T) {
	e := newInvoiceEnv(t)
	v := e.create(euInvoice())
	e.addCost("2026-12-01", "Papier", "Biuro", 100)
	xml := e.xml(v.ID)

	rec := e.do("GET", "/api/backup/download", nil)
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "application/zip" ||
		rec.Header().Get("Content-Disposition") != `attachment; filename="fakturownik-backup-2026-12-15-1300.zip"` {
		t.Fatalf("%d %v", rec.Code, rec.Header())
	}
	data := rec.Body.Bytes()

	call[any](e, "DELETE", invPath(v.ID, ""), nil, 204)
	rec = e.sendZIP(data)
	var p backup.Preview
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil || rec.Code != 200 || p.Counts.Invoices != 1 || p.Current.Invoices != 0 || p.Counts.Costs != 1 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	expectError(t, "zły token", e.do("POST", "/api/backup/restore", map[string]string{"token": "x"}), 409, "backup_expired")
	saved := call[map[string]string](e, "POST", "/api/backup/restore", map[string]string{"token": p.Token}, 200)["saved"]
	if e.xml(v.ID) != xml { // sesja działa dalej
		t.Error("XML po przywróceniu musi być taki sam bajt w bajt")
	}

	list := call[backupList](e, "GET", "/api/backup", nil, 200)
	if len(list.Items) != 1 || list.Items[0].Name != saved || list.Keep != 2 || list.MaxUpload != backup.MaxUpload {
		t.Errorf("%+v", list)
	}
	if rec := e.do("GET", "/api/backup/files/"+saved, nil); rec.Code != 200 || !bytes.HasPrefix(rec.Body.Bytes(), []byte("PK")) {
		t.Errorf("kopia z serwera: %d", rec.Code)
	}
	for _, name := range []string{"..%2Ftest.db", "%2Fetc%2Fpasswd", "inny.zip"} {
		expectError(t, name, e.do("GET", "/api/backup/files/"+name, nil), 404, "not_found")
	}
}

func TestBackupRejects(t *testing.T) {
	e := newInvoiceEnv(t)
	expectError(t, "uszkodzony plik", e.sendZIP([]byte("PK\x03\x04 ucięty")), 422, "backup_invalid")
	expectError(t, "formularz", e.do("POST", "/api/backup/inspect", nil), 415, "unsupported_media_type")

	big := httptest.NewRequest("POST", "/api/backup/inspect", io.LimitReader(zeros{}, backup.MaxUpload+1))
	big.Header.Set("Content-Type", "application/zip")
	big.AddCookie(e.cookie)
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, big)
	expectError(t, "za duży plik", rec, 413, "too_large")

	cross := httptest.NewRequest("POST", "/api/backup/restore", strings.NewReader(`{"token":"x"}`))
	cross.Header.Set("Content-Type", "application/json")
	cross.Header.Set("Sec-Fetch-Site", "cross-site")
	cross.AddCookie(e.cookie)
	rec = httptest.NewRecorder()
	e.h.ServeHTTP(rec, cross)
	expectError(t, "obca strona", rec, 403, "cross_origin")

	e.cookie = nil
	expectError(t, "wgranie bez logowania", e.sendZIP(nil), 401, "unauthorized")
	for _, route := range []string{"GET /api/backup", "GET /api/backup/download", "GET /api/backup/files/x", "POST /api/backup/restore"} {
		method, path, _ := strings.Cut(route, " ")
		expectError(t, route, e.do(method, path, nil), 401, "unauthorized")
	}
}

type zeros struct{}

func (zeros) Read(p []byte) (int, error) { clear(p); return len(p), nil }

// Wgrywanie dłuższe niż limit czasu serwera musi się udać.
func TestBackupSlowUpload(t *testing.T) {
	e := newInvoiceEnv(t)
	data := e.do("GET", "/api/backup/download", nil).Body.Bytes()
	srv := httptest.NewUnstartedServer(e.h)
	srv.Config.ReadTimeout, srv.Config.WriteTimeout = 200*time.Millisecond, 200*time.Millisecond
	srv.Start()
	defer srv.Close()
	r, w := io.Pipe()
	go func() {
		w.Write(data[:100])
		time.Sleep(600 * time.Millisecond)
		w.Write(data[100:])
		w.Close()
	}()
	req, err := http.NewRequestWithContext(t.Context(), "POST", srv.URL+"/api/backup/inspect", r)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/zip")
	req.AddCookie(e.cookie)
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		t.Errorf("%d %s", resp.StatusCode, body)
	}
}

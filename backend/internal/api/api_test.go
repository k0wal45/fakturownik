package api

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/k0wal45/fakturownik/internal/backup"
	"github.com/k0wal45/fakturownik/internal/db"
)

const testPassword = "tajne-haslo-123"

type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *fakeClock) Now() time.Time          { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *fakeClock) Advance(d time.Duration) { c.mu.Lock(); defer c.mu.Unlock(); c.t = c.t.Add(d) }

type env struct {
	t      *testing.T
	h      http.Handler
	db     *sql.DB
	clock  *fakeClock
	cookie *http.Cookie
}

func newEnv(t *testing.T) *env {
	t.Helper()
	conn, err := db.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	clock := &fakeClock{t: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	static := fstest.MapFS{
		"index.html":    {Data: []byte("<!doctype html><title>app</title>")},
		"assets/app.js": {Data: []byte("console.log(1)")},
	}
	backups, err := backup.New(backup.Config{DB: conn, Dir: filepath.Join(t.TempDir(), "backups"), Keep: 2, AppVersion: "test", KsefEnv: "test", Now: clock.Now})
	if err != nil {
		t.Fatal(err)
	}
	s, err := New(Config{Backup: backups, DB: conn, Password: testPassword, Static: static, Now: clock.Now, Version: "test", NBPURL: fakeNBP(t), VIESURL: fakeVIES(t), Ksef: testKsef(t)})
	if err != nil {
		t.Fatal(err)
	}
	return &env{t: t, h: s.Handler(), db: conn, clock: clock}
}

func (e *env) do(method, path string, body any) *httptest.ResponseRecorder {
	e.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if s, ok := body.(string); ok {
			buf.WriteString(s)
		} else if err := json.NewEncoder(&buf).Encode(body); err != nil {
			e.t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.RemoteAddr = "192.0.2.1:5555"
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if e.cookie != nil {
		req.AddCookie(e.cookie)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	return rec
}

func (e *env) login() {
	e.t.Helper()
	rec := e.do("POST", "/api/login", map[string]string{"password": testPassword})
	if rec.Code != http.StatusNoContent {
		e.t.Fatalf("login: %d %s", rec.Code, rec.Body)
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == cookieName {
			e.cookie = c
		}
	}
	if e.cookie == nil {
		e.t.Fatal("brak ciasteczka sesji")
	}
}

func (e *env) addCost(date, desc, cat string, amount int64) Cost {
	e.t.Helper()
	rec := e.do("POST", "/api/costs", map[string]any{
		"date": date, "description": desc, "category": cat, "amount": amount,
	})
	if rec.Code != http.StatusCreated {
		e.t.Fatalf("dodawanie kosztu: %d %s", rec.Code, rec.Body)
	}
	var c Cost
	json.NewDecoder(rec.Body).Decode(&c)
	return c
}

func (e *env) list(month string) costList {
	e.t.Helper()
	rec := e.do("GET", "/api/costs?month="+month, nil)
	if rec.Code != http.StatusOK {
		e.t.Fatalf("lista: %d %s", rec.Code, rec.Body)
	}
	var l costList
	if err := json.NewDecoder(rec.Body).Decode(&l); err != nil {
		e.t.Fatal(err)
	}
	return l
}

func TestLoginCookieFlags(t *testing.T) {
	e := newEnv(t)
	e.login()
	c := e.cookie
	if !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.Secure || c.Path != "/" {
		t.Fatalf("złe atrybuty ciasteczka: %+v", c)
	}
	if len(c.Value) != 64 {
		t.Fatalf("token powinien mieć 64 znaki hex, ma %d", len(c.Value))
	}
}

func TestCookieSecureConfigurable(t *testing.T) {
	conn, err := db.Open(t.Context(), filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	s, err := New(Config{DB: conn, Password: testPassword, CookieSecure: true})
	if err != nil {
		t.Fatal(err)
	}
	h := s.Handler()
	req := httptest.NewRequest("POST", "/api/login", strings.NewReader(`{"password":"`+testPassword+`"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if cs := rec.Result().Cookies(); len(cs) != 1 || !cs[0].Secure {
		t.Fatalf("oczekiwano ciasteczka Secure: %+v", cs)
	}
}

func TestLoginWrongPassword(t *testing.T) {
	e := newEnv(t)
	rec := e.do("POST", "/api/login", map[string]string{"password": "zle"})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("oczekiwano 401, jest %d", rec.Code)
	}
	if len(rec.Result().Cookies()) != 0 {
		t.Fatal("nie powinno być ciasteczka po złym haśle")
	}
}

func TestLoginRequiresJSON(t *testing.T) {
	e := newEnv(t)
	req := httptest.NewRequest("POST", "/api/login", strings.NewReader("password="+testPassword))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("oczekiwano 415, jest %d", rec.Code)
	}
}

func TestLoginRateLimit(t *testing.T) {
	e := newEnv(t)
	for i := 0; i < maxLoginFails; i++ {
		if rec := e.do("POST", "/api/login", map[string]string{"password": "zle"}); rec.Code != http.StatusUnauthorized {
			t.Fatalf("próba %d: oczekiwano 401, jest %d", i+1, rec.Code)
		}
	}
	// teraz zablokowane, nawet z dobrym hasłem
	rec := e.do("POST", "/api/login", map[string]string{"password": testPassword})
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("oczekiwano 429, jest %d", rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("brak nagłówka Retry-After")
	}
	// po upływie okna znowu można
	e.clock.Advance(loginWindow + time.Second)
	e.login()
}

func TestRateLimitResetsOnSuccess(t *testing.T) {
	e := newEnv(t)
	for i := 0; i < maxLoginFails-1; i++ {
		e.do("POST", "/api/login", map[string]string{"password": "zle"})
	}
	e.login()
	for i := 0; i < maxLoginFails-1; i++ {
		if rec := e.do("POST", "/api/login", map[string]string{"password": "zle"}); rec.Code != http.StatusUnauthorized {
			t.Fatalf("oczekiwano 401, jest %d", rec.Code)
		}
	}
}

func TestCostsRequireAuth(t *testing.T) {
	e := newEnv(t)
	for _, tc := range []struct{ method, path string }{
		{"GET", "/api/costs"},
		{"POST", "/api/costs"},
		{"DELETE", "/api/costs/1"},
	} {
		if rec := e.do(tc.method, tc.path, nil); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s: oczekiwano 401, jest %d", tc.method, tc.path, rec.Code)
		}
	}
	e.cookie = &http.Cookie{Name: cookieName, Value: strings.Repeat("a", 64)}
	if rec := e.do("GET", "/api/costs", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("fałszywy token: oczekiwano 401, jest %d", rec.Code)
	}
}

func TestSessionExpires(t *testing.T) {
	e := newEnv(t)
	e.login()
	e.clock.Advance(sessionTTL + time.Minute)
	if rec := e.do("GET", "/api/costs", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("oczekiwano 401 po wygaśnięciu, jest %d", rec.Code)
	}
}

func TestLogoutInvalidatesSession(t *testing.T) {
	e := newEnv(t)
	e.login()
	rec := e.do("POST", "/api/logout", nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("logout: %d", rec.Code)
	}
	if cs := rec.Result().Cookies(); len(cs) != 1 || cs[0].MaxAge >= 0 {
		t.Fatalf("logout powinien kasować ciasteczko: %+v", cs)
	}
	// stary token nie działa
	if rec := e.do("GET", "/api/costs", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("oczekiwano 401 po wylogowaniu, jest %d", rec.Code)
	}
}

func TestCreateListDelete(t *testing.T) {
	e := newEnv(t)
	e.login()

	a := e.addCost("2026-12-01", "Papier do drukarki", "Biuro", 2599)
	e.addCost("2026-12-20", "  Tankowanie  ", "Paliwo", 30000)
	e.addCost("2026-11-30", "Abonament", "Telefon/Internet", 6150)
	e.addCost("2027-01-01", "Licencja", "Oprogramowanie", 12300)

	l := e.list("2026-12")
	if len(l.Items) != 2 || l.Total != 32599 {
		t.Fatalf("grudzień: %d pozycji, suma %d; oczekiwano 2 i 32599", len(l.Items), l.Total)
	}
	if l.Items[0].Date != "2026-12-20" || l.Items[0].Description != "Tankowanie" {
		t.Fatalf("zła kolejność lub brak przycięcia opisu: %+v", l.Items[0])
	}
	if len(l.Categories) != len(Categories) {
		t.Fatal("odpowiedź powinna zawierać listę kategorii")
	}

	// domyślnie bieżący miesiąc (zegar testowy: grudzień 2026)
	rec := e.do("GET", "/api/costs", nil)
	var def costList
	json.NewDecoder(rec.Body).Decode(&def)
	if def.Month != "2026-12" || def.Total != 32599 {
		t.Fatalf("domyślny miesiąc: %+v", def)
	}

	if rec := e.do("DELETE", "/api/costs/"+itoa(a.ID), nil); rec.Code != http.StatusNoContent {
		t.Fatalf("usuwanie: %d %s", rec.Code, rec.Body)
	}
	if l := e.list("2026-12"); len(l.Items) != 1 || l.Total != 30000 {
		t.Fatalf("po usunięciu: %+v", l)
	}
	if rec := e.do("DELETE", "/api/costs/"+itoa(a.ID), nil); rec.Code != http.StatusNotFound {
		t.Fatalf("ponowne usuwanie: oczekiwano 404, jest %d", rec.Code)
	}
	if rec := e.do("DELETE", "/api/costs/abc", nil); rec.Code != http.StatusBadRequest {
		t.Fatalf("zły id: oczekiwano 400, jest %d", rec.Code)
	}
	if l := e.list("2026-11"); l.Total != 6150 {
		t.Fatalf("listopad: %+v", l)
	}
}

func TestEmptyMonthReturnsEmptyArray(t *testing.T) {
	e := newEnv(t)
	e.login()
	rec := e.do("GET", "/api/costs?month=2020-01", nil)
	if !strings.Contains(rec.Body.String(), `"items":[]`) {
		t.Fatalf("pusta lista powinna być [], a nie null: %s", rec.Body)
	}
}

func TestListBadMonth(t *testing.T) {
	e := newEnv(t)
	e.login()
	for _, m := range []string{"2026-13", "2026-1", "grudzien", "2026-12-01"} {
		if rec := e.do("GET", "/api/costs?month="+m, nil); rec.Code != http.StatusBadRequest {
			t.Errorf("month=%s: oczekiwano 400, jest %d", m, rec.Code)
		}
	}
}

func TestCreateValidation(t *testing.T) {
	e := newEnv(t)
	e.login()
	valid := func() map[string]any {
		return map[string]any{"date": "2026-12-01", "description": "Opis", "category": "Biuro", "amount": 100}
	}
	cases := map[string]func(m map[string]any){
		"zła data":          func(m map[string]any) { m["date"] = "2026-02-30" },
		"format daty":       func(m map[string]any) { m["date"] = "01.12.2026" },
		"rok spoza zakresu": func(m map[string]any) { m["date"] = "1999-12-31" },
		"pusty opis":        func(m map[string]any) { m["description"] = "   " },
		"za długi opis":     func(m map[string]any) { m["description"] = strings.Repeat("ż", 201) },
		"nowa linia":        func(m map[string]any) { m["description"] = "a\nb" },
		"zła kategoria":     func(m map[string]any) { m["category"] = "Wakacje" },
		"brak kategorii":    func(m map[string]any) { delete(m, "category") },
		"kwota zero":        func(m map[string]any) { m["amount"] = 0 },
		"kwota ujemna":      func(m map[string]any) { m["amount"] = -5 },
		"kwota za duża":     func(m map[string]any) { m["amount"] = maxAmountGrosze + 1 },
		"kwota ułamkowa":    func(m map[string]any) { m["amount"] = 12.5 },
		"kwota jako tekst":  func(m map[string]any) { m["amount"] = "100" },
		"nieznane pole":     func(m map[string]any) { m["id"] = 7 },
	}
	for name, mutate := range cases {
		m := valid()
		mutate(m)
		if rec := e.do("POST", "/api/costs", m); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: oczekiwano 400, jest %d %s", name, rec.Code, rec.Body)
		}
	}
	for name, body := range map[string]string{
		"niepoprawny JSON": `{"date":`,
		"dwa obiekty":      `{} {}`,
	} {
		if rec := e.do("POST", "/api/costs", body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: oczekiwano 400, jest %d", name, rec.Code)
		}
	}
	big := `{"description":"` + strings.Repeat("x", maxBodyBytes) + `"}`
	if rec := e.do("POST", "/api/costs", big); rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("za duże żądanie: oczekiwano 413, jest %d", rec.Code)
	}
	// opis dokładnie 200 znaków wielobajtowych jest OK
	m := valid()
	m["description"] = strings.Repeat("ż", 200)
	if rec := e.do("POST", "/api/costs", m); rec.Code != http.StatusCreated {
		t.Errorf("200 znaków: oczekiwano 201, jest %d %s", rec.Code, rec.Body)
	}
	if l := e.list("2026-12"); len(l.Items) != 1 {
		t.Fatalf("w bazie powinna być tylko jedna poprawna pozycja, jest %d", len(l.Items))
	}
}

func TestUnknownAPIRoute(t *testing.T) {
	e := newEnv(t)
	rec := e.do("GET", "/api/nieistnieje", nil)
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Header().Get("Content-Type"), "json") {
		t.Fatalf("oczekiwano 404 JSON, jest %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	if rec := e.do("PUT", "/api/costs", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("PUT: oczekiwano 404, jest %d", rec.Code)
	}
}

func TestStaticAndSPAFallback(t *testing.T) {
	e := newEnv(t)
	for _, p := range []string{"/", "/jakas/podstrona"} {
		rec := e.do("GET", p, nil)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "<title>app</title>") {
			t.Errorf("%s: %d %q", p, rec.Code, rec.Body)
		}
	}
	rec := e.do("GET", "/assets/app.js", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Cache-Control"), "immutable") {
		t.Errorf("assets: %d %s", rec.Code, rec.Header().Get("Cache-Control"))
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" || rec.Header().Get("Content-Security-Policy") == "" {
		t.Error("brak nagłówków bezpieczeństwa")
	}
}

func TestDataSurvivesReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "persist.db")
	conn, err := db.Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`INSERT INTO costs(date, description, category, amount_grosze) VALUES ('2026-12-01','x','Inne',1)`); err != nil {
		t.Fatal(err)
	}
	conn.Close()
	// ponowne otwarcie uruchamia migracje jeszcze raz i nie może skasować danych
	conn, err = db.Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	var n, v int
	conn.QueryRow(`SELECT COUNT(*) FROM costs`).Scan(&n)
	conn.QueryRow(`SELECT MAX(version) FROM schema_migrations`).Scan(&v)
	if n != 1 || v < 1 {
		t.Fatalf("po ponownym otwarciu: %d kosztów, wersja schematu %d", n, v)
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

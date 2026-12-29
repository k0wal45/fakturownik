package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func decodeError(t *testing.T, rec *httptest.ResponseRecorder) errorBody {
	t.Helper()
	var body struct {
		Error errorBody `json:"error"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("odpowiedź nie jest błędem w jednolitym formacie: %v", err)
	}
	return body.Error
}

func TestHealthIsPublic(t *testing.T) {
	e := newEnv(t)
	rec := e.do("GET", "/api/health", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ok"`) {
		t.Fatalf("health: %d %s", rec.Code, rec.Body)
	}
}

func TestErrorFormatAndLanguage(t *testing.T) {
	e := newEnv(t)
	got := decodeError(t, e.do("GET", "/api/costs", nil))
	if got.Code != "unauthorized" || got.Message != "Zaloguj się." {
		t.Fatalf("po polsku: %+v", got)
	}
	req := httptest.NewRequest("GET", "/api/costs", nil)
	req.Header.Set("Accept-Language", "en-GB,en;q=0.9,pl;q=0.8")
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	if got := decodeError(t, rec); got.Message != "Please log in." {
		t.Fatalf("po angielsku: %+v", got)
	}
}

func TestCrossOriginWritesAreRejected(t *testing.T) {
	e := newEnv(t)
	e.login()
	send := func(method string, headers map[string]string) int {
		req := httptest.NewRequest(method, "http://faktury.example/api/costs", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		req.AddCookie(e.cookie)
		rec := httptest.NewRecorder()
		e.h.ServeHTTP(rec, req)
		return rec.Code
	}
	for name, h := range map[string]map[string]string{
		"Sec-Fetch-Site: cross-site": {"Sec-Fetch-Site": "cross-site"},
		"Sec-Fetch-Site: same-site":  {"Sec-Fetch-Site": "same-site"},
		"obcy Origin":                {"Origin": "https://zla-strona.example"},
	} {
		if code := send("POST", h); code != http.StatusForbidden {
			t.Errorf("%s: oczekiwano 403, jest %d", name, code)
		}
	}
	// to samo źródło przechodzi dalej (400, bo dane są puste), odczyt nie jest blokowany
	if code := send("POST", map[string]string{"Sec-Fetch-Site": "same-origin"}); code != http.StatusBadRequest {
		t.Errorf("to samo źródło: oczekiwano 400, jest %d", code)
	}
	if code := send("GET", map[string]string{"Sec-Fetch-Site": "cross-site"}); code != http.StatusOK {
		t.Errorf("GET: oczekiwano 200, jest %d", code)
	}
}

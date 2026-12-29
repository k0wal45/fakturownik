package api

import (
	"encoding/json"
	"errors"
	"log"
	"mime"
	"net/http"

	"github.com/k0wal45/fakturownik/internal/msg"
)

// Jednolity format błędów:
// {"error": {"code": "...", "message": "...", "fields": {"buyer.nrVatUE": "..."}}}
type errorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
	Details []string          `json:"details,omitempty"` // np. błędy XSD
}

// apiError to błąd, który wolno pokazać użytkownikowi.
type apiError struct {
	status  int
	code    string
	text    msg.Text
	fields  msg.Fields
	details []string
}

func (e *apiError) Error() string { return e.code + ": " + e.text.PL }

func fail(status int, code string, text msg.Text) *apiError {
	return &apiError{status: status, code: code, text: text}
}

func badRequest(text msg.Text) *apiError {
	return fail(http.StatusBadRequest, "bad_request", text)
}

func notFound(text msg.Text) *apiError {
	return fail(http.StatusNotFound, "not_found", text)
}

// writeError wysyła błąd w języku klienta. Błędy inne niż apiError trafiają
// wyłącznie do logu; użytkownik widzi ogólny komunikat.
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	var e *apiError
	if !errors.As(err, &e) {
		log.Printf("błąd serwera: %q %q: %v", r.Method, r.URL.Path, err) //nolint:gosec // G706: %q usuwa znaki sterujące
		e = fail(http.StatusInternalServerError, "internal", msg.T("Błąd serwera.", "Server error."))
	}
	lang := msg.Lang(r.Header.Get("Accept-Language"))
	body := errorBody{Code: e.code, Message: e.text.In(lang), Details: e.details}
	if len(e.fields) > 0 {
		body.Fields = e.fields.In(lang)
	}
	writeJSON(w, e.status, map[string]errorBody{"error": body})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("wysyłanie odpowiedzi: %v", err)
	}
}

// decodeJSON czyta pojedynczy obiekt JSON o ograniczonym rozmiarze.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any, limit int64) error {
	mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mt != "application/json" {
		return fail(http.StatusUnsupportedMediaType, "unsupported_media_type",
			msg.T("Oczekiwano danych JSON.", "JSON data expected."))
	}
	invalid := badRequest(msg.T("Nieprawidłowe dane JSON.", "Invalid JSON data."))
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			return errTooLarge()
		}
		return invalid
	}
	if dec.More() {
		return invalid
	}
	return nil
}

func errTooLarge() *apiError {
	return fail(http.StatusRequestEntityTooLarge, "too_large", msg.T("Za duże żądanie.", "Request too large."))
}

// handler pozwala handlerom zwracać błąd zamiast wysyłać go w wielu miejscach.
func handler(fn func(w http.ResponseWriter, r *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := fn(w, r); err != nil {
			writeError(w, r, err)
		}
	}
}

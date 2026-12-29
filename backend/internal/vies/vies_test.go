package vies

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheck(t *testing.T) {
	bodies := map[string]string{
		"/ms/CZ/vat/1": `{"isValid":true,"userError":"VALID","name":"Example a.s.","address":"Dlouhá 1\n110 00 PRAHA"}`,
		"/ms/CZ/vat/2": `{"isValid":false,"userError":"INVALID","name":"---","address":"---"}`,
		"/ms/CZ/vat/3": `{"isValid":false,"userError":"MS_UNAVAILABLE","name":"---","address":"---"}`,
		"/ms/CZ/vat/4": `<html>`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, ok := bodies[r.URL.EscapedPath()]
		if !ok {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		fmt.Fprint(w, b)
	}))
	defer srv.Close()
	c := New(srv.URL)
	if r, err := c.Check(t.Context(), "CZ", "1"); err != nil || !r.Valid || r.Name != "Example a.s." || r.Address != "Dlouhá 1\n110 00 PRAHA" {
		t.Errorf("poprawny numer: %+v %v", r, err)
	}
	if r, err := c.Check(t.Context(), "CZ", "2"); err != nil || r.Valid || r.Name != "" {
		t.Errorf("niepoprawny numer: %+v %v", r, err)
	}
	// awaria rejestru to nie to samo co niepoprawny numer
	for _, n := range []string{"3", "4", "5", "../../x"} {
		if _, err := c.Check(t.Context(), "CZ", n); !errors.Is(err, ErrUnavailable) {
			t.Errorf("%s: oczekiwano ErrUnavailable, jest %v", n, err)
		}
	}
}

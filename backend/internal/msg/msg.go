// Package msg trzyma komunikaty dla użytkownika w obu językach interfejsu.
package msg

import (
	"fmt"
	"strings"
)

// Text to jeden komunikat po polsku i po angielsku.
type Text struct {
	PL, EN string
}

// T tworzy komunikat.
func T(pl, en string) Text { return Text{PL: pl, EN: en} }

// Tf tworzy komunikat z parametrami (te same parametry w obu językach).
func Tf(pl, en string, args ...any) Text {
	return Text{PL: fmt.Sprintf(pl, args...), EN: fmt.Sprintf(en, args...)}
}

// In zwraca treść w podanym języku; domyślnie po polsku.
func (t Text) In(lang string) string {
	if lang == "en" && t.EN != "" {
		return t.EN
	}
	return t.PL
}

// Error pozwala przekazywać Text jako zwykły błąd Go.
func (t Text) Error() string { return t.PL }

// Lang wybiera język z nagłówka Accept-Language: "en" albo domyślnie "pl".
func Lang(acceptLanguage string) string {
	first, _, _ := strings.Cut(acceptLanguage, ",")
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(first)), "en") {
		return "en"
	}
	return "pl"
}

// Fields to błędy przypisane do pól formularza, np. "buyer.nrVatUE".
type Fields map[string]Text

// Add dopisuje błąd pola; pierwszy błąd wygrywa, żeby nie zasypywać użytkownika.
func (f Fields) Add(field string, t Text) {
	if _, exists := f[field]; !exists {
		f[field] = t
	}
}

// In zwraca błędy pól w podanym języku.
func (f Fields) In(lang string) map[string]string {
	out := make(map[string]string, len(f))
	for k, v := range f {
		out[k] = v.In(lang)
	}
	return out
}

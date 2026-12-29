package fa3

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/k0wal45/fakturownik/internal/model"
)

// UnsupportedError: plik zawiera dane, których wizualizacja by nie pokazała.
// PDF musi być zgodny z XML, więc takiego pliku nie przyjmujemy.
type UnsupportedError struct{ Elements []string }

func (e *UnsupportedError) Error() string {
	return "faktura zawiera nieobsługiwane elementy: " + strings.Join(e.Elements, ", ")
}

// Parse czyta fakturę sprawdzoną wcześniej przez validate.Invoice.
func Parse(data []byte) (Faktura, error) {
	var f Faktura
	if err := xml.Unmarshal(data, &f); err != nil {
		return Faktura{}, fmt.Errorf("odczyt XML: %w", err)
	}
	original, err := leaves(data)
	if err != nil {
		return Faktura{}, err
	}
	again, err := Marshal(f)
	if err != nil {
		return Faktura{}, err
	}
	understood, err := leaves(again)
	if err != nil {
		return Faktura{}, err
	}
	if lost := missing(original, understood); len(lost) > 0 {
		return Faktura{}, &UnsupportedError{paths(lost)}
	}
	return f, nil
}

// Diff zwraca ścieżki elementów, które różnią się między dwoma plikami.
// Pomija nagłówek techniczny (data wytworzenia, nazwa programu).
func Diff(a, b []byte) ([]string, error) {
	la, err := leaves(a)
	if err != nil {
		return nil, err
	}
	lb, err := leaves(b)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, p := range paths(append(missing(la, lb), missing(lb, la)...)) {
		if !strings.HasPrefix(p, "Naglowek/") {
			out = append(out, p)
		}
	}
	return out, nil
}

// leaf to element z tekstem, np. {"Fa/FaWiersz[2]/P_7", "Usługa"}.
type leaf struct{ path, text string }

func leaves(data []byte) ([]leaf, error) {
	type node struct {
		path string
		seen map[string]int
		text strings.Builder
		kids bool
	}
	var out []leaf
	stack := []*node{{seen: map[string]int{}}}
	dec := xml.NewDecoder(bytes.NewReader(data))
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, fmt.Errorf("odczyt XML: %w", err)
		}
		top := stack[len(stack)-1]
		switch t := tok.(type) {
		case xml.StartElement:
			top.kids = true
			name := t.Name.Local
			top.seen[name]++
			if n := top.seen[name]; n > 1 {
				name = fmt.Sprintf("%s[%d]", name, n)
			}
			if len(stack) > 2 { // bez elementu głównego "Faktura"
				name = top.path + "/" + name
			}
			stack = append(stack, &node{path: name, seen: map[string]int{}})
		case xml.CharData:
			top.text.Write(t)
		case xml.EndElement:
			if !top.kids {
				out = append(out, leaf{top.path, model.CleanText(top.text.String())})
			}
			stack = stack[:len(stack)-1]
		}
	}
}

// missing zwraca elementy z a, których nie ma w b.
func missing(a, b []leaf) []leaf {
	have := make(map[leaf]bool, len(b))
	for _, l := range b {
		have[l] = true
	}
	return slices.DeleteFunc(slices.Clone(a), func(l leaf) bool { return have[l] })
}

func paths(list []leaf) []string {
	var out []string
	seen := map[string]bool{}
	for _, l := range list {
		if !seen[l.path] {
			seen[l.path] = true
			out = append(out, l.path)
		}
	}
	return out
}

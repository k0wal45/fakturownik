// Package validate sprawdza XML faktury względem oficjalnego schematu FA(3)
// i dodatkowych wymagań KSeF, których XSD nie wyraża.
package validate

import (
	"bytes"
	"context"
	"embed"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"regexp"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/lestrrat-go/helium"
	"github.com/lestrrat-go/helium/xsd"

	"github.com/k0wal45/fakturownik/internal/model"
)

// Namespace to przestrzeń nazw struktury FA(3).
const Namespace = "http://crd.gov.pl/wzor/2025/06/25/13775/"

// MaxSize to największy dozwolony rozmiar faktury bez załącznika w KSeF (bajty).
const MaxSize = 1_000_000

const (
	maxDepth  = 32
	maxIssues = 50
)

// Schematy to kopie docs/ksef/schemy z lokalnymi adresami importów.
//
//go:embed schemas/*.xsd
var embedded embed.FS

// Issue to pojedynczy błąd pliku.
type Issue struct {
	Line    int    `json:"line,omitempty"`
	Element string `json:"element,omitempty"`
	Message string `json:"message"`
}

func (i Issue) String() string {
	s := i.Message
	if i.Element != "" {
		s = i.Element + ": " + s
	}
	if i.Line > 0 {
		s = fmt.Sprintf("wiersz %d: %s", i.Line, s)
	}
	return s
}

// Error to lista błędów pliku XML.
type Error struct{ Issues []Issue }

func (e *Error) Error() string {
	parts := make([]string, len(e.Issues))
	for i, issue := range e.Issues {
		parts[i] = issue.String()
	}
	return "XML nie przeszedł walidacji FA(3): " + strings.Join(parts, "; ")
}

// Schemat kompiluje się raz; gotowy jest tylko do odczytu, więc mogą go
// używać równoległe żądania.
var compiled = sync.OnceValues(func() (*xsd.Schema, error) {
	schemas, err := fs.Sub(embedded, "schemas")
	if err != nil {
		return nil, err
	}
	return compile(context.Background(), schemas)
})

func compile(ctx context.Context, schemas fs.FS) (*xsd.Schema, error) {
	raw, err := fs.ReadFile(schemas, "schemat.xsd")
	if err != nil {
		return nil, err
	}
	doc, err := helium.NewParser().Parse(ctx, raw)
	if err != nil {
		return nil, fmt.Errorf("schemat FA(3): %w", err)
	}
	var problems collector
	schema, err := xsd.NewCompiler().Label("schemat.xsd").BaseDir(".").FS(schemas).ErrorHandler(&problems).Compile(ctx, doc)
	if err == nil && len(problems.issues) > 0 {
		err = &Error{problems.issues}
	}
	if err != nil {
		return nil, fmt.Errorf("schemat FA(3): %w", err)
	}
	return schema, nil
}

// Ready kompiluje schemat przy starcie, żeby błąd wyszedł od razu.
func Ready() error {
	_, err := compiled()
	return err
}

// Invoice sprawdza fakturę. Błędy pliku zwraca jako *Error.
func Invoice(ctx context.Context, data []byte) error {
	if err := precheck(data); err != nil {
		return err
	}
	return schemaCheck(ctx, data)
}

func schemaCheck(ctx context.Context, data []byte) error {
	schema, err := compiled()
	if err != nil {
		return err
	}
	doc, err := helium.NewParser().MaxDepth(maxDepth).Parse(ctx, data)
	if err != nil {
		return &Error{[]Issue{{Message: "niepoprawny XML: " + err.Error()}}}
	}
	var found collector
	err = xsd.NewValidator(schema).Label("faktura").ErrorHandler(&found).Validate(ctx, doc)
	switch {
	case err == nil:
		return nil
	case !errors.Is(err, xsd.ErrValidationFailed):
		return fmt.Errorf("walidacja XSD: %w", err)
	case len(found.issues) == 0:
		found.issues = []Issue{{Message: "plik niezgodny ze schematem FA(3)"}}
	}
	return &Error{found.issues}
}

func fileError(line int, format string, args ...any) error {
	return &Error{[]Issue{{Line: line, Message: fmt.Sprintf(format, args...)}}}
}

// precheck pilnuje reguł KSeF spoza XSD (ksef-docs, „Weryfikacja faktury”)
// i odrzuca konstrukcje niebezpieczne dla parsera, zanim zobaczy je walidator.
func precheck(data []byte) error {
	switch {
	case len(data) > MaxSize:
		return fileError(0, "plik ma %d bajtów, a KSeF przyjmuje najwyżej %d", len(data), MaxSize)
	case bytes.HasPrefix(data, []byte("\xEF\xBB\xBF")):
		return fileError(0, "plik zaczyna się znacznikiem BOM, którego KSeF nie przyjmuje")
	case !utf8.Valid(data):
		return fileError(0, "plik nie jest zapisany w UTF-8")
	}
	dec := xml.NewDecoder(bytes.NewReader(data))
	depth, root := 0, false
	for {
		start := dec.InputOffset()
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		line, _ := dec.InputPos()
		if err != nil {
			return fileError(line, "niepoprawny XML: %v", err)
		}
		switch t := tok.(type) {
		case xml.ProcInst:
			if t.Target != "xml" || start != 0 {
				return fileError(line, "instrukcje przetwarzania XML są niedozwolone")
			}
		case xml.Directive:
			return fileError(line, "deklaracja DOCTYPE jest niedozwolona")
		case xml.CharData:
			if !model.ValidText(string(t)) {
				return fileError(line, "niedozwolone znaki w tekście")
			}
		case xml.StartElement:
			if depth++; depth > maxDepth {
				return fileError(line, "zbyt głęboko zagnieżdżone elementy")
			}
			for _, a := range t.Attr {
				if !model.ValidText(a.Value) {
					return fileError(line, "niedozwolone znaki w atrybucie")
				}
			}
			if !root {
				root = true
				if t.Name.Local != "Faktura" || t.Name.Space != Namespace {
					return fileError(line, "to nie jest faktura FA(3): element główny to %s w przestrzeni nazw %q", t.Name.Local, t.Name.Space)
				}
			}
		case xml.EndElement:
			depth--
		}
	}
	if !root {
		return fileError(0, "plik jest pusty")
	}
	return nil
}

// collector zbiera komunikaty walidatora.
type collector struct{ issues []Issue }

var nsPrefix = regexp.MustCompile(`\{[^{}]*\}`)

func (c *collector) Handle(_ context.Context, err error) {
	if len(c.issues) >= maxIssues {
		return
	}
	issue := Issue{Message: strings.TrimSpace(err.Error())}
	var ve *xsd.ValidationError
	if errors.As(err, &ve) {
		issue = Issue{Line: ve.Line, Element: nsPrefix.ReplaceAllString(ve.Element, ""), Message: strings.TrimSpace(ve.Message)}
		if ve.AttributeName != "" {
			issue.Element += "/@" + ve.AttributeName
		}
	}
	issue.Message = nsPrefix.ReplaceAllString(issue.Message, "")
	c.issues = append(c.issues, issue)
}

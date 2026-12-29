// Package nbp pobiera średnie kursy walut z tabeli A Narodowego Banku Polskiego.
package nbp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/k0wal45/fakturownik/internal/model"
)

// BaseURL to adres API NBP.
const BaseURL = "https://api.nbp.pl/api"

// Serwer NBP odrzuca (403) domyślny nagłówek biblioteki Go "Go-http-client/1.1".
// Nazwa jest ogólna: nie zdradza, kto pyta o kurs.
const userAgent = "invoice-app/1.0"

const (
	lookBack        = 14 // dni wstecz: z zapasem na święta
	maxResponse     = 64 << 10
	provisionalTTL  = 10 * time.Minute
	maxCacheEntries = 1000
	firstArchived   = "2002-01-02" // najstarsza data w API
)

// Błędy, które użytkownik może obejść, wpisując kurs ręcznie.
var (
	ErrNoRate      = errors.New("NBP nie opublikował kursu dla tego okresu")
	ErrUnavailable = errors.New("NBP nie odpowiada")
	ErrCurrency    = errors.New("nieobsługiwana waluta")
)

// Quote to kurs średni wraz z numerem i datą tabeli.
type Quote struct {
	Currency string `json:"currency"`
	Rate     string `json:"rate"`
	Table    string `json:"table"`
	Date     string `json:"date"`
	// Provisional: właściwa tabela nie została jeszcze opublikowana.
	Provisional bool `json:"provisional"`
}

// Client pobiera i zapamiętuje kursy.
type Client struct {
	baseURL string
	http    *http.Client
	now     func() time.Time

	mu    sync.Mutex
	cache map[string]entry
}

type entry struct {
	quote   Quote
	expires time.Time // zero: ważne zawsze
}

// New tworzy klienta. now służy tylko do wygaszania pamięci podręcznej.
func New(baseURL string, now func() time.Time) *Client {
	return &Client{baseURL: baseURL, http: &http.Client{Timeout: 8 * time.Second}, now: now, cache: map[string]entry{}}
}

// Before zwraca kurs z ostatniej tabeli opublikowanej przed dniem day.
// today to bieżąca data w Polsce; obie daty w formacie RRRR-MM-DD.
func (c *Client) Before(ctx context.Context, currency, day, today string) (Quote, error) {
	if currency == "PLN" || !slices.Contains(model.Currencies, currency) {
		return Quote{}, ErrCurrency
	}
	d, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return Quote{}, fmt.Errorf("data kursu: %w", err)
	}
	last := d.AddDate(0, 0, -1).Format(time.DateOnly) // najpóźniejszy możliwy dzień tabeli
	if last < firstArchived {
		return Quote{}, ErrNoRate
	}
	key := currency + last
	if q, ok := c.cached(key); ok {
		return q, nil
	}
	q, err := c.fetch(ctx, currency, min(last, today)) // zakres w przyszłość kończy się błędem 400
	if err != nil {
		return Quote{}, err
	}
	q.Provisional = workingDayAhead(q.Date, last, today)
	c.store(key, q)
	return q, nil
}

func (c *Client) fetch(ctx context.Context, currency, end string) (Quote, error) {
	to, err := time.Parse(time.DateOnly, end)
	if err != nil {
		return Quote{}, err
	}
	from := max(to.AddDate(0, 0, -lookBack).Format(time.DateOnly), firstArchived)
	url := fmt.Sprintf("%s/exchangerates/rates/a/%s/%s/%s/?format=json", c.baseURL, currency, from, end)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Quote{}, err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.http.Do(req)
	if err != nil {
		return Quote{}, fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return Quote{}, ErrNoRate
	default:
		return Quote{}, fmt.Errorf("%w: status %d", ErrUnavailable, resp.StatusCode)
	}
	var body struct {
		Code  string `json:"code"`
		Rates []struct {
			No            string      `json:"no"`
			EffectiveDate string      `json:"effectiveDate"`
			Mid           json.Number `json:"mid"`
		} `json:"rates"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponse)).Decode(&body); err != nil {
		return Quote{}, fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	if len(body.Rates) == 0 {
		return Quote{}, ErrNoRate
	}
	r := body.Rates[len(body.Rates)-1] // API zwraca kursy rosnąco według daty
	rate, ok := model.ParseRate(r.Mid.String())
	if _, err := time.Parse(time.DateOnly, r.EffectiveDate); err != nil || !ok || body.Code != currency || r.EffectiveDate > end {
		return Quote{}, fmt.Errorf("%w: nieoczekiwana odpowiedź", ErrUnavailable)
	}
	return Quote{Currency: currency, Rate: rate.String(), Table: r.No, Date: r.EffectiveDate}, nil
}

// workingDayAhead mówi, czy między znalezioną tabelą a ostatnim możliwym dniem
// jest dzisiejszy lub przyszły dzień od poniedziałku do piątku, czyli czy może
// się jeszcze pojawić nowsza tabela. Święta traktujemy ostrożnie jak dni robocze.
func workingDayAhead(found, last, today string) bool {
	day, err := time.Parse(time.DateOnly, max(found, today))
	if err != nil {
		return true
	}
	if found >= today {
		day = day.AddDate(0, 0, 1)
	}
	for ; day.Format(time.DateOnly) <= last; day = day.AddDate(0, 0, 1) {
		if wd := day.Weekday(); wd != time.Saturday && wd != time.Sunday {
			return true
		}
	}
	return false
}

func (c *Client) cached(key string) (Quote, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.cache[key]
	if !ok || !e.expires.IsZero() && c.now().After(e.expires) {
		return Quote{}, false
	}
	return e.quote, true
}

func (c *Client) store(key string, q Quote) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.cache) >= maxCacheEntries {
		clear(c.cache)
	}
	e := entry{quote: q}
	if q.Provisional {
		e.expires = c.now().Add(provisionalTTL)
	}
	c.cache[key] = e
}

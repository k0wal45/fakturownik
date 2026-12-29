// Package vies sprawdza numer VAT UE w systemie VIES Komisji Europejskiej.
package vies

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// BaseURL to adres API VIES.
const BaseURL = "https://ec.europa.eu/taxation_customs/vies/rest-api"

// ErrUnavailable: VIES albo rejestr danego kraju nie odpowiada.
var ErrUnavailable = errors.New("VIES jest niedostępny")

// Result to wynik sprawdzenia. Nazwy i adresu część krajów nie udostępnia.
type Result struct {
	Valid   bool   `json:"valid"`
	Name    string `json:"name"`
	Address string `json:"address"`
}

type Client struct {
	baseURL string
	http    *http.Client
}

func New(baseURL string) *Client {
	return &Client{baseURL: baseURL, http: &http.Client{Timeout: 10 * time.Second}}
}

// Check pyta o numer podany bez prefiksu kraju.
func (c *Client) Check(ctx context.Context, country, number string) (Result, error) {
	addr := fmt.Sprintf("%s/ms/%s/vat/%s", c.baseURL, url.PathEscape(country), url.PathEscape(number))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, addr, nil)
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("User-Agent", "invoice-app/1.0") // ogólna nazwa, bez danych użytkownika
	resp, err := c.http.Do(req)
	if err != nil {
		return Result{}, fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Result{}, fmt.Errorf("%w: status %d", ErrUnavailable, resp.StatusCode)
	}
	var body struct {
		IsValid   bool   `json:"isValid"`
		UserError string `json:"userError"`
		Name      string `json:"name"`
		Address   string `json:"address"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&body); err != nil {
		return Result{}, fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	switch body.UserError { // inne wartości, np. MS_UNAVAILABLE, nic nie mówią o numerze
	case "VALID", "INVALID", "INVALID_INPUT":
	default:
		return Result{}, fmt.Errorf("%w: %.40q", ErrUnavailable, body.UserError)
	}
	return Result{Valid: body.IsValid, Name: clean(body.Name), Address: clean(body.Address)}, nil
}

// clean usuwa "---", czyli brak danych, i skraca nietypowo długie teksty.
func clean(s string) string {
	s = strings.TrimSpace(s)
	if s == "---" {
		return ""
	}
	if r := []rune(s); len(r) > 512 {
		return string(r[:512])
	}
	return s
}

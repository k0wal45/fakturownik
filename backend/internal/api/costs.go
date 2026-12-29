package api

import (
	"cmp"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/k0wal45/fakturownik/internal/msg"
)

const (
	maxDescription  = 200
	maxAmountGrosze = 100_000_000 // 1 000 000,00 zł
)

// Categories to dozwolone kategorie kosztów.
var Categories = []string{
	"Biuro", "Paliwo", "Sprzęt", "Oprogramowanie", "Telefon/Internet", "Usługi", "Inne",
}

type Cost struct {
	ID          int64  `json:"id"`
	Date        string `json:"date"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Amount      int64  `json:"amount"` // grosze
}

type costList struct {
	Month      string   `json:"month"`
	Items      []Cost   `json:"items"`
	Total      int64    `json:"total"` // grosze
	Categories []string `json:"categories"`
}

// queryMonth czyta parametr month (RRRR-MM); bez niego wybiera bieżący miesiąc.
func (s *Server) queryMonth(r *http.Request) (time.Time, error) {
	start, err := time.Parse("2006-01", cmp.Or(r.URL.Query().Get("month"), s.today()[:len("2006-01")]))
	if err != nil {
		return start, badRequest(msg.T("Nieprawidłowy miesiąc, oczekiwano formatu RRRR-MM.", "Invalid month, expected YYYY-MM."))
	}
	return start, nil
}

func (s *Server) listCosts(w http.ResponseWriter, r *http.Request) error {
	start, err := s.queryMonth(r)
	if err != nil {
		return err
	}
	from := start.Format("2006-01-02")
	to := start.AddDate(0, 1, 0).Format("2006-01-02")

	rows, err := s.db.QueryContext(r.Context(), `SELECT id, date, description, category, amount_grosze FROM costs
		WHERE date >= ? AND date < ? ORDER BY date DESC, id DESC`, from, to)
	if err != nil {
		return err
	}
	defer rows.Close()
	res := costList{Month: start.Format("2006-01"), Items: []Cost{}, Categories: Categories}
	for rows.Next() {
		var c Cost
		if err := rows.Scan(&c.ID, &c.Date, &c.Description, &c.Category, &c.Amount); err != nil {
			return err
		}
		res.Items = append(res.Items, c)
		res.Total += c.Amount
	}
	if err := rows.Err(); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, res)
	return nil
}

func (s *Server) createCost(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Date        string `json:"date"`
		Description string `json:"description"`
		Category    string `json:"category"`
		Amount      int64  `json:"amount"`
	}
	if err := decodeJSON(w, r, &in, maxBodyBytes); err != nil {
		return err
	}
	c := Cost{
		Date:        strings.TrimSpace(in.Date),
		Description: strings.TrimSpace(in.Description),
		Category:    in.Category,
		Amount:      in.Amount,
	}
	if err := validateCost(c); err != nil {
		return err
	}
	res, err := s.db.ExecContext(r.Context(), `INSERT INTO costs(date, description, category, amount_grosze) VALUES (?, ?, ?, ?)`,
		c.Date, c.Description, c.Category, c.Amount)
	if err != nil {
		return err
	}
	if c.ID, err = res.LastInsertId(); err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, c)
	return nil
}

func validateCost(c Cost) error {
	d, err := time.Parse("2006-01-02", c.Date)
	if err != nil {
		return badRequest(msg.T("Nieprawidłowa data, oczekiwano formatu RRRR-MM-DD.", "Invalid date, expected YYYY-MM-DD."))
	}
	if d.Year() < 2000 || d.Year() > 2100 {
		return badRequest(msg.T("Data musi mieścić się w latach 2000–2100.", "The date must be between 2000 and 2100."))
	}
	if c.Description == "" {
		return badRequest(msg.T("Opis jest wymagany.", "Description is required."))
	}
	if !utf8.ValidString(c.Description) || utf8.RuneCountInString(c.Description) > maxDescription {
		return badRequest(msg.T("Opis może mieć najwyżej 200 znaków.", "Description can have at most 200 characters."))
	}
	if strings.ContainsAny(c.Description, "\x00\r\n") {
		return badRequest(msg.T("Opis nie może zawierać znaków nowej linii.", "Description cannot contain line breaks."))
	}
	if !slices.Contains(Categories, c.Category) {
		return badRequest(msg.T("Nieznana kategoria.", "Unknown category."))
	}
	if c.Amount <= 0 {
		return badRequest(msg.T("Kwota musi być większa od zera.", "The amount must be greater than zero."))
	}
	if c.Amount > maxAmountGrosze {
		return badRequest(msg.T("Kwota jest zbyt duża (maks. 1 000 000,00 zł).", "The amount is too large (max. PLN 1,000,000.00)."))
	}
	return nil
}

func (s *Server) deleteCost(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	res, err := s.db.ExecContext(r.Context(), `DELETE FROM costs WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return notFound(msg.T("Nie znaleziono kosztu.", "Cost not found."))
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func pathID(r *http.Request) (int64, error) { return parseID(r.PathValue("id")) }

// queryID czyta opcjonalny identyfikator z adresu; brak daje 0.
func queryID(r *http.Request, name string) (int64, error) {
	if v := r.URL.Query().Get(name); v != "" {
		return parseID(v)
	}
	return 0, nil
}

func parseID(v string) (int64, error) {
	id, err := strconv.ParseInt(v, 10, 64)
	if err != nil || id <= 0 {
		return 0, badRequest(msg.T("Nieprawidłowy identyfikator.", "Invalid identifier."))
	}
	return id, nil
}

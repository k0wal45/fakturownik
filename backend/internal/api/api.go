// Package api zawiera handlery HTTP: logowanie, sesje i koszty.
package api

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"mime"
	"net"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	cookieName      = "session"
	sessionTTL      = 30 * 24 * time.Hour
	maxBodyBytes    = 16 << 10
	maxLoginFails   = 5
	loginWindow     = 15 * time.Minute
	maxDescription  = 200
	maxAmountGrosze = 100_000_000 // 1 000 000,00 zł
)

// Categories to dozwolone kategorie kosztów.
var Categories = []string{
	"Biuro", "Paliwo", "Sprzęt", "Oprogramowanie", "Telefon/Internet", "Usługi", "Inne",
}

type Config struct {
	DB           *sql.DB
	Password     string
	CookieSecure bool
	Static       fs.FS            // zbudowany frontend; nil = brak
	Now          func() time.Time // nil = time.Now
}

type Server struct {
	db           *sql.DB
	passwordHash [32]byte
	cookieSecure bool
	static       fs.FS
	now          func() time.Time
	limiter      *loginLimiter
}

func New(cfg Config) *Server {
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	return &Server{
		db:           cfg.DB,
		passwordHash: sha256.Sum256([]byte(cfg.Password)),
		cookieSecure: cfg.CookieSecure,
		static:       cfg.Static,
		now:          now,
		limiter:      newLoginLimiter(maxLoginFails, loginWindow, now),
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/login", s.login)
	mux.HandleFunc("POST /api/logout", s.logout)
	mux.HandleFunc("GET /api/costs", s.requireAuth(s.listCosts))
	mux.HandleFunc("POST /api/costs", s.requireAuth(s.createCost))
	mux.HandleFunc("DELETE /api/costs/{id}", s.requireAuth(s.deleteCost))
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "Nie znaleziono.")
	})
	mux.HandleFunc("/", s.serveStatic)
	return securityHeaders(mux)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			h.Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(w, r)
	})
}

// ---------- logowanie i sesje ----------

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r)
	if left, blocked := s.limiter.blocked(ip); blocked {
		w.Header().Set("Retry-After", strconv.Itoa(int(left.Seconds())+1))
		writeError(w, http.StatusTooManyRequests, "Zbyt wiele nieudanych prób. Spróbuj ponownie później.")
		return
	}
	var body struct {
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	given := sha256.Sum256([]byte(body.Password))
	if subtle.ConstantTimeCompare(given[:], s.passwordHash[:]) != 1 {
		s.limiter.fail(ip)
		writeError(w, http.StatusUnauthorized, "Nieprawidłowe hasło.")
		return
	}
	s.limiter.reset(ip)

	token, err := randomToken()
	if err != nil {
		serverError(w, err)
		return
	}
	now := s.now()
	expires := now.Add(sessionTTL)
	if _, err := s.db.Exec(`DELETE FROM sessions WHERE expires_at <= ?`, now.Unix()); err != nil {
		serverError(w, err)
		return
	}
	if _, err := s.db.Exec(`INSERT INTO sessions(token_hash, expires_at) VALUES (?, ?)`,
		hashToken(token), expires.Unix()); err != nil {
		serverError(w, err)
		return
	}
	http.SetCookie(w, s.cookie(token, expires))
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil && c.Value != "" {
		if _, err := s.db.Exec(`DELETE FROM sessions WHERE token_hash = ?`, hashToken(c.Value)); err != nil {
			serverError(w, err)
			return
		}
	}
	c := s.cookie("", time.Unix(0, 0))
	c.MaxAge = -1
	http.SetCookie(w, c)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) cookie(value string, expires time.Time) *http.Cookie {
	return &http.Cookie{
		Name:     cookieName,
		Value:    value,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		Secure:   s.cookieSecure,
		SameSite: http.SameSiteStrictMode,
	}
}

func (s *Server) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(cookieName)
		if err != nil || c.Value == "" {
			writeError(w, http.StatusUnauthorized, "Zaloguj się.")
			return
		}
		var n int
		err = s.db.QueryRow(`SELECT COUNT(*) FROM sessions WHERE token_hash = ? AND expires_at > ?`,
			hashToken(c.Value), s.now().Unix()).Scan(&n)
		if err != nil {
			serverError(w, err)
			return
		}
		if n == 0 {
			writeError(w, http.StatusUnauthorized, "Sesja wygasła. Zaloguj się ponownie.")
			return
		}
		next(w, r)
	}
}

func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// W bazie trzymamy tylko skrót tokenu: wyciek pliku bazy nie daje gotowej sesji.
func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// ---------- koszty ----------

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

func (s *Server) listCosts(w http.ResponseWriter, r *http.Request) {
	month := r.URL.Query().Get("month")
	if month == "" {
		month = s.now().Format("2006-01")
	}
	start, err := time.Parse("2006-01", month)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Nieprawidłowy miesiąc, oczekiwano formatu RRRR-MM.")
		return
	}
	from := start.Format("2006-01-02")
	to := start.AddDate(0, 1, 0).Format("2006-01-02")

	rows, err := s.db.Query(`SELECT id, date, description, category, amount_grosze FROM costs
		WHERE date >= ? AND date < ? ORDER BY date DESC, id DESC`, from, to)
	if err != nil {
		serverError(w, err)
		return
	}
	defer rows.Close()
	res := costList{Month: month, Items: []Cost{}, Categories: Categories}
	for rows.Next() {
		var c Cost
		if err := rows.Scan(&c.ID, &c.Date, &c.Description, &c.Category, &c.Amount); err != nil {
			serverError(w, err)
			return
		}
		res.Items = append(res.Items, c)
		res.Total += c.Amount
	}
	if err := rows.Err(); err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) createCost(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Date        string `json:"date"`
		Description string `json:"description"`
		Category    string `json:"category"`
		Amount      int64  `json:"amount"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	c := Cost{
		Date:        strings.TrimSpace(in.Date),
		Description: strings.TrimSpace(in.Description),
		Category:    in.Category,
		Amount:      in.Amount,
	}
	if msg := validateCost(c); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	res, err := s.db.Exec(`INSERT INTO costs(date, description, category, amount_grosze) VALUES (?, ?, ?, ?)`,
		c.Date, c.Description, c.Category, c.Amount)
	if err != nil {
		serverError(w, err)
		return
	}
	if c.ID, err = res.LastInsertId(); err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func validateCost(c Cost) string {
	d, err := time.Parse("2006-01-02", c.Date)
	if err != nil {
		return "Nieprawidłowa data, oczekiwano formatu RRRR-MM-DD."
	}
	if d.Year() < 2000 || d.Year() > 2100 {
		return "Data musi mieścić się w latach 2000–2100."
	}
	if c.Description == "" {
		return "Opis jest wymagany."
	}
	if !utf8.ValidString(c.Description) || utf8.RuneCountInString(c.Description) > maxDescription {
		return "Opis może mieć najwyżej 200 znaków."
	}
	if strings.ContainsAny(c.Description, "\x00\r\n") {
		return "Opis nie może zawierać znaków nowej linii."
	}
	known := false
	for _, k := range Categories {
		if c.Category == k {
			known = true
			break
		}
	}
	if !known {
		return "Nieznana kategoria."
	}
	if c.Amount <= 0 {
		return "Kwota musi być większa od zera."
	}
	if c.Amount > maxAmountGrosze {
		return "Kwota jest zbyt duża (maks. 1 000 000,00 zł)."
	}
	return ""
}

func (s *Server) deleteCost(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "Nieprawidłowy identyfikator.")
		return
	}
	res, err := s.db.Exec(`DELETE FROM costs WHERE id = ?`, id)
	if err != nil {
		serverError(w, err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		writeError(w, http.StatusNotFound, "Nie znaleziono kosztu.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---------- frontend ----------

func (s *Server) serveStatic(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.static == nil {
		http.Error(w, "Frontend nie został zbudowany.", http.StatusNotFound)
		return
	}
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if name == "" {
		name = "index.html"
	}
	if st, err := fs.Stat(s.static, name); err != nil || st.IsDir() {
		name = "index.html" // aplikacja jednostronicowa
	}
	if _, err := fs.Stat(s.static, "index.html"); err != nil {
		http.Error(w, "Frontend nie został zbudowany.", http.StatusNotFound)
		return
	}
	if strings.HasPrefix(name, "assets/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	http.ServeFileFS(w, r, s.static, name)
}

// ---------- pomocnicze ----------

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mt != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "Oczekiwano danych JSON.")
		return false
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeError(w, http.StatusRequestEntityTooLarge, "Za duże żądanie.")
		} else {
			writeError(w, http.StatusBadRequest, "Nieprawidłowe dane JSON.")
		}
		return false
	}
	if dec.More() {
		writeError(w, http.StatusBadRequest, "Nieprawidłowe dane JSON.")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func serverError(w http.ResponseWriter, err error) {
	log.Printf("błąd serwera: %v", err)
	writeError(w, http.StatusInternalServerError, "Błąd serwera.")
}

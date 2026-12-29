package api

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/k0wal45/fakturownik/internal/msg"
)

const (
	cookieName    = "session"
	sessionTTL    = 30 * 24 * time.Hour
	maxLoginFails = 5
	loginWindow   = 15 * time.Minute
)

func unauthorized(text msg.Text) *apiError {
	return fail(http.StatusUnauthorized, "unauthorized", text)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) error {
	ip := clientIP(r)
	if left, blocked := s.limiter.blocked(ip); blocked {
		w.Header().Set("Retry-After", strconv.Itoa(int(left.Seconds())+1))
		return fail(http.StatusTooManyRequests, "rate_limited",
			msg.T("Zbyt wiele nieudanych prób. Spróbuj ponownie później.", "Too many failed attempts. Try again later."))
	}
	var body struct {
		Password string `json:"password"`
	}
	if err := decodeJSON(w, r, &body, maxBodyBytes); err != nil {
		return err
	}
	given := sha256.Sum256([]byte(body.Password))
	if subtle.ConstantTimeCompare(given[:], s.passwordHash[:]) != 1 {
		s.limiter.fail(ip)
		return unauthorized(msg.T("Nieprawidłowe hasło.", "Incorrect password."))
	}
	s.limiter.reset(ip)

	token, err := randomToken()
	if err != nil {
		return err
	}
	now := s.now()
	expires := now.Add(sessionTTL)
	if _, err := s.db.ExecContext(r.Context(), `DELETE FROM sessions WHERE expires_at <= ?`, now.Unix()); err != nil {
		return err
	}
	if _, err := s.db.ExecContext(r.Context(), `INSERT INTO sessions(token_hash, expires_at) VALUES (?, ?)`,
		hashToken(token), expires.Unix()); err != nil {
		return err
	}
	http.SetCookie(w, s.cookie(token, expires))
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) error {
	if c, err := r.Cookie(cookieName); err == nil && c.Value != "" {
		if _, err := s.db.ExecContext(r.Context(), `DELETE FROM sessions WHERE token_hash = ?`, hashToken(c.Value)); err != nil {
			return err
		}
	}
	c := s.cookie("", time.Unix(0, 0)) //nolint:gosec // G124: atrybuty ustawia s.cookie
	c.MaxAge = -1
	http.SetCookie(w, c)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) cookie(value string, expires time.Time) *http.Cookie {
	return &http.Cookie{ //nolint:gosec // G124: Secure zależy od COOKIE_SECURE
		Name:     cookieName,
		Value:    value,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		Secure:   s.cookieSecure,
		SameSite: http.SameSiteStrictMode,
	}
}

func (s *Server) requireAuth(next func(http.ResponseWriter, *http.Request) error) func(http.ResponseWriter, *http.Request) error {
	return func(w http.ResponseWriter, r *http.Request) error {
		c, err := r.Cookie(cookieName)
		if err != nil || c.Value == "" {
			return unauthorized(msg.T("Zaloguj się.", "Please log in."))
		}
		var n int
		err = s.db.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM sessions WHERE token_hash = ? AND expires_at > ?`,
			hashToken(c.Value), s.now().Unix()).Scan(&n)
		if err != nil {
			return err
		}
		if n == 0 {
			return unauthorized(msg.T("Sesja wygasła. Zaloguj się ponownie.", "Session expired. Please log in again."))
		}
		return next(w, r)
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

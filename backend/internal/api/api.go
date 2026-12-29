// Package api zawiera handlery HTTP: logowanie, sesje, koszty i faktury.
package api

import (
	"crypto/sha256"
	"database/sql"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/k0wal45/fakturownik/internal/msg"
)

const maxBodyBytes = 16 << 10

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
	public := func(pattern string, fn func(http.ResponseWriter, *http.Request) error) {
		mux.HandleFunc(pattern, handler(fn))
	}
	private := func(pattern string, fn func(http.ResponseWriter, *http.Request) error) {
		mux.HandleFunc(pattern, handler(s.requireAuth(fn)))
	}

	public("GET /api/health", s.health)
	public("POST /api/login", s.login)
	public("POST /api/logout", s.logout)

	private("GET /api/costs", s.listCosts)
	private("POST /api/costs", s.createCost)
	private("DELETE /api/costs/{id}", s.deleteCost)

	public("/api/", func(http.ResponseWriter, *http.Request) error {
		return notFound(msg.T("Nie znaleziono.", "Not found."))
	})
	mux.HandleFunc("/", s.serveStatic)
	return securityHeaders(crossOriginProtection(mux))
}

// crossOriginProtection odrzuca zmieniające dane żądania z obcych stron (CSRF).
// Uzupełnia SameSite=Strict: chroni też formularze multipart (UPO i XML).
func crossOriginProtection(next http.Handler) http.Handler {
	cop := http.NewCrossOriginProtection()
	cop.SetDenyHandler(handler(func(http.ResponseWriter, *http.Request) error {
		return fail(http.StatusForbidden, "cross_origin",
			msg.T("Żądanie z innej strony zostało odrzucone.", "Cross-origin request rejected."))
	}))
	return cop.Handler(next)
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

// health sprawdza, czy serwer odpowiada i czy baza działa.
func (s *Server) health(w http.ResponseWriter, r *http.Request) error {
	if err := s.db.PingContext(r.Context()); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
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
	http.ServeFileFS(w, r, s.static, name) //nolint:gosec // G703: fs.FS osadzony w binarce, bez dostępu do dysku
}

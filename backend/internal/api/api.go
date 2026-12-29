// Package api zawiera handlery HTTP: logowanie, sesje, koszty i faktury.
package api

import (
	"cmp"
	"crypto/sha256"
	"database/sql"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"
	_ "time/tzdata" // strefa Europe/Warsaw także tam, gdzie system jej nie ma

	"github.com/k0wal45/fakturownik/internal/backup"
	"github.com/k0wal45/fakturownik/internal/ksef"
	"github.com/k0wal45/fakturownik/internal/msg"
	"github.com/k0wal45/fakturownik/internal/nbp"
	"github.com/k0wal45/fakturownik/internal/store"
	"github.com/k0wal45/fakturownik/internal/vies"
)

const maxBodyBytes = 16 << 10

type Config struct {
	DB           *sql.DB
	Password     string
	CookieSecure bool
	Static       fs.FS            // zbudowany frontend; nil = brak
	Now          func() time.Time // nil = time.Now
	Version      string
	NBPURL       string // puste = prawdziwe API
	VIESURL      string
	Ksef         ksef.Env
	Backup       *backup.Service
}

type Server struct {
	db           *sql.DB
	passwordHash [32]byte
	cookieSecure bool
	static       fs.FS
	now          func() time.Time
	limiter      *loginLimiter
	store        *store.Store
	nbp          *nbp.Client
	vies         *vies.Client
	version      string
	ksef         ksef.Env
	backup       *backup.Service
	zone         *time.Location
}

func New(cfg Config) (*Server, error) {
	zone, err := time.LoadLocation("Europe/Warsaw")
	if err != nil {
		return nil, err
	}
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
		store:        store.New(cfg.DB, now),
		nbp:          nbp.New(cmp.Or(cfg.NBPURL, nbp.BaseURL), now),
		vies:         vies.New(cmp.Or(cfg.VIESURL, vies.BaseURL)),
		version:      cfg.Version,
		ksef:         cfg.Ksef,
		backup:       cfg.Backup,
		zone:         zone,
	}, nil
}

// today to bieżąca data w Polsce (RRRR-MM-DD), niezależnie od strefy serwera.
func (s *Server) today() string { return s.now().In(s.zone).Format(time.DateOnly) }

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
	private("GET /api/summary", s.monthSummary)
	private("GET /api/summary/csv", s.summaryCSV)

	private("GET /api/dictionaries", s.dictionaries)
	private("GET /api/seller", s.getSeller)
	private("PUT /api/seller", s.putSeller)
	private("GET /api/contractors", s.listContractors)
	private("POST /api/contractors", s.createContractor)
	private("PUT /api/contractors/{id}", s.updateContractor)
	private("DELETE /api/contractors/{id}", s.deleteContractor)
	private("GET /api/nbp-rate", s.nbpRate)
	private("GET /api/vies", s.checkVIES)

	private("GET /api/invoices", s.listInvoices)
	private("POST /api/invoices", s.createInvoice)
	private("POST /api/invoices/preview", s.previewInvoice)
	private("GET /api/invoices/next-number", s.nextNumber)
	private("GET /api/invoices/{id}", s.getInvoice)
	private("PUT /api/invoices/{id}", s.updateInvoice)
	private("DELETE /api/invoices/{id}", s.deleteInvoice)
	private("GET /api/invoices/{id}/xml", s.invoiceXML)
	private("GET /api/invoices/{id}/preview/{lang}", s.previewPDF)
	private("POST /api/invoices/{id}/duplicate", s.duplicateInvoice)
	private("POST /api/invoices/{id}/ksef", s.addKsef)
	private("DELETE /api/invoices/{id}/ksef", s.removeKsef)
	private("GET /api/invoices/{id}/upo", s.invoiceUPO)
	private("POST /api/invoices/{id}/pdf", s.createPDF)
	private("GET /api/invoices/{id}/pdf/{lang}", s.invoicePDF)

	private("GET /api/backup", s.listBackups)
	private("GET /api/backup/download", s.downloadBackup)
	private("GET /api/backup/files/{name}", s.storedBackup)
	private("POST /api/backup/inspect", s.inspectBackup)
	private("POST /api/backup/restore", s.restoreBackup)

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

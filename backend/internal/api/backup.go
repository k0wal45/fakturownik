package api

import (
	"errors"
	"io"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"strconv"
	"time"

	"github.com/k0wal45/fakturownik/internal/backup"
	"github.com/k0wal45/fakturownik/internal/msg"
)

// transferTime zastępuje dla dużych plików krótkie limity czasu serwera z main.go.
const transferTime = 15 * time.Minute

type backupList struct {
	Items     []backup.Stored `json:"items"`
	Keep      int             `json:"keep"` // 0 = kopie dzienne wyłączone
	MaxUpload int64           `json:"maxUpload"`
}

func (s *Server) listBackups(w http.ResponseWriter, _ *http.Request) error {
	items, err := s.backup.List()
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, backupList{Items: items, Keep: s.backup.Keep, MaxUpload: backup.MaxUpload})
	return nil
}

// downloadBackup tworzy nową kopię i od razu ją wysyła. Na serwerze nic nie zostaje.
func (s *Server) downloadBackup(w http.ResponseWriter, r *http.Request) error {
	moreTime(w)
	name, f, done, err := s.backup.Download(r.Context())
	if err != nil {
		return backupError(err)
	}
	defer done()
	return sendZIP(w, name, f)
}

// storedBackup wysyła kopię zapisaną na serwerze.
func (s *Server) storedBackup(w http.ResponseWriter, r *http.Request) error {
	moreTime(w)
	name := r.PathValue("name")
	f, err := s.backup.Open(name)
	if errors.Is(err, fs.ErrNotExist) {
		return notFound(msg.T("Nie ma takiej kopii.", "No such backup."))
	}
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	return sendZIP(w, name, f)
}

func sendZIP(w http.ResponseWriter, name string, f fs.File) error {
	info, err := f.Stat()
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Header().Set("Content-Length", strconv.FormatInt(info.Size(), 10))
	if _, err := io.Copy(w, f); err != nil {
		log.Printf("wysyłanie kopii: %v", err)
	}
	return nil
}

// inspectBackup sprawdza wgrany plik i zwraca opis jego zawartości. Danych jeszcze nie zmienia.
func (s *Server) inspectBackup(w http.ResponseWriter, r *http.Request) error {
	// typ spoza prostych formularzy: obca strona nie wyśle go bez zgody serwera (CORS)
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/zip" {
		return fail(http.StatusUnsupportedMediaType, "unsupported_media_type",
			msg.T("Oczekiwano pliku ZIP.", "ZIP file expected."))
	}
	moreTime(w)
	preview, err := s.backup.Inspect(r.Context(), http.MaxBytesReader(w, r.Body, backup.MaxUpload))
	if err != nil {
		return backupError(err)
	}
	writeJSON(w, http.StatusOK, preview)
	return nil
}

func (s *Server) restoreBackup(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Token string `json:"token"`
	}
	if err := decodeJSON(w, r, &req, 1<<10); err != nil {
		return err
	}
	moreTime(w)
	saved, err := s.backup.Restore(r.Context(), req.Token)
	if err != nil {
		return backupError(err)
	}
	writeJSON(w, http.StatusOK, map[string]string{"saved": saved})
	return nil
}

func moreTime(w http.ResponseWriter) {
	c, deadline := http.NewResponseController(w), time.Now().Add(transferTime)
	if err := errors.Join(c.SetReadDeadline(deadline), c.SetWriteDeadline(deadline)); err != nil && !errors.Is(err, http.ErrNotSupported) {
		log.Printf("limit czasu: %v", err)
	}
}

func backupError(err error) error {
	var e *backup.Error
	var tooBig *http.MaxBytesError
	switch {
	case errors.As(err, &tooBig):
		return fail(http.StatusRequestEntityTooLarge, "too_large",
			msg.Tf("Plik jest za duży. Limit to %d MB.", "The file is too large. The limit is %d MB.", backup.MaxUpload>>20))
	case !errors.As(err, &e):
		return err
	case e.Code == "backup_busy" || e.Code == "backup_expired":
		return fail(http.StatusConflict, e.Code, e.Text)
	default:
		return fail(http.StatusUnprocessableEntity, e.Code, e.Text)
	}
}

package main

import (
	"bytes"
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/k0wal45/fakturownik/internal/api"
	"github.com/k0wal45/fakturownik/internal/backup"
	"github.com/k0wal45/fakturownik/internal/db"
	"github.com/k0wal45/fakturownik/internal/ksef"
	"github.com/k0wal45/fakturownik/internal/store"
	"github.com/k0wal45/fakturownik/internal/validate"
	"github.com/k0wal45/fakturownik/web"
)

type config struct {
	Password     string
	Port         string
	DBPath       string
	CookieSecure bool
	SeedFile     string
	Ksef         ksef.Env
	BackupDir    string
	BackupKeep   int
}

func loadConfig(getenv func(string) string) (config, error) {
	cfg := config{
		Password: getenv("APP_PASSWORD"),
		Port:     getenv("PORT"),
		DBPath:   getenv("DB_PATH"),
		SeedFile: getenv("SEED_FILE"),
	}
	if cfg.Password == "" {
		return cfg, errors.New("brak zmiennej APP_PASSWORD: ustaw hasło, bez niego aplikacja nie wystartuje")
	}
	if len(cfg.Password) < 8 {
		return cfg, errors.New("APP_PASSWORD musi mieć co najmniej 8 znaków")
	}
	if cfg.Port == "" {
		cfg.Port = "8473"
	}
	if p, err := strconv.Atoi(cfg.Port); err != nil || p < 1 || p > 65535 {
		return cfg, fmt.Errorf("nieprawidłowy PORT: %q", cfg.Port)
	}
	if cfg.DBPath == "" {
		cfg.DBPath = "data/app.db"
	}
	if v := getenv("COOKIE_SECURE"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return cfg, fmt.Errorf("nieprawidłowe COOKIE_SECURE: %q (użyj true lub false)", v)
		}
		cfg.CookieSecure = b
	}
	cfg.BackupDir = cmp.Or(getenv("BACKUP_DIR"), filepath.Join(filepath.Dir(cfg.DBPath), "backups"))
	keep, err := strconv.Atoi(cmp.Or(getenv("BACKUP_KEEP"), "14"))
	if err != nil || keep < 0 {
		return cfg, fmt.Errorf("nieprawidłowe BACKUP_KEEP: %q (liczba kopii, 0 wyłącza kopie dzienne)", getenv("BACKUP_KEEP"))
	}
	cfg.BackupKeep = keep
	env, err := ksef.NewEnv(getenv("KSEF_ENV"), getenv("KSEF_QR_BASE_URL"))
	if err != nil {
		return cfg, err
	}
	cfg.Ksef = env
	return cfg, nil
}

// version ustawiana przy budowaniu obrazu: -ldflags "-X main.version=..."
var version = "dev"

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		return err
	}
	// obraz distroless nie ma powłoki ani curla, więc Docker sprawdza zdrowie tą samą binarką
	if len(os.Args) == 2 && os.Args[1] == "healthcheck" {
		return healthcheck("http://127.0.0.1:" + cfg.Port + "/api/health")
	}
	if err := validate.Ready(); err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	conn, err := db.Open(ctx, cfg.DBPath)
	if err != nil {
		return err
	}
	defer conn.Close()

	if err := seed(ctx, conn, cfg.SeedFile); err != nil {
		return err
	}
	backups, err := backup.New(backup.Config{DB: conn, Dir: cfg.BackupDir, Keep: cfg.BackupKeep, AppVersion: version, KsefEnv: cfg.Ksef.Name})
	if err != nil {
		return err
	}
	app, err := api.New(api.Config{
		Backup:       backups,
		DB:           conn,
		Password:     cfg.Password,
		CookieSecure: cfg.CookieSecure,
		Static:       web.FS(),
		Version:      version,
		Ksef:         cfg.Ksef,
	})
	if err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           app.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	// kopia dzienna musi się skończyć, zanim zamkniemy bazę
	daily, stopDaily := context.WithCancel(ctx)
	var jobs sync.WaitGroup
	jobs.Go(func() { backups.Daily(daily) })
	defer jobs.Wait()
	defer stopDaily()

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("zamykanie serwera: %v", err)
		}
	}()

	log.Printf("fakturownik %s nasłuchuje na :%s (baza: %s, Secure cookie: %v, KSeF: %s)", version, cfg.Port, cfg.DBPath, cfg.CookieSecure, cfg.Ksef.Name)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// seed wczytuje dane startowe do nowej bazy. Brak pliku to nie błąd: profil
// firmy można też wpisać w aplikacji.
func seed(ctx context.Context, conn *sql.DB, path string) error {
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path) //nolint:gosec // ścieżka pochodzi z konfiguracji serwera
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	loaded, err := store.New(conn, time.Now).Seed(ctx, bytes.NewReader(data))
	if loaded {
		log.Printf("wczytano dane startowe z %s", path)
	}
	return err
}

func healthcheck(url string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("healthcheck: status %d", resp.StatusCode)
	}
	return nil
}

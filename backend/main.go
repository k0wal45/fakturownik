package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/k0wal45/fakturownik/internal/api"
	"github.com/k0wal45/fakturownik/internal/db"
	"github.com/k0wal45/fakturownik/web"
)

type config struct {
	Password     string
	Port         string
	DBPath       string
	CookieSecure bool
}

func loadConfig(getenv func(string) string) (config, error) {
	cfg := config{
		Password: getenv("APP_PASSWORD"),
		Port:     getenv("PORT"),
		DBPath:   getenv("DB_PATH"),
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
	return cfg, nil
}

func main() {
	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		log.Fatal(err)
	}
	conn, err := db.Open(cfg.DBPath)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	srv := &http.Server{
		Addr: ":" + cfg.Port,
		Handler: api.New(api.Config{
			DB:           conn,
			Password:     cfg.Password,
			CookieSecure: cfg.CookieSecure,
			Static:       web.FS(),
		}).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(shutdownCtx)
	}()

	log.Printf("fakturownik nasłuchuje na :%s (baza: %s, Secure cookie: %v)", cfg.Port, cfg.DBPath, cfg.CookieSecure)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

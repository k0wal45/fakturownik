package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestConfigRequiresPassword(t *testing.T) {
	if _, err := loadConfig(env(nil)); err == nil {
		t.Fatal("brak APP_PASSWORD powinien zatrzymać start")
	}
	if _, err := loadConfig(env(map[string]string{"APP_PASSWORD": "krotkie"})); err == nil {
		t.Fatal("za krótkie hasło powinno zatrzymać start")
	}
}

func TestConfigDefaults(t *testing.T) {
	cfg, err := loadConfig(env(map[string]string{"APP_PASSWORD": "dlugie-haslo"}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != "8473" || cfg.DBPath != "data/app.db" || cfg.CookieSecure {
		t.Fatalf("złe wartości domyślne: %+v", cfg)
	}
}

func TestConfigCookieSecure(t *testing.T) {
	cfg, err := loadConfig(env(map[string]string{"APP_PASSWORD": "dlugie-haslo", "COOKIE_SECURE": "true"}))
	if err != nil || !cfg.CookieSecure {
		t.Fatalf("COOKIE_SECURE=true: %+v %v", cfg, err)
	}
	if _, err := loadConfig(env(map[string]string{"APP_PASSWORD": "dlugie-haslo", "COOKIE_SECURE": "tak"})); err == nil {
		t.Fatal("niepoprawne COOKIE_SECURE powinno dać błąd")
	}
	if _, err := loadConfig(env(map[string]string{"APP_PASSWORD": "dlugie-haslo", "PORT": "99999"})); err == nil {
		t.Fatal("niepoprawny PORT powinien dać błąd")
	}
}

func TestConfigBackup(t *testing.T) {
	load := func(dir, keep string) (config, error) {
		return loadConfig(env(map[string]string{"APP_PASSWORD": "dlugie-haslo", "DB_PATH": "/data/app.db", "BACKUP_DIR": dir, "BACKUP_KEEP": keep}))
	}
	if cfg, err := load("", ""); err != nil || filepath.ToSlash(cfg.BackupDir) != "/data/backups" || cfg.BackupKeep != 14 {
		t.Fatalf("wartości domyślne: %+v %v", cfg, err)
	}
	if cfg, err := load("/kopie", "0"); err != nil || cfg.BackupDir != "/kopie" || cfg.BackupKeep != 0 {
		t.Fatalf("własne ustawienia: %+v %v", cfg, err)
	}
	for _, keep := range []string{"-1", "dwa"} {
		if _, err := load("", keep); err == nil {
			t.Errorf("BACKUP_KEEP=%s powinno dać błąd", keep)
		}
	}
}

func TestConfigKsef(t *testing.T) {
	load := func(name, base string) (config, error) {
		return loadConfig(env(map[string]string{"APP_PASSWORD": "dlugie-haslo", "KSEF_ENV": name, "KSEF_QR_BASE_URL": base}))
	}
	if cfg, err := load("", ""); err != nil || cfg.Ksef.Name != "prod" {
		t.Fatalf("domyślnie środowisko produkcyjne: %+v %v", cfg.Ksef, err)
	}
	if cfg, err := load("test", "https://qr.example/"); err != nil || cfg.Ksef.QRBase != "https://qr.example" {
		t.Fatalf("własny adres: %+v %v", cfg.Ksef, err)
	}
	if _, err := load("produkcja", ""); err == nil {
		t.Fatal("nieznane środowisko powinno zatrzymać start")
	}
	if _, err := load("prod", "http://qr.example"); err == nil {
		t.Fatal("adres bez https powinien zatrzymać start")
	}
}

func TestHealthcheck(t *testing.T) {
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) }))
	defer srv.Close()
	if err := healthcheck(srv.URL); err != nil {
		t.Fatalf("zdrowy serwer: %v", err)
	}
	status = http.StatusInternalServerError
	if err := healthcheck(srv.URL); err == nil {
		t.Fatal("status 500 powinien być błędem")
	}
}

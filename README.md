# Fakturownik — ewidencja kosztów dla JDG

Minimalna aplikacja (MVP) do zapisywania kosztów firmy, uruchamiana na własnym serwerze.

- logowanie jednym hasłem (`APP_PASSWORD`)
- lista kosztów z wybranego miesiąca i ich suma
- dodawanie (data, opis, kategoria, kwota brutto) i usuwanie
- interfejs po polsku, działa też na telefonie

Backend w Go (`net/http`, SQLite przez `modernc.org/sqlite`, bez CGO), frontend w React + TypeScript + Vite.
Całość to **jeden obraz Dockera**: Go serwuje API i zbudowany frontend.
Aplikacja słucha na porcie **8473**.

```
backend/                 serwer Go
  main.go                konfiguracja ze zmiennych środowiskowych, start serwera
  internal/db/           otwieranie bazy i migracje
  internal/api/          handlery HTTP, sesje, limit logowań, testy API
  web/                   osadzenie zbudowanego frontendu (go:embed)
frontend/                React + Vite
Dockerfile               budowanie wieloetapowe
compose.yaml             uruchomienie lokalne (budowa obrazu)
compose.prod.yaml        serwer (obraz z ghcr.io)
.github/workflows/       publikacja obrazu po tagu v*
```

## Konfiguracja

| Zmienna         | Domyślnie      | Opis |
|-----------------|----------------|------|
| `APP_PASSWORD`  | — (wymagana)   | Hasło logowania, min. 8 znaków. Bez niej aplikacja nie wystartuje. |
| `COOKIE_SECURE` | `false`        | `true`, gdy aplikacja jest dostępna przez HTTPS. |
| `HOST_PORT`     | `8473`         | Port na hoście w plikach compose. |
| `IMAGE`         | `ghcr.io/k0wal45/fakturownik:latest` | Obraz w `compose.prod.yaml`. |
| `PORT`          | `8473`         | Port wewnątrz kontenera (zwykle nie ruszaj). |
| `DB_PATH`       | `data/app.db` (w kontenerze `/data/app.db`) | Plik bazy. |

Skopiuj `.env.example` do `.env` i ustaw hasło. Plik `.env` jest w `.gitignore`.

---

## Uruchomienie na Windowsie

Wymagania: [Go 1.26+](https://go.dev/dl/), [Node.js 24+](https://nodejs.org/), [Docker Desktop](https://www.docker.com/products/docker-desktop/).

### Tryb programistyczny (z przeładowaniem frontendu)

Dwa okna PowerShella.

Backend:
```powershell
cd backend
$env:APP_PASSWORD = "moje-haslo-dev"
go run .
```
Baza powstanie w `backend\data\app.db`.

Frontend:
```powershell
cd frontend
npm install
npm run dev
```
Otwórz http://localhost:5173. Vite przekazuje `/api` do `localhost:8473`.

### Testy

```powershell
cd backend
go test ./...
cd ..\frontend
npm run typecheck
```

### Całość w Dockerze (tak jak na serwerze)

```powershell
Copy-Item .env.example .env   # i ustaw APP_PASSWORD
docker compose up --build
```
Otwórz http://localhost:8473.

---

## Wydanie nowej wersji

Obraz buduje i publikuje GitHub Actions (`.github/workflows/release.yml`) po wypchnięciu tagu `v*`:

```powershell
git tag v1.0.0
git push origin v1.0.0
```

Powstaną tagi obrazu `ghcr.io/k0wal45/fakturownik:v1.0.0`, `:1.0` i `:latest` dla `linux/amd64` i `linux/arm64`.
Testy Go uruchamiają się podczas budowania obrazu, więc wydanie z czerwonymi testami się nie opublikuje.

---

## Wdrożenie na serwer

Na serwerze potrzebny jest tylko Docker z wtyczką Compose.

1. Katalog aplikacji:
   ```bash
   sudo mkdir -p /opt/fakturownik && cd /opt/fakturownik
   ```
2. Skopiuj tam z repozytorium `compose.prod.yaml`, zapisany jako `compose.yaml` (wtedy wszystkie polecenia
   `docker compose` działają bez `-f`), np. z Windowsa:
   ```powershell
   scp compose.prod.yaml uzytkownik@serwer:/opt/fakturownik/compose.yaml
   ```
3. Utwórz `/opt/fakturownik/.env` (wzór w `.env.example`) i ogranicz do niego dostęp:
   ```bash
   chmod 600 .env
   ```
4. **Repozytorium jest prywatne, więc obraz w GHCR też.** Zaloguj serwer do GHCR tokenem
   (GitHub → Settings → Developer settings → Personal access tokens → *classic*, uprawnienie tylko `read:packages`):
   ```bash
   echo "<TOKEN>" | docker login ghcr.io -u k0wal45 --password-stdin
   ```
   Jeśli ustawisz pakiet jako publiczny (GitHub → Packages → fakturownik → Package settings), ten krok odpada.
5. Start:
   ```bash
   docker compose up -d
   docker compose logs -f
   ```
   Aplikacja: `http://<adres-serwera>:8473`.

Dane leżą w nazwanym wolumenie `fakturownik-data` (w kontenerze `/data`). Ten sam wolumen jest używany w
`compose.yaml` i `compose.prod.yaml`, więc `docker compose down`, aktualizacja czy zmiana obrazu go nie usuwają.
**Nie używaj `docker compose down -v`** — to kasuje wolumen razem z bazą.

Kontener działa jako użytkownik bez uprawnień roota (UID 65532) na obrazie distroless bez powłoki.

### HTTPS / reverse proxy

Po wystawieniu aplikacji przez reverse proxy z certyfikatem (Caddy, Traefik, Nginx Proxy Manager) ustaw w `.env`
`COOKIE_SECURE=true` i wykonaj `docker compose up -d`.
Uwaga: limit prób logowania (5 nieudanych na 15 minut) liczony jest według adresu IP połączenia, więc za proxy
wszyscy klienci dzielą jeden limit. Dla aplikacji jednoosobowej to akceptowalne.

---

## Automatyczne aktualizacje (cron)

```bash
sudo crontab -e
```
```cron
# codziennie o 4:00 pobierz nowy obraz i uruchom go, jeśli się zmienił
0 4 * * * (cd /opt/fakturownik && docker compose pull -q && docker compose up -d && docker image prune -f) >> /var/log/fakturownik-update.log 2>&1
```

`docker compose up -d` odtwarza kontener tylko wtedy, gdy obraz się zmienił. Migracje bazy uruchamiają się
przy starcie automatycznie i nigdy nie kasują danych.

Jeśli wolisz kontrolować aktualizacje, przypnij wersję w `.env` — cron wtedy nic nie zmieni, dopóki jej nie podbijesz:
```
IMAGE=ghcr.io/k0wal45/fakturownik:v1.0.0
```
albo `IMAGE=ghcr.io/k0wal45/fakturownik:1.0` (tylko poprawki w ramach 1.0).

---

## Backup

Baza to jeden plik SQLite w wolumenie. Najprostszy spójny backup: zatrzymać aplikację na kilka sekund,
spakować wolumen, uruchomić ją ponownie.

`/opt/fakturownik/backup.sh`:
```bash
#!/bin/sh
set -eu
cd /opt/fakturownik
mkdir -p backups
docker compose stop app
docker run --rm -v fakturownik-data:/data:ro -v "$PWD/backups":/backup alpine \
  tar czf "/backup/fakturownik-$(date +%F-%H%M).tar.gz" -C /data .
docker compose start app
# zostaw kopie z ostatnich 30 dni
find backups -name 'fakturownik-*.tar.gz' -mtime +30 -delete
```
```bash
chmod +x /opt/fakturownik/backup.sh
```
Cron (przed aktualizacją):
```cron
30 3 * * * /opt/fakturownik/backup.sh >> /var/log/fakturownik-backup.log 2>&1
```

Kopie trzymane na tym samym dysku nie chronią przed jego awarią — kopiuj katalog `backups/` także gdzie indziej
(NAS, rclone, drugi serwer).

### Odtwarzanie

```bash
cd /opt/fakturownik
docker compose stop app
docker run --rm -v fakturownik-data:/data -v "$PWD/backups":/backup alpine \
  sh -c 'rm -rf /data/* && tar xzf /backup/fakturownik-2026-12-28-0330.tar.gz -C /data && chown -R 65532:65532 /data'
docker compose start app
```

---

## API

Wszystkie odpowiedzi to JSON, kwoty w **groszach** (liczby całkowite). Błędy: `{"error": "komunikat"}`.

| Metoda i ścieżka            | Opis |
|-----------------------------|------|
| `POST /api/login`           | `{"password": "..."}` → `204` + ciasteczko sesji; `401` złe hasło; `429` po 5 nieudanych próbach w 15 min |
| `POST /api/logout`          | `204`, unieważnia sesję |
| `GET /api/costs?month=RRRR-MM` | `{"month", "items": [...], "total", "categories"}`; bez `month` — bieżący miesiąc |
| `POST /api/costs`           | `{"date": "RRRR-MM-DD", "description", "category", "amount"}` → `201` |
| `DELETE /api/costs/{id}`    | `204`; `404` gdy nie istnieje |

Sesja: ciasteczko `HttpOnly`, `SameSite=Strict`, ważne 30 dni, w bazie przechowywany jest tylko skrót SHA-256 tokenu.

## Zmiany schematu bazy

Migracje są w `backend/internal/db/db.go` (lista `migrations`). Każda nowa zmiana to **nowy wpis na końcu listy**;
istniejących wpisów nie wolno edytować ani usuwać. Wersja schematu zapisywana jest w tabeli `schema_migrations`.

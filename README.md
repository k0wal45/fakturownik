# Fakturownik — faktury KSeF i koszty dla JDG

Aplikacja na własny serwer dla jednoosobowej firmy. Zamienia formularz na plik XML zgodny ze strukturą FA(3),
a po nadaniu numeru KSeF tworzy PDF dla nabywcy z kodem QR. Nie łączy się z API KSeF: plik wysyłasz sam
w Aplikacji Podatnika KSeF.

- 7 scenariuszy: usługi dla firmy z UE (odwrotne obciążenie), krajowa z VAT, krajowa ze zwolnieniem, usługi poza UE,
  krajowe odwrotne obciążenie, WDT, eksport towarów
- każdy XML przechodzi walidację oficjalnego XSD Ministerstwa Finansów, zanim da się go pobrać
- kurs NBP z ostatniego dnia roboczego przed wykonaniem usługi (albo wystawieniem, gdy tak każe ustawa), sprawdzanie numerów VAT w VIES;
  kurs jest zapisany przy każdej fakturze w obcej walucie, a jej strona pokazuje go razem z kwotą w złotych
- PDF po angielsku, polsku i czesku, także dwujęzyczny z polskim; kwoty wszędzie w zapisie `1 920,00`
- kurs i przeliczenie na złote na wybranych wersjach PDF, np. tylko na polskiej; wybór jest pamiętany dla kontrahenta
- historia faktur, wersje robocze, „Wystaw podobną”, zapisani kontrahenci
- ewidencja kosztów w osobnej zakładce
- podsumowanie miesiąca: przychód, dane do VAT-UE z terminem złożenia, koszty i dochód, eksport do CSV
- kopia zapasowa do pobrania jednym przyciskiem, przywracanie z niej i automatyczne kopie dzienne na serwerze
- interfejs po polsku i angielsku, działa też na telefonie; logowanie jednym hasłem (`APP_PASSWORD`)

Backend w Go (`net/http`, SQLite przez `modernc.org/sqlite`, bez CGO), frontend w React + TypeScript + Vite.
Całość to **jeden obraz Dockera** na porcie **8473**: Go serwuje API i zbudowany frontend.

## Jak wystawić fakturę

1. **Moja firma**: uzupełnij dane sprzedawcy (raz).
2. **Nowa faktura**: wybierz scenariusz, nabywcę i pozycje, kliknij **Generuj XML**.
   Sprawdź fakturę przyciskiem **Podgląd** (otwiera się w nowej karcie, ma znak wodny) i pobierz plik XML.
3. Wyślij plik do KSeF w [Aplikacji Podatnika](https://ap.ksef.mf.gov.pl):
   **Wczytaj fakturę** → **Dodaj plik** → **Wystaw fakturę**.
   Nie klikaj **Edytuj** i nie zmieniaj pliku: kod QR zawiera jego skrót SHA-256 i po zmianie przestałby pasować.
4. Skopiuj numer z kolumny „Nr KSeF” na liście faktur (albo pobierz UPO w formacie XML), wróć do Fakturownika
   i kliknij **Wpisz numer KSeF**. Z wgranego UPO aplikacja sama odczyta numer i sprawdzi, czy KSeF przyjął ten sam plik.
5. Wybierz język i kliknij **Utwórz PDF**.

Przy obcej walucie w formularzu faktury zaznaczasz, na których PDF-ach ma być kurs i przeliczenie na złote: w języku obcym,
na polskim, na obu albo na żadnym. Przed utworzeniem PDF możesz to jeszcze zmienić. Przy polskim VAT kurs i VAT
w złotych są na każdym PDF, bo wymaga tego ustawa.

Jeśli faktura w KSeF różni się od pliku z aplikacji, pobierz jej XML z KSeF i wgraj go razem z numerem.
Kod QR i PDF powstaną wtedy z tego pliku.

Faktura **poza KSeF** (pole wyboru w formularzu) pomija kroki 3 i 4, a PDF nie ma numeru KSeF ani kodu QR.
Od 1.01.2027 KSeF jest obowiązkowy: przy takiej dacie wystawienia aplikacja ostrzega i przed utworzeniem PDF prosi o potwierdzenie.

### Najpierw środowisko testowe

Ustaw `KSEF_ENV=test`: linki i kody QR będą prowadzić do [testowej Aplikacji Podatnika](https://ap-test.ksef.mf.gov.pl).
**Używaj tam tylko fikcyjnych danych**: MF zabrania wysyłania prawdziwych, a dane testowe widzą też inni.

1. Uruchom aplikację na osobnej, pustej bazie z `KSEF_ENV=test` i `SEED_FILE` wskazującym `seed.example.json`.
2. W **Moja firma** wpisz losowy NIP z poprawną sumą kontrolną, na który logujesz się w środowisku testowym.
3. Przejdź kroki 2–5 powyżej.

## Ograniczenia

- tylko faktury podstawowe (`VAT`): bez korekt, zaliczkowych, rozliczeniowych i uproszczonych
- bez wysyłki przez API KSeF, trybu offline i certyfikatów KSeF
- bez procedury marży, nowych środków transportu, rabatów, załączników i dodatkowych podmiotów (`Podmiot3`)
- jeden sprzedawca, jeden użytkownik
- waluty: PLN, EUR, USD, CZK, GBP, CHF

Wszystkie strony i pola formularzy: [docs/FRONTEND.md](docs/FRONTEND.md).
Uzasadnienie decyzji i rozbieżności z dokumentacją MF: [docs/DECISIONS.md](docs/DECISIONS.md).
Aplikacja nie jest poradą podatkową: stawkę i podstawę prawną wybierasz Ty.

## Układ repozytorium

```
backend/                 serwer Go
  main.go                konfiguracja ze zmiennych środowiskowych, start serwera
  internal/model/        dane faktury, słowniki, walidacja
  internal/calc/         kwoty (liczby dziesiętne, bez float)
  internal/fa3/          struktury FA(3): zapis i odczyt XML
  internal/validate/     walidacja względem oficjalnego XSD
  internal/ksef/         skrót, link QR, numer KSeF, UPO
  internal/pdf/          wizualizacja PDF i jej tłumaczenia
  internal/nbp/, vies/   kursy NBP, numery VAT UE
  internal/summary/      podsumowanie miesiąca i jego CSV
  internal/workdays/     dni robocze i polskie święta
  internal/msg/          komunikaty po polsku i angielsku
  internal/store/, db/   SQLite i migracje
  internal/backup/       kopie zapasowe i przywracanie
  internal/api/          handlery HTTP, sesje, limit logowań
  web/                   osadzenie zbudowanego frontendu (go:embed)
frontend/                React + Vite
  src/ui/                elementy interfejsu: przycisk, pole, tabela, okno, stronicowanie…
  src/components/        części wspólne dla stron, w tym nawigacja
  src/pages/             strony, każda w swoim folderze razem z testem
  src/lib/               daty, kwoty, walidacja formularzy, adresy stron
  src/i18n/              teksty po polsku i angielsku
  src/styles.css         kolory, pismo i zwykłe znaczniki; reszta stylów leży w *.module.css obok komponentów
docs/ksef/               schematy XSD i przykłady MF, używane w testach
docs/DECISIONS.md        decyzje i odstępstwa
docs/FRONTEND.md         strony, pola i przyciski interfejsu
docs/ROADMAP.md          plany na kolejne wersje
seed.example.json        wzór danych startowych
Dockerfile               budowanie wieloetapowe z testami
compose.yaml             uruchomienie lokalne (budowa obrazu)
compose.prod.yaml        serwer (obraz z ghcr.io)
.github/workflows/       publikacja obrazu po tagu v*
```

## Konfiguracja

| Zmienna         | Domyślnie      | Opis |
|-----------------|----------------|------|
| `APP_PASSWORD`  | — (wymagana)   | Hasło logowania, min. 8 znaków. Bez niej aplikacja nie wystartuje. |
| `COOKIE_SECURE` | `false`        | `true`, gdy aplikacja jest dostępna przez HTTPS. |
| `KSEF_ENV`      | `prod`         | `prod`, `demo` albo `test`: adres w kodzie QR i link do Aplikacji Podatnika. |
| `KSEF_QR_BASE_URL` | zależnie od `KSEF_ENV` | Inny adres usługi weryfikacji (tylko `https`). Zwykle niepotrzebne. |
| `SEED_FILE`     | — (w `compose.yaml` `/seed/seed.json`) | Dane startowe do pustej bazy. |
| `BACKUP_DIR`    | `backups` obok bazy (w Dockerze `/data/backups`) | Katalog automatycznych kopii. |
| `BACKUP_KEEP`   | `14`           | Ile kopii dziennych (i osobno sprzed przywracania) zostawiać. `0` wyłącza kopie dzienne i kasowanie starych. |
| `HOST_PORT`     | `8473`         | Port na hoście w plikach compose. |
| `IMAGE`         | `ghcr.io/k0wal45/fakturownik:latest` | Obraz w `compose.prod.yaml`. |
| `PORT`          | `8473`         | Port wewnątrz kontenera (zwykle nie ruszaj). |
| `DB_PATH`       | `data/app.db` (w kontenerze `/data/app.db`) | Plik bazy. |

Skopiuj `.env.example` do `.env` i ustaw hasło. Plik `.env` jest w `.gitignore`.

### Dane startowe

Zamiast wpisywać dane firmy w aplikacji, możesz skopiować `seed.example.json` do `seed/seed.json` i uzupełnić.
Plik jest wczytywany **tylko do pustej bazy**, a katalog `seed/` jest ignorowany przez gita i nie trafia do obrazu.
Działa to z `compose.yaml`. `compose.prod.yaml` nie używa tego pliku: na serwerze wpisz dane w aplikacji.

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

### Testy i lintery

```powershell
cd backend
go test ./...
golangci-lint run
cd ..\frontend
npm run lint
npm test
```
Porównanie walidatora XSD z libxml2 uruchamia się, gdy w systemie jest `xmllint`; przy budowaniu obrazu jest obowiązkowe.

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
Testy (Go i frontend) oraz ESLint uruchamiają się podczas budowania obrazu, więc wydanie z czerwonymi testami się nie opublikuje.

Po **pierwszym** wydaniu sprawdź, czy pakiet jest publiczny: GitHub → profil → Packages → fakturownik →
Package settings → *Change visibility* → Public. Wystarczy to zrobić raz.

---

## Wdrożenie na serwer

Na serwerze potrzebny jest tylko Docker z wtyczką Compose.

1. Katalog aplikacji:
   ```bash
   sudo mkdir -p /opt/fakturownik && sudo chown "$USER" /opt/fakturownik && cd /opt/fakturownik
   ```
2. Skopiuj tam z repozytorium `compose.prod.yaml`, zapisany jako `compose.yaml` (wtedy wszystkie polecenia
   `docker compose` działają bez `-f`), np. z Windowsa:
   ```powershell
   scp compose.prod.yaml uzytkownik@serwer:/opt/fakturownik/compose.yaml
   ```
3. Utwórz `/opt/fakturownik/.env` (wzór w `.env.example`: hasło i środowisko KSeF) i ogranicz do niego dostęp:
   ```bash
   chmod 600 .env
   ```
4. Start (obraz jest publiczny, logowanie do `ghcr.io` nie jest potrzebne):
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

W Nginx dopisz w bloku `location`:
```nginx
proxy_set_header Host $http_host;
client_max_body_size 200m;
```

- `Host`: aplikacja odrzuca żądania z obcych stron, porównując adres w przeglądarce z tym nagłówkiem, a Nginx domyślnie
  go podmienia. Bez tej linii logowanie po zwykłym HTTP kończy się błędem „Żądanie z innej strony zostało odrzucone”.
- `client_max_body_size`: przywracanie kopii wysyła plik do 200 MB, a Nginx domyślnie przyjmuje 1 MB.
  Inne proxy też mogą mieć niższy limit.

---

## Aktualizacja

Najpierw przygotuj skrypt `backup.sh` z [następnego rozdziału](#backup). Ręcznie:

```bash
cd /opt/fakturownik
./backup.sh && docker compose pull && docker compose up -d
```

Automatycznie (`sudo crontab -e`):
```cron
# codziennie o 4:00: backup, a jeśli się udał, pobranie nowego obrazu i uruchomienie go
0 4 * * * (cd /opt/fakturownik && ./backup.sh && docker compose pull -q && docker compose up -d && docker image prune -f) >> /var/log/fakturownik-update.log 2>&1
```

`docker compose up -d` odtwarza kontener tylko wtedy, gdy zmienił się obraz albo konfiguracja. Migracje bazy
uruchamiają się przy starcie automatycznie i nie kasują danych.

Aktualizacja pobiera sam obraz. `compose.yaml` i `.env` na serwerze zostają takie, jakie były, i dalej działają,
ale nowe ustawienia (np. zaostrzone uprawnienia kontenera albo `KSEF_ENV`) musisz przenieść sam: skopiuj ponownie
`compose.prod.yaml` i porównaj `.env` z `.env.example`.

Jeśli wolisz kontrolować aktualizacje, przypnij wersję w `.env`. Cron nic wtedy nie zmieni, dopóki jej nie podbijesz:
```
IMAGE=ghcr.io/k0wal45/fakturownik:v1.0.0
```
albo `IMAGE=ghcr.io/k0wal45/fakturownik:1.0` (tylko poprawki w ramach 1.0).

### Powrót do starszej wersji

Nowa wersja może zmienić schemat bazy, a starsza takiej bazy nie otworzy (w logu: „baza ma wersję schematu…”).
Ustaw w `.env` starszy obraz w `IMAGE` i [odtwórz](#odtwarzanie) kopię sprzed aktualizacji. Dane wpisane po niej przepadną.

---

## Backup

Wszystko (koszty, faktury, pliki XML, UPO i PDF) jest w jednym pliku SQLite w wolumenie. Kopię zrobisz na dwa sposoby.
W żadnej nie ma pliku `.env`, zachowaj go osobno.

### W aplikacji

Strona **Kopia zapasowa** pobiera plik `fakturownik-backup-RRRR-MM-DD-HHMM.zip`. Zawiera spójny zrzut bazy (`app.db`),
osobne pliki XML, UPO i PDF oraz `manifest.json` z wersją i sumami SHA-256. Na tej samej stronie przywrócisz dane
z takiego pliku. Plik **nie jest zaszyfrowany** i zawiera dane kontrahentów.

Serwer sam zapisuje taką kopię raz dziennie w `/data/backups` i zostawia 14 najnowszych (`BACKUP_KEEP`). Kopię obecnych
danych robi też przed każdym przywracaniem. Te pliki leżą na tym samym dysku co baza, więc nie zastępują kopii poza serwerem.

Strona przyjmuje pliki do 200 MB (około 1700 faktur z dwoma PDF-ami). Większą kopię, albo gdy aplikacja nie startuje,
przywrócisz ręcznie:

```bash
cd /opt/fakturownik
unzip -o fakturownik-backup-2026-12-29-1200.zip app.db
docker compose stop app
docker run --rm -v fakturownik-data:/data -v "$PWD":/kopia:ro alpine sh -c \
  "rm -f /data/app.db* && cp /kopia/app.db /data/app.db && chown 65532:65532 /data/app.db"
docker compose up -d && rm app.db
```

### Skrypt na serwerze

Potrzebny do automatycznej aktualizacji. Zatrzymuje aplikację na kilka sekund, pakuje wolumen i uruchamia ją ponownie.
Pomija `/data/backups`, bo inaczej każde archiwum zawierałoby wszystkie kopie dzienne.

`/opt/fakturownik/backup.sh`:
```bash
#!/bin/sh
set -eu
cd /opt/fakturownik
# kopie zawierają dane kontrahentów
mkdir -p backups && chmod 700 backups
PLIK="fakturownik-$(date +%F-%H%M).tar.gz"
# aplikacja ma wstać także wtedy, gdy pakowanie się nie uda
trap 'docker compose start app' EXIT
docker compose stop app
docker run --rm -v fakturownik-data:/data:ro -v "$PWD/backups":/backup alpine sh -c \
  "tar czf /backup/niepelny.tmp --exclude=./backups -C /data . && mv /backup/niepelny.tmp /backup/$PLIK"
# zostaw kopie z ostatnich 30 dni
find backups -name 'fakturownik-*.tar.gz' -mtime +30 -delete
```
```bash
chmod +x /opt/fakturownik/backup.sh
```

Automatyczna aktualizacja robi backup sama. Jeśli jej nie używasz, dodaj do crona samą kopię:
```cron
0 4 * * * /opt/fakturownik/backup.sh >> /var/log/fakturownik-backup.log 2>&1
```

Kopie trzymane na tym samym dysku nie chronią przed jego awarią — kopiuj katalog `backups/` także gdzie indziej
(NAS, rclone, drugi serwer).

### Odtwarzanie

Dotyczy archiwum `.tar.gz` ze skryptu. Zastępuje **całą** obecną bazę. Na nowym serwerze najpierw przejdź [wdrożenie](#wdrożenie-na-serwer) i skopiuj
kopię do `/opt/fakturownik/backups`.

```bash
cd /opt/fakturownik
PLIK=fakturownik-2026-12-28-0330.tar.gz   # wybierz z: ls backups
docker compose stop app
# baza jest kasowana dopiero, gdy archiwum da się w całości odczytać
docker run --rm -v fakturownik-data:/data -v "$PWD/backups":/backup:ro alpine sh -c \
  "tar tzf /backup/$PLIK >/dev/null && rm -f /data/app.db* && tar xzf /backup/$PLIK -C /data && chown -R 65532:65532 /data"
docker compose up -d
```

Kopię ze starszej wersji można odtworzyć pod nowszą: migracja uruchomi się przy starcie. Tak samo działa plik ZIP
ze strony Kopia zapasowa. Kopii z nowszej wersji starsza aplikacja nie przyjmie.

---

## API

Odpowiedzi to JSON. Kwoty faktur są tekstem (`"1920.00"`), kwoty kosztów liczbą całkowitą w groszach.
Język komunikatów wybiera nagłówek `Accept-Language` (`pl`, `en`). Błędy mają jeden format:

```json
{ "error": { "code": "validation_failed", "message": "…", "fields": { "buyer.nrVatUE": "…" }, "details": ["…"] } }
```

| Metoda i ścieżka | Opis |
|---|---|
| `GET /api/health` | stan aplikacji (bez logowania) |
| `POST /api/login`, `POST /api/logout` | `{"password"}` → `204` i ciasteczko; `429` po 5 nieudanych próbach w 15 min |
| `GET /api/dictionaries` | scenariusze, stawki, waluty, jednostki, kraje, języki PDF, środowisko KSeF |
| `GET`, `PUT /api/seller` | dane firmy |
| `GET`, `POST /api/contractors`, `PUT`, `DELETE /api/contractors/{id}` | kontrahenci |
| `GET /api/nbp-rate?currency=EUR&date=RRRR-MM-DD` | średni kurs z ostatniej tabeli przed podanym dniem |
| `GET /api/vies?country=CZ&number=…` | sprawdzenie numeru VAT UE |
| `POST /api/invoices/preview` | kwoty, błędy i ostrzeżenia bez zapisu |
| `GET /api/invoices/next-number?date=RRRR-MM-DD` | propozycja numeru `{nr}/{MM}/{RRRR}` |
| `GET`, `POST /api/invoices` | lista; wystawienie (`?draft=true` zapisuje wersję roboczą bez sprawdzania) |
| `GET`, `PUT`, `DELETE /api/invoices/{id}` | szczegóły; zmiana i usunięcie tylko bez numeru KSeF |
| `GET /api/invoices/{id}/xml` | obowiązujący plik XML, bajt w bajt |
| `GET /api/invoices/{id}/preview/{lang}` | podgląd pliku XML jako PDF ze znakiem wodnym, bez zapisu |
| `POST /api/invoices/{id}/ksef` | `multipart/form-data`: `ksefNumber`, opcjonalnie pliki `upo` i `xml` |
| `DELETE /api/invoices/{id}/ksef` | cofnięcie wpisania numeru |
| `GET /api/invoices/{id}/upo` | zapisane UPO |
| `POST /api/invoices/{id}/pdf` | `{"languages": ["en"], "bilingual": false, "includePolish": true, "plnConversion": ["pl"], "outsideConfirmed": false}`; `plnConversion` to nazwy plików z przeliczeniem na złote |
| `GET /api/invoices/{id}/pdf/{lang}` | plik, np. `en`, `pl`, `cs`, `en-pl` |
| `POST /api/invoices/{id}/duplicate` | wersja robocza z nowym numerem i datami |
| `GET /api/costs?month=RRRR-MM`, `POST /api/costs`, `DELETE /api/costs/{id}` | ewidencja kosztów |
| `GET /api/summary?month=RRRR-MM` | przychód, VAT-UE, koszty i dochód w miesiącu |
| `GET /api/summary/csv?month=RRRR-MM&lang=pl` | to samo jako CSV |
| `GET /api/backup` | kopie na serwerze |
| `GET /api/backup/download` | nowa kopia (ZIP) |
| `GET /api/backup/files/{name}` | kopia z listy |
| `POST /api/backup/inspect` | treść: plik ZIP (`application/zip`, do 200 MB); sprawdza go i zwraca opis z tokenem ważnym 15 minut |
| `POST /api/backup/restore` | `{"token"}` → zastępuje dane; w odpowiedzi nazwa kopii poprzednich danych |

Sesja: ciasteczko `HttpOnly`, `SameSite=Strict`, ważne 30 dni, w bazie przechowywany jest tylko skrót SHA-256 tokenu.

## Zmiany schematu bazy

Migracje są w `backend/internal/db/db.go` (lista `migrations`). Każda nowa zmiana to **nowy wpis na końcu listy**;
istniejących wpisów nie wolno edytować ani usuwać. Wersja schematu zapisywana jest w tabeli `schema_migrations`.

## Licencja

[MIT](LICENSE)

Czcionka DejaVu (PDF) ma [własną licencję](backend/internal/pdf/fonts/LICENSE), pismo Archivo (interfejs) jest
na licencji [SIL OFL 1.1](https://github.com/Omnibus-Type/Archivo/blob/master/OFL.txt), a schematy i przykłady w `docs/ksef/`
pochodzą z Ministerstwa Finansów ([źródła](docs/ksef/README.md)).

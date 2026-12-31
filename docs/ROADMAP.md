# Plany

Nic z tego nie jest jeszcze zrobione.

## Wersja 0.3

- **Adres w osobnych polach:** kod pocztowy, miasto, adres 1 i adres 2 (opcjonalny) na stronie Moja firma.
  Dziś kod i miasto wpisuje się w nieobowiązkowej linii 2, więc łatwo je pominąć.
  - FA(3) ma na adres tylko dwie linie, więc w XML adres 1 i 2 trafią do `AdresL1`, a kod i miasto do `AdresL2`.
  - Do ustalenia: czy tak samo zmienić adres nabywcy i kontrahentów (mają dziś te same dwie linie). Za granicą kod
    pocztowy nie może być wtedy obowiązkowy, a adres z VIES przychodzi jako jeden tekst.
  - Zapisanych adresów nie da się pewnie rozdzielić automatycznie: po aktualizacji trzeba je sprawdzić.
- **Kilka rachunków bankowych** na stronie Moja firma, każdy z walutą, numerem, SWIFT i nazwą banku.
  Dziś jest jeden i podpowiada się na każdej nowej fakturze, także w obcej walucie.
  - Nowa faktura dostaje rachunek w swojej walucie, a zmiana waluty zmienia też rachunek. Inny można wybrać z listy.
  - Rachunek wybrany lub wpisany ręcznie nie może się sam podmienić po zmianie waluty.
  - Do ustalenia: co podpowiadać, gdy nie ma rachunku w walucie faktury (rachunek domyślny czy puste pole
    z ostrzeżeniem), oraz czy może być kilka rachunków w tej samej walucie.
  - XML się nie zmienia: na fakturze dalej jest jeden rachunek. Obecny rachunek przechodzi na nową listę, a jego walutę
    trzeba potwierdzić.
- **Formatowanie numerów w formularzach** (tylko frontend). Dziś pola pokazują numer tak, jak został wpisany albo zapisany.

  | Pole                     | Zapis docelowy                                                                 |
  | ------------------------ | ------------------------------------------------------------------------------ |
  | IBAN                     | `PL61 1090 1014 0000 0712 1981 2874`, czwórki jak na PDF; zagraniczne tak samo |
  | Telefon                  | polski `+48 601 234 567`; zagraniczny bez zgadywania podziału                  |
  | NIP                      | `526-587-76-35`                                                                |
  | Numer VAT UE, SWIFT      | wielkie litery, bez spacji                                                     |
  | Numer KSeF               | wielkie litery, myślniki w stałych miejscach                                   |
  | Kod pocztowy (nowe pole) | `00-001`, tylko dla Polski                                                     |
  | Cena, kwota kosztu       | `1 234,50`: odstęp co trzy cyfry, przecinek                                    |
  | Ilość, kurs              | przecinek, bez dopisywania zer                                                 |
  - Bez zmian: numer faktury, identyfikator spoza UE, PKWiU i CN, bo mają dowolny lub różny zapis.
  - Pole formatuje się po wyjściu z niego, a nie w trakcie pisania, żeby kursor nie skakał. Wklejony numer ze spacjami
    lub myślnikami ma działać.
  - Do API i XML trafia numer bez ozdobników. Telefon ma w FA(3) limit 16 znaków, więc spacje trzeba usunąć przed
    sprawdzeniem długości.
  - Ten sam zapis pokazać tam, gdzie numery są tylko do odczytu: lista kontrahentów, sprzedawca na fakturze.

- **Ikona aplikacji** w karcie przeglądarki i na ekranie telefonu.
- **Rozbudowanie systemu kosztow** aby byla mozliwosc dodania np faktur kosztowych rowniez do ksefu (na razie manualnie bez integracji) oraz dodawanie rzeczy spoza faktur w stylu przewalutowanie czy cos co jeszcze przyjdzie na mysl podczas researchu w tym temacie

## Backlog: bezpieczeństwo kopii zapasowych

### 1. Szyfrowanie kopii (priorytet: wysoki)

- Kopia z „Pobierz kopię zapasową” i kopie automatyczne (`BACKUP_DIR`) są szyfrowane przed zapisem na dysk.
- Algorytm: format **age** (biblioteka `filippo.io/age`) z hasłem (scrypt) albo kluczem publicznym; alternatywnie AES-256-GCM + Argon2id. Nie projektować własnej kryptografii.
- Rozszerzenie pliku: `.zip.age`. Przywracanie wymaga hasła/klucza; zły klucz → czytelny błąd, nic nie jest nadpisane.
- Źródło klucza: `BACKUP_PASSPHRASE_FILE` albo `BACKUP_AGE_RECIPIENT` (klucz publiczny – serwer może szyfrować, ale nie odszyfruje kopii; klucz prywatny trzymam poza serwerem). Brak klucza przy włączonych kopiach automatycznych → ostrzeżenie w UI i logu.
- Ręczne pobranie kopii w przeglądarce: pole hasła przy pobieraniu (opcjonalnie wymagane).

### 2. Zawartość kopii

- Kopia NIE zawiera sekretów: `.env`, `APP_PASSWORD`, kluczy, tokenów sesji. Manifest wypisuje, co jest w środku.
- Zrzut bazy spójny (`VACUUM INTO`/backup API) + pliki (XML, XML z KSeF, UPO, PDF).

### 3. Retencja i wersje

- Automatyczne kopie: `BACKUP_KEEP_DAILY=14`, `BACKUP_KEEP_MONTHLY=12` (rotacja, nie nadpisywanie jednego pliku).
- Opcjonalny drugi cel: katalog zamontowany z NAS (`BACKUP_REMOTE_DIR`) – kopiowanie bez usuwania starszych wersji (append-only), żeby uszkodzone dane nie nadpisały dobrych kopii.

### 4. Kontrola i powiadomienia

- Każda kopia ma sumę kontrolną SHA-256 w manifeście; po zapisie aplikacja ją weryfikuje.
- Status ostatniej kopii (data, rozmiar, sukces/błąd) na stronie „Kopia zapasowa”; ostrzeżenie, gdy ostatnia udana kopia jest starsza niż 48 h.
- Funkcja „Sprawdź kopię”: odszyfrowanie + rozpakowanie do katalogu tymczasowego + kontrola integralności bazy (`PRAGMA integrity_check`), bez przywracania.

### 5. Przechowywanie danych (RODO / 5 lat)

- Informacja na stronie kopii, że dane kontrahentów są danymi osobowymi.
- Raport faktur/kosztów starszych niż okres przechowywania (5 lat od końca roku, w którym upłynął termin płatności podatku) z opcją ich usunięcia po potwierdzeniu.

### Kryteria akceptacji

- Testy: szyfrowanie → odszyfrowanie → przywrócenie daje identyczne dane; zły klucz; uszkodzony plik; kopia bez `.env`; rotacja zostawia właściwą liczbę plików.
- README: jak wygenerować klucz age, gdzie go trzymać, jak odtworzyć kopię na innym komputerze krok po kroku.

## Pozostałe pomysły

W kolejności z listy zmian do 0.2.0.

1. **Koszty:** numer dokumentu, sprzedawca (nazwa i NIP), edycja zapisanego kosztu.
2. **Status „zapłacono”** ustawiany także po wpisaniu numeru KSeF. Tylko do użytku w aplikacji, nie trafia do XML.
3. **Autozapis wersji roboczej** w przeglądarce. Rozwiązałby też utratę formularza po wygaśnięciu sesji
   (opisaną w [DECISIONS.md](DECISIONS.md)).
4. **Faktury korygujące** (KOR), a potem zaliczkowe.
5. **Wysyłka do KSeF przez API**, eksport list do CSV, wysyłanie faktur e-mailem.

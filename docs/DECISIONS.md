# Decyzje i odstępstwa od opisu zadania

Zasada: gdy opis zadania różni się od XSD lub dokumentacji MF, wygrywa XSD i dokumentacja.
Źródła: [docs/ksef/README.md](ksef/README.md).

## Odstępstwa uzgodnione

| Opis zadania | Jak jest | Dlaczego |
|---|---|---|
| Dane sprzedawcy jako seed w repozytorium | Wczytywane z `seed/seed.json`, poza gitem; w repo tylko wzór z danymi fikcyjnymi | Repozytorium i obraz są publiczne |
| Bez logowania | Zostaje logowanie hasłem | Aplikacja działa na serwerze, a baza zawiera dane kontrahentów |
| Dwa kontenery, porty 3000 i 8080 | Jeden obraz na porcie 8473 | Tak działa istniejące wdrożenie i automatyczne aktualizacje |

## Rozbieżności z XSD i dokumentacją MF

1. **`Podmiot1/PrefiksPodatnika`.** Opis podaje, że numer VAT UE sprzedawcy nie ma pola w XML. XSD ma taki element,
   a broszura każe wpisać `PL` przy usługach z art. 100 ust. 1 pkt 4 (`np II`), WDT i transakcji trójstronnej.
2. **Numer KSeF.** Oprócz formatu sprawdzana jest suma kontrolna CRC-8 (wielomian `0x07`, wartość początkowa `0x00`),
   zgodność NIP-u ze sprzedawcą i data nie wcześniejsza niż `P_1`.
3. **UPO.** Zawiera `SkrotDokumentu`, czyli SHA-256 faktury przyjętej przez KSeF. Porównujemy go z naszym plikiem:
   to jedyny pewny sposób wykrycia, że w KSeF jest inny plik i kod QR byłby błędny.
   UPO nie jest sprawdzane względem XSD, bo środowisko testowe wpisuje nazwę podmiotu niezgodną ze stałą ze schematu.
4. **`P_6`.** Wypełniane zawsze przy pojedynczej dacie, także równej `P_1`: tak robi Aplikacja Podatnika.
   Według XSD wystarczyłoby przy innej dacie. `P_6` i `OkresFa` się wykluczają.
5. **`P_18` dla `np I`.** Adnotacja dotyczy też nabywców spoza UE, którzy sami rozliczają podatek o podobnym
   charakterze. Domyślnie `2`, jak w opisie, ale formularz ostrzega, gdy adnotacja nie jest zaznaczona.
6. **`schemaLocation`.** Oficjalne przykłady go nie zawierają, więc nasz XML też nie.
7. **Środowisko testowe KSeF.** MF zabrania wysyłania tam prawdziwych danych, dlatego test ręczny z kryterium 2 należy
   wykonać na danych fikcyjnych.
8. **`KursWaluty`.** Według opisu kurs przy `np II` nie trafia do XML, a w XSD jest opcjonalny. Aplikacja Podatnika
   wymaga go jednak przy **każdej** pozycji faktury w walucie obcej i bez niego zgłasza „Plik XML zawiera błędy”.
   Sama też go zapisuje: wzór to `backend/internal/fa3/testdata/aplikacja-podatnika/wersja-robocza.xml`.

## Kurs NBP

- Dniem odniesienia jest dzień wykonania usługi lub dostawy (`P_6` albo `P_6_Do`), a nie wystawienia faktury.
- **Wyjątek: faktura wystawiona przed wykonaniem.** Wymaganie mówiło, żeby zawsze liczyć od daty wykonania, ale
  art. 31a ust. 2 ustawy o VAT wskazuje wtedy dzień wystawienia. Inaczej faktury z 29.12 za okres do 31.12
  nie dałoby się wystawić, bo tabeli z 30.12 jeszcze nie ma.
- **Wyjątek: WDT.** Obowiązek podatkowy powstaje z chwilą wystawienia faktury, najpóźniej 15. dnia miesiąca po dostawie
  (art. 20 ust. 1), więc od tego dnia liczony jest kurs. Faktura w walucie obcej łącząca WDT z inną sprzedażą
  dostaje zwykły kurs i ostrzeżenie, bo w jednej fakturze zapisujemy jeden kurs.
- Aplikacja nie obsługuje kursu EBC ani przeliczania według zasad podatku dochodowego (art. 31a ust. 2a): wtedy kurs
  trzeba wpisać ręcznie.
- Kurs pochodzi z ostatniej tabeli A sprzed dnia odniesienia. Jeśli właściwa tabela nie została jeszcze
  opublikowana, kurs jest oznaczany jako tymczasowy. Dni wolne pochodzą z ustawy (Wigilia od 2025 r.).
- Kurs trafia do XML każdej faktury w walucie obcej, więc kurs tymczasowy albo jego brak blokuje wystawienie
  (można wpisać kurs ręcznie). Wyjątkiem jest faktura poza KSeF bez polskiego VAT-u: tam kurs jest tylko informacją
  na PDF, a jego brak to ostrzeżenie.
- Kurs jest zapisywany z każdą fakturą w walucie obcej, także gdy PDF ma być bez przeliczenia. Fakturze bez kursu
  (z wersji do 0.2.0) albo z kursem tymczasowym aplikacja dopisuje go przy otwarciu jej strony. Nie zmienia to treści
  faktury, więc PDF-y i data zmiany zostają. Wersja robocza kursu nie zapisuje, bo jej daty mogą się zmienić.
- Strona faktury czeka na NBP najwyżej 3 sekundy i otwiera się także bez kursu.
- Przeliczenie wybiera się osobno dla każdego pliku PDF. Plik bez przeliczenia nie pokazuje też kursu z XML: przy
  sprzedaży bez polskiego VAT-u nie jest on wymagany. Przy polskim VAT kurs i VAT w złotych zostają zawsze
  (art. 106e ust. 11 ustawy o VAT).
- Wybór jest zapamiętany przy kontrahencie (kolumny `pln_main` i `pln_polish`), osobno od danych nabywcy, bo te trafiają
  do faktury. Zapisuje go wystawienie faktury (tylko pola zmienione w formularzu) i utworzenie PDF.
  Wybór w formularzu ma pierwszeństwo przed zapamiętanym. „Wystaw podobną” bierze zapamiętany, bo może być
  nowszy, a gdy go nie ma, wybór z kopiowanej faktury.
- API NBP odrzuca (403) domyślny nagłówek `User-Agent` biblioteki Go. Wysyłamy ogólną nazwę `invoice-app/1.0`,
  bez nazwy firmy i projektu.

## Podsumowanie miesiąca

- Faktura należy do miesiąca wykonania (`P_6`, `P_6_Do`, a bez nich `P_1`). Wersje robocze są pomijane.
- **Odstępstwo dla WDT w VAT-UE.** Wymaganie mówiło o dacie wykonania dla wszystkich faktur, ale informacja
  podsumowująca obejmuje miesiąc powstania obowiązku podatkowego (art. 100 ust. 3 ustawy o VAT). Dla WDT to miesiąc
  wystawienia faktury, najpóźniej 15. dzień miesiąca po dostawie. Przychód z tej samej faktury zostaje w miesiącu dostawy.
- Dane pochodzą z obowiązującego pliku XML, więc po wgraniu pliku z KSeF liczy się jego treść.
- Przychód jest przeliczany po kursie z faktury, czyli tym do VAT. Dla podatku dochodowego kurs może być inny
  (zwykle z dnia przed datą przychodu), dlatego wynik jest orientacyjny.
- Faktura bez zapisanego kursu (możliwa tylko poza KSeF) jest na liście, ale nie w sumie. Strona mówi wtedy,
  że suma jest niepełna. Tak samo traktowany jest plik z KSeF z różnymi kursami w pozycjach.
- Kwoty VAT-UE są zaokrąglane do pełnych złotych dopiero po zsumowaniu (w VAT-UE(5) pole przyjmuje tylko liczby
  całkowite). Transakcje trójstronne mają osobny wiersz, bo w formularzu mają osobne oznaczenie.
- Termin VAT-UE to 25. dzień następnego miesiąca, a gdy jest wolny, następny dzień roboczy (art. 12 § 5 Ordynacji
  podatkowej).
- Koszty są liczone brutto. Dla czynnego podatnika VAT zaniża to dochód, więc strona o tym uprzedza.
- W CSV numer faktury ma postać `="1/12/2026"`: zwykły zapis Excel zamienia na datę. Teksty zaczynające się
  jak formuła dostają na początku apostrof.

## Faktury poza KSeF od 2027 r.

- Zwolnienie z KSeF dla sprzedaży do 10 000 zł miesięcznie (art. 145m ustawy o VAT) obowiązuje do 31.12.2026
  ([ksef.podatki.gov.pl](https://ksef.podatki.gov.pl/ponizej-10-000-zl/)). Data graniczna jest w jednym miejscu:
  `model.KsefOnlyFrom`. Decyduje data wystawienia.
- Aplikacja ostrzega, a nie blokuje, bo po tej dacie zostają wyjątki (art. 106ga ust. 2), np. nabywca, który nie
  prowadzi działalności, oraz awaria całkowita. Zwykła awaria, niedostępność i tryb offline24 wyjątkami nie są:
  taką fakturę trzeba później dosłać do KSeF.
- PDF wymaga zaznaczenia „Rozumiem”. Sprawdza to też serwer (`409 outside_ksef_unconfirmed`). Potwierdzenie dotyczy
  jednego utworzenia PDF i nie jest zapisywane.

## Zapis i edycja faktur

- Fakturę można zmienić lub usunąć, dopóki nie ma numeru KSeF. Potem jest zablokowana: zostaje korekta.
- Numer musi być unikalny wśród wystawionych faktur sprzedawcy. Wersje robocze nie rezerwują numeru,
  ale podpowiadany numer jest kolejny także po nich.
- Sprzedawca jest zapisywany z fakturą. Późniejsza zmiana danych firmy nie zmienia wystawionych dokumentów.
- Sesja trwa 30 dni od zalogowania. Jeśli wygaśnie w trakcie wypełniania faktury, niezapisany formularz przepada:
  to świadomie przyjęte ograniczenie.
- Prefiks `XI` (Irlandia Północna) jest dozwolony tylko dla towarów (WDT); dla usług to kraj spoza UE.

## Numer KSeF, UPO i plik z KSeF

- Kod QR i PDF powstają zawsze z obowiązującego pliku: wgranego z KSeF, a jeśli go nie ma, z wygenerowanego tutaj.
- UPO ze skrótem innego pliku jest odrzucane (409) z prośbą o XML z KSeF: inaczej kod QR prowadziłby donikąd.
- Plik z KSeF musi przejść XSD i zawierać tylko dane, które umiemy pokazać na PDF. Inne dane (np. adnotacje,
  których nie ma w formularzu) dają błąd z nazwami elementów, a nie PDF niezgodny z fakturą.
- Gdy obowiązuje plik z KSeF, historia i strona faktury pokazują kwotę, walutę, datę i nabywcę z niego, a nie z formularza.
- Numer, UPO i plik zapisują się tylko do tej wersji faktury, z którą zostały porównane. Zmiana w innej karcie daje błąd 409.
- Data w numerze KSeF to dzień jego nadania, więc nie może być wcześniejsza niż data wystawienia (`P_1`).
- Numer można usunąć (pomyłka przy wpisywaniu). Usuwa to też UPO, plik z KSeF i gotowe PDF-y.

## Kopia zapasowa

- Pliki faktur są w bazie, więc do przywrócenia wystarcza zrzut `app.db` (`VACUUM INTO`). Osobne pliki XML, UPO i PDF
  w ZIP są po to, żeby dało się je otworzyć bez aplikacji. Ich sumy też są sprawdzane.
- Kopia nie zawiera sesji logowania, hasła ani `.env`. Nie jest szyfrowana: hasło do pliku, które łatwo zgubić,
  byłoby większym ryzykiem. Strona o tym uprzedza.
- Przywracanie ma dwa kroki: sprawdzenie pliku i potwierdzenie. Sprawdzona baza czeka na serwerze 15 minut,
  więc dużego pliku nie wysyła się dwa razy.
- Dane są podmieniane w jednej transakcji (`ATTACH`), a nie przez zamianę pliku bazy. Błąd w połowie zostawia stare
  dane, a użytkownik pozostaje zalogowany.
- Przyjmowany jest tylko plik, w którym zgadzają się manifest, lista plików, sumy i budowa bazy (te same tabele,
  bez dodatkowych wyzwalaczy i widoków). Starszy schemat dostaje migracje, nowszy jest odrzucany.
- Ochrona przed zip-slip: nazwy z archiwum nigdy nie stają się ścieżkami, a na dysk trafia tylko baza do pliku
  o naszej nazwie. Ochrona przed „bombą ZIP”: 200 MB wysłanego pliku, 1 GB i 100 000 plików po rozpakowaniu.
  Sumy SHA-256 wykrywają uszkodzenie, ale nie celową podmianę, bo manifest nie jest podpisany.
- Manifest zapisuje środowisko KSeF. Kopia z testowego przywracana na produkcji (i odwrotnie) dostaje ostrzeżenie,
  a nie blokadę: tak przenosi się dane firmy i kontrahentów.
- Pliki tymczasowe powstają w `BACKUP_DIR`, bo `/tmp` w kontenerze zajmuje pamięć RAM. Pozostałości są usuwane przy starcie.
- Kopie dzienne są domyślnie włączone (`BACKUP_KEEP=14`). Wymaganie nazywało je opcjonalnymi; `0` je wyłącza.

## PDF

- Danymi wejściowymi jest plik XML, a nie formularz, więc PDF nie może pokazać czegoś innego niż faktura w KSeF.
  Spoza XML pochodzą tylko: numer KSeF, kod QR i przeliczenie na złote.
- W trybie KSeF PDF powstaje dopiero po wpisaniu numeru. Zmiana numeru, pliku lub danych faktury usuwa gotowe PDF-y.
- PDF dla nabywcy nie ma dopisku, że to wizualizacja: MF wymaga tylko zgodności z XML oraz kodu QR z numerem KSeF.
- Podgląd przed wysłaniem to ten sam PDF ze znakiem wodnym, bez numeru i kodu QR. Nie jest zapisywany.
- Tryb dwujęzyczny łączy wybrany język z polskim i tworzy plik np. `en-pl`. Nazwy towarów, uwagi i podstawa
  zwolnienia nie są tłumaczone: to treść faktury.
- Kurs tymczasowy nie trafia na PDF: aplikacja pobiera go ponownie, a gdy właściwej tabeli jeszcze nie ma,
  PDF powstaje bez przeliczenia i z ostrzeżeniem.
- Adnotacje po angielsku i czesku mają brzmienie z dyrektywy 2006/112/WE („Reverse charge”, „Self-billing”,
  „Cash accounting”, „daň odvede zákazník”, „vystaveno zákazníkem”, „hotovostní účetnictví”).
- Liczby mają jeden zapis we wszystkich językach PDF i interfejsu: `1 920,00`. Tylko CSV i XML mają własny.
- Czechy nazywają się na PDF „Republika Czeska”, „Czech Republic” i „Česká republika” (`countries` w plikach językowych).
  Lista krajów w aplikacji używa krótkiej nazwy, bo tak się jej szuka.
- Daty na angielskim PDF są w zapisie RRRR-MM-DD, bo 01/02/2026 znaczy co innego w USA i w Europie.
- Znaki spoza czcionki (np. chińskie, emoji) zastępuje □. Aplikacja ostrzega o tym w formularzu i po wystawieniu faktury.

## Wygląd

- Zero zaokrągleń, cieni, gradientów i animacji. Kolory są w zmiennych na początku `frontend/src/styles.css`,
  a ikony to małe SVG w `src/ui/icons.tsx`. Bez Tailwinda i bibliotek komponentów: wystarcza zwykły CSS.
- Pola stykają się krawędziami jak w druku faktury. Linie rysuje `outline` komórek, a obwódka fokusu i błędu obejmuje
  całą komórkę. Wszystko robią `Fields`, `Field` i `CheckboxField`, więc formularze wyglądają tak samo.
- Pismo Archivo jest w paczce z aplikacją (`@fontsource-variable/archivo`), bo CSP nie pozwala pobierać niczego z sieci.
  Z tego samego powodu `build.assetsInlineLimit` ma wartość 0: Vite wstawiłby małe pliki jako `data:`, a CSP je blokuje.
  Serwer Vite nie wysyła CSP, więc takie błędy widać dopiero w obrazie Dockera.
- Układ zależy od szerokości treści (`@container`), a nie okna, bo menu zajmuje 224 px. Tylko menu patrzy na okno.
- Każde pole jest w DOM raz. Układ na telefon powstaje w CSS. Tabele, których wiersze zmieniają się wtedy w karty,
  mają role wpisane wprost: po zmianie `display` przeglądarka przestaje podawać je jako tabele.
- Potwierdzenia są w `<dialog>` (`useConfirm`), a nie w `confirm()`: okno nazywa skutek i oddaje fokus przyciskowi,
  który je otworzył. Daty i miesiąc zostają natywne, bo działają z klawiatury i mają na telefonie wygodny wybór.
- Dopisek „(opcjonalnie)” stoi obok `<label>`, a nie w środku, więc nie zmienia nazwy pola dla czytnika ekranu.
  Skrócone przyciski mają pełną nazwę w `aria-label`.

## Elementy interfejsu

- Trzy warstwy: `src/ui` nie wie nic o fakturach ani API, `src/components` składa z niego części wspólne dla stron,
  a `src/pages/<strona>` trzyma stronę z jej częściami i testem. Import idzie tylko w tę stronę.
- `src/ui` działa według zasad Radix: element składa się z części (`Table.Root`, `Table.Row`, `Dialog.Title`),
  `asChild` oddaje wygląd dziecku (`<Button asChild><a href="…" /></Button>`), zwykłe atrybuty i `ref` przechodzą do
  znacznika, a wariant i stan są w atrybutach `data-*`, z których korzysta CSS.
- Pakietów Radix nie ma. Część z nich (okno, lista wyboru) wstawia znaczniki `<style>`, których CSP nie dopuszcza,
  a natywne `<dialog>`, `<select>` i pole daty dają fokus, Esc i obsługę klawiatury bez dodatkowego kodu.
- `Button` ma domyślnie `type="button"`, więc przycisk wysyłający formularz musi mieć `type="submit"`.
- `Field` daje polu `id`, `aria-invalid` i `aria-describedby` przez kontekst: w środku wystarcza `<Input />`.
- `Table.Root cards` oznacza tabelę, która na telefonie zmienia się w karty, i sam wpisuje jej role.
- ESLint nie pozwala poza `src/ui` na zwykłe `<button>`, `<select>`, `<table>`, `<dialog>`, `<dl>` i nagłówki.
- Listy są dzielone na strony w przeglądarce (`PagedList`, 25 pozycji), bo serwer i tak zwraca całą listę, a filtry
  i liczby przy statusach muszą obejmować wszystkie faktury. Po zmianie strony fokus zostaje na przycisku.
- Sekcje formularza faktury biorą rejestrację pól z `useFormContext`. Fokus na pierwszym błędzie ustawia tylko
  `focusFirstError`: react-hook-form nie zna pól nabywcy i przeskakiwał do pozycji faktury.

## Style

- Każdy komponent ma style w pliku obok, np. `Button.tsx` i `Button.module.css` (CSS Modules, wbudowane w Vite, bez
  nowych pakietów). Klasa działa tylko w swoim komponencie, więc nazwy mogą być krótkie: `.table`, `.date`, `.actions`.
- W `src/styles.css` są tylko zmienne z kolorami, pismo i wygląd zwykłych znaczników (`input`, `legend`, `summary`).
- Strona zmienia wygląd elementu z `src/ui` na trzy sposoby: własną klasą (`className`), atrybutem `data-*`
  (np. `[data-part="label"]` wewnątrz `Field`) albo zmienną (`--row-height` w tabeli). Do cudzych klas nie sięga.
- Żeby klasa strony wygrywała, warianty w `src/ui` stoją w `:where()`, a style importuje się na końcu importów:
  wtedy trafiają do arkusza po stylach elementów. Kolejności pilnuje ESLint.
- Literówka w `styles.nazwa` nie jest błędem dla TypeScriptu, dlatego `src/test/styles.test.ts` sprawdza, czy klasy
  w pliku stylów i w komponencie są te same. Wyłapuje też reguły, których nic już nie używa.
- Progi szerokości powtarzają się w plikach, bo `@container` nie przyjmuje zmiennych: 728 px to układ na telefon
  (okno 760 px bez marginesów), a 779, 895 i 951 px to miejsca, w których dwie kolumny przestają się mieścić.

## Uruchomienie

- Kontener ma system plików tylko do odczytu (poza `/data` i `/tmp`), bez uprawnień Linuksa i bez możliwości ich
  podniesienia. Aplikacja niczego więcej nie potrzebuje.
- Minimalna wersja Go w `go.mod` to 1.26.12, bo wcześniejsze mają podatności w `net/http` i `mime/multipart`,
  których używamy.
- Polityka CSP nie pozwala na `eval`, dlatego zod działa w trybie `jitless`.

## Biblioteki

- **Walidacja XSD: `lestrrat-go/helium`.** Czysty Go, więc obraz pozostaje bez CGO i powłoki. Wyniki są porównywane
  z libxml2 (`xmllint`) w teście na przykładach MF i ich wariantach. Odrzucone: `jacoelho/xsd` (nie kompiluje FA(3):
  limit stanów modelu zawartości).
- **PDF: `codeberg.org/go-pdf/fpdf`**, kod QR: `boombuler/barcode`. Bez Chromium w kontenerze: mniejszy obraz
  i brak ryzyka wstrzyknięcia HTML. Czcionka: DejaVu Sans Condensed 2.37 z oficjalnego wydania,
  licencja w `backend/internal/pdf/fonts/LICENSE`.
- **Kwoty: `shopspring/decimal`.** Dane wejściowe są sprawdzane wyrażeniem regularnym przed parsowaniem, bo zapis
  typu `1e999999999` pozwoliłby wyczerpać pamięć.
- **TypeScript.** Kompiluje wersja 7; `typescript-eslint` wymaga API wersji 6, stąd dwa aliasy w `package.json`
  ([zalecenie Microsoftu](https://devblogs.microsoft.com/typescript/announcing-typescript-7-0/)).

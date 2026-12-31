# Funkcje interfejsu

Wszystkie strony, pola i przyciski aplikacji (stan na wersję 0.2.1). Nazwy są takie jak w polskim interfejsie.

**Spis treści**

1. [Elementy wspólne](#1-elementy-wspólne)
2. [Logowanie](#2-logowanie)
3. [Faktury: lista](#3-faktury-lista)
4. [Nowa faktura i edycja](#4-nowa-faktura-i-edycja)
5. [Strona faktury](#5-strona-faktury)
6. [Kontrahenci](#6-kontrahenci)
7. [Moja firma](#7-moja-firma)
8. [Koszty](#8-koszty)
9. [Podsumowanie](#9-podsumowanie)
10. [Kopia zapasowa](#10-kopia-zapasowa)
11. [Czego nie ma w interfejsie](#11-czego-nie-ma-w-interfejsie)

| Strona | Adres |
|---|---|
| Faktury (strona startowa) | `#/invoices` |
| Nowa faktura | `#/invoices/new` |
| Strona faktury | `#/invoices/{id}` |
| Edycja faktury | `#/invoices/{id}/edit` |
| Kontrahenci | `#/contractors` |
| Moja firma | `#/seller` |
| Koszty | `#/costs` |
| Podsumowanie | `#/summary` |
| Kopia zapasowa | `#/backup` |

Oznaczenia w tabelach: **tak** = pole wymagane, **—** = nieobowiązkowe, **warunkowo** = zależy od innych pól (opis obok).

---

## 1. Elementy wspólne

| Element | Działanie |
|---|---|
| Menu | Faktury, Koszty, Podsumowanie, Kontrahenci, a niżej Moja firma i Kopia zapasowa. Na komputerze stoi po lewej, w wąskim oknie (do 760 px) otwiera je przycisk **Menu** |
| Język interfejsu | PL (domyślnie) albo EN; wybór jest pamiętany w przeglądarce. Dotyczy też komunikatów z serwera. Języka PDF nie zmienia |
| Wyloguj | kończy sesję; gdy nie ma połączenia, pokazuje błąd zamiast udawać wylogowanie |

- **Pola** stykają się krawędziami jak w druku faktury, a nazwa jest nad wartością. Wybrane pole ma zieloną obwódkę,
  błędne czerwoną. Pola nieobowiązkowe mają zwykle dopisek „(opcjonalnie)”.
- **Błędy pól** są w ramce pola. Po nieudanym zapisie faktury, kontrahenta albo danych firmy kursor przechodzi do
  pierwszego błędnego pola. W Kosztach dotyczy to kwoty, a pozostałe komunikaty są nad formularzem.
- **Błędy ogólne** (np. „Brak połączenia z serwerem. Spróbuj ponownie.”) są na górze strony, na której wystąpiły.
- **Liczby** można wpisywać z przecinkiem albo kropką, także ze spacjami: `1 234,50`.
- **Identyfikatory** (NIP, IBAN, SWIFT, numer VAT UE) mogą mieć spacje i myślniki; aplikacja je usuwa.
- **Usuwanie** zawsze wymaga potwierdzenia w oknie, które mówi, co zniknie. Wyjątkiem są niezapisane jeszcze pozycje
  i opisy w formularzu faktury.
- **Sesja** trwa 30 dni od zalogowania. Gdy wygaśnie w trakcie wypełniania formularza, niezapisane dane przepadają.
- **Długie listy** faktur, kosztów i kontrahentów są podzielone na strony po 25 pozycji. Pod listą widać wtedy
  „Pokazano 1–25 z 60” i przyciski stron; krótsze listy przycisków nie mają.
- **Telefon:** układ dopasowuje się do szerokości. Listy faktur, kosztów i kontrahentów zamieniają się w karty.

---

## 2. Logowanie

| Pole | Typ | Wymagane | Zasady |
|---|---|---|---|
| Hasło | hasło | tak | jedno hasło dla całej aplikacji, ustawiane na serwerze (`APP_PASSWORD`) |

- Przycisk **Zaloguj** jest aktywny po wpisaniu hasła. **Pokaż hasło** odsłania wpisany tekst.
- Przełącznik języka jest w prawym górnym rogu.
- Po 5 nieudanych próbach w ciągu 15 minut logowanie z tego adresu IP jest czasowo zablokowane.

---

## 3. Faktury: lista

### Przyciski

| Przycisk | Działanie |
|---|---|
| Nowa faktura | otwiera pusty formularz |
| Wystaw podobną (przy każdej fakturze) | tworzy wersję roboczą z tymi samymi danymi i otwiera ją do edycji ([szczegóły](#wystaw-podobną)) |

### Filtry

Pojawiają się, gdy jest co najmniej jedna faktura. Działają razem.

| Pole | Typ | Wartości |
|---|---|---|
| Szukaj (numer, nabywca, numer KSeF) | tekst | dowolny fragment, wielkość liter bez znaczenia |
| Status | kafelki | wszystkie, wersja robocza, XML gotowy, numer KSeF wpisany, PDF gotowy. Każdy pokazuje liczbę faktur, która uwzględnia wyszukiwanie i miesiąc |
| Miesiąc | lista | wszystkie oraz miesiące, w których są faktury |

Pod listą jest „Pokazano X z Y”, a przy ponad 25 fakturach także przyciski stron. Zmiana filtru wraca na pierwszą
stronę, a szukanie obejmuje całą listę. Gdy nic nie pasuje do filtrów, **Wyczyść filtry** pokazuje znów wszystkie faktury.

### Dane w wierszu

Numer (link do faktury; „(bez numeru)”, gdy go brak), data wystawienia, nabywca, status, następny krok, kwota brutto
z walutą i **Wystaw podobną**. Lista jest posortowana od najnowszej daty wystawienia. Gdy nie ma jeszcze faktur, strona
prowadzi do danych firmy i nowej faktury.

Status to nazwa i 4 kwadraciki z kolejnymi etapami. Faktura poza KSeF ma dopisek „poza KSeF”, a zamiast trzeciego
kwadracika kreskę, bo numeru KSeF nie dostaje.

| Status | Następny krok | Dokąd prowadzi |
|---|---|---|
| wersja robocza | Dokończ fakturę | edycja |
| XML gotowy | Wpisz numer KSeF, a poza KSeF Utwórz PDF | strona faktury |
| numer KSeF wpisany | Utwórz PDF | strona faktury |
| PDF gotowy | — | — |

### Statusy

| Status | Znaczenie |
|---|---|
| wersja robocza | dane zapisane bez sprawdzania, nie ma pliku XML |
| XML gotowy | plik wygenerowany i zgodny ze schematem FA(3) |
| numer KSeF wpisany | faktura przyjęta przez KSeF, można tworzyć PDF |
| PDF gotowy | istnieje co najmniej jeden PDF |

---

## 4. Nowa faktura i edycja

Jeden formularz służy do obu zadań. Kwoty, kurs i ostrzeżenia przeliczają się same chwilę po ostatniej zmianie.
Na szerokim ekranie po prawej stoi [Podsumowanie](#410-podsumowanie) z ostrzeżeniami i przyciskami, na węższym jest na końcu.
Przy edycji faktury z gotowym XML jest przypomnienie, żeby nie zmieniać jej, jeśli plik został już wysłany do KSeF
(nie dotyczy faktur poza KSeF).

### 4.1 Scenariusz

| Pole | Typ | Domyślnie | Zasady |
|---|---|---|---|
| Scenariusz | lista | Usługi dla firmy z UE | ustawia wartości domyślne z tabeli poniżej |
| Faktura poza KSeF (PDF bez numeru KSeF i kodu QR) | pole wyboru | nie | pomija wysyłkę do KSeF, PDF można utworzyć od razu |

Gdy zaznaczono „Faktura poza KSeF”, a data wystawienia to 1.01.2027 lub późniejsza, pod polem jest ostrzeżenie: od tego
dnia faktury trzeba wystawiać w KSeF, bo kończy się zwolnienie dla sprzedaży do 10 000 zł miesięcznie. Wymienia też
wyjątki: osobę prywatną, która nie prowadzi działalności, i awarię całkowitą KSeF. Ostrzeżenie nie blokuje zapisu.

| Scenariusz | Identyfikator nabywcy | Stawki (pierwsza domyślna) | Waluta | Data sprzedaży | Jednostka | Odwrotne obciążenie |
|---|---|---|---|---|---|---|
| Usługi dla firmy z UE (odwrotne obciążenie) | VAT UE | np II | EUR | okres | dzień | tak |
| Faktura krajowa z VAT | NIP | 23%, 8%, 5%, 0% w kraju, zw. | PLN | jeden dzień | szt. | nie |
| Faktura krajowa, sprzedawca zwolniony z VAT | NIP | zw. | PLN | jeden dzień | usł. | nie |
| Usługi dla firmy spoza UE | inny numer | np I | USD | jeden dzień | usł. | nie |
| Krajowe odwrotne obciążenie | NIP | oo | PLN | jeden dzień | szt. | tak |
| Dostawa towarów do UE (WDT) | VAT UE | 0% WDT | EUR | jeden dzień | szt. | nie |
| Eksport towarów poza UE | inny numer | 0% eksport | USD | jeden dzień | szt. | nie |

Zmiana scenariusza zachowuje to, co już wpisano: dane nabywcy, nazwy, ilości, ceny i własne jednostki. Ustawia wartości
z tabeli, a oprócz nich kurs na średni NBP i podstawę zwolnienia oraz odznacza podzieloną płatność i procedurę trójstronną.
Wszystko to można potem zmienić ręcznie.

### 4.2 Sprzedawca

Tylko do odczytu: nazwa, NIP, adres i status VAT ze strony [Moja firma](#7-moja-firma). Link **Zmień dane firmy**
prowadzi do edycji. Bez uzupełnionych danych firmy nie da się wygenerować XML.

### 4.3 Nabywca

| Pole | Typ | Kiedy widoczne | Wymagane | Zasady |
|---|---|---|---|---|
| Zapisany kontrahent | lista | gdy są zapisani kontrahenci | — | wypełnia wszystkie pola nabywcy |
| Identyfikator nabywcy | lista | zawsze | tak | NIP (firma z Polski); numer VAT UE (firma z innego kraju Unii); inny numer (firma spoza UE); brak (np. osoba prywatna) |
| NIP nabywcy | tekst | NIP | tak | 10 cyfr z poprawną sumą kontrolną |
| Prefiks kraju | lista | VAT UE | tak | 27 prefiksów: kraje UE bez Polski oraz XI (Irlandia Północna) |
| Numer VAT UE | tekst | VAT UE | tak | bez prefiksu; format sprawdzany osobno dla każdego kraju |
| Kraj, który nadał numer | lista | inny numer | — | 254 kraje |
| Numer identyfikacyjny | tekst | inny numer | tak | do 50 znaków |
| Nazwa nabywcy | tekst | zawsze | tak | do 512 znaków |
| Adres, linia 1 | tekst | zawsze | tak | ulica i numer, do 512 znaków |
| Adres, linia 2 | tekst | zawsze | — | kod pocztowy i miejscowość, do 512 znaków |
| Kraj | lista | zawsze | tak | ustawia się sam według NIP-u, prefiksu albo kraju numeru |
| E-mail | e-mail | zawsze | — | do 255 znaków |
| Telefon | telefon | zawsze | — | do 16 znaków |
| jednostka samorządu terytorialnego (JST) | pole wyboru | NIP | — | domyślnie nie |
| członek grupy VAT | pole wyboru | NIP | — | domyślnie nie |

**Sprawdź w VIES** (przy numerze VAT UE) pokazuje, czy numer jest aktywny, oraz nazwę i adres z rejestru, jeśli kraj je
udostępnia. **Wstaw nazwę i adres** przepisuje je do formularza.

Nabywca z wystawionej faktury zapisuje się sam na liście kontrahentów (oprócz nabywcy bez identyfikatora). Jeśli kontrahent
z tym identyfikatorem już tam jest, jego zapisane dane się nie zmieniają.

### 4.4 Dane faktury

| Pole | Typ | Wymagane | Domyślnie | Zasady |
|---|---|---|---|---|
| Numer faktury | tekst | tak | kolejny w miesiącu: `{nr}/{miesiąc}/{rok}`; liczą się też wersje robocze | do 256 znaków; niepowtarzalny wśród wystawionych faktur, sprawdzany w trakcie pisania |
| Rodzaj faktury | lista | tak | faktura podstawowa | pozostałe rodzaje są wyszarzone z dopiskiem „wkrótce” |
| Data wystawienia | data | tak | dzisiaj | od 2006-01-01 do 2050-01-01 |
| Miejsce wystawienia | tekst | — | puste | do 256 znaków |
| Data sprzedaży | lista | tak | według scenariusza | jeden dzień albo okres |
| Data dostawy lub wykonania usługi | data | — | dzisiaj | widoczna dla „jeden dzień” |
| Okres od | data | warunkowo | pierwszy dzień miesiąca | widoczne i wymagane dla „okres” |
| Okres do | data | warunkowo | dzisiaj | jak wyżej; nie wcześniej niż początek okresu |
| Waluta | lista | tak | według scenariusza | PLN, EUR, USD, CZK, GBP, CHF |
| Kurs waluty | lista | warunkowo | średni NBP (automatycznie) | widoczny dla waluty innej niż PLN; albo „wpisany ręcznie”. Pod polem widać kurs, numer i datę tabeli NBP oraz dzień, od którego kurs jest liczony |
| Kurs (waluta) w złotych | liczba | warunkowo | puste | widoczny przy kursie ręcznym albo gdy kurs jest wymagany, a NBP go nie podał lub nie opublikował jeszcze właściwej tabeli; do 6 miejsc po przecinku |
| Kurs i przeliczenie na złote na PDF w języku obcym; … na polskim PDF | dwa pola wyboru | — | jak ostatnio dla tego kontrahenta, a dla nowego oba zaznaczone | widoczne dla waluty innej niż PLN; kurs, tabela NBP i wartość netto w złotych. Dotyczy tylko PDF: kurs i tak jest zapisywany z fakturą |

Zmiana daty wystawienia:

- przesuwa termin płatności o tyle samo dni,
- podpowiada numer z nowego miesiąca, o ile numeru nie zmieniono ręcznie.

Kurs NBP pochodzi z ostatniego dnia roboczego (z uwzględnieniem polskich świąt) przed dniem odniesienia:

| Faktura | Dzień odniesienia |
|---|---|
| wystawiona w dniu wykonania albo później | data wykonania, dla okresu jego ostatni dzień |
| wystawiona przed wykonaniem | data wystawienia |
| dostawa towarów do UE (WDT) | data wystawienia, najpóźniej 15. dzień miesiąca po dostawie |

Jeśli NBP nie opublikował jeszcze właściwej tabeli, pod polem jest dopisek „Kurs tymczasowy”. Faktury, w której kurs trafia
do XML, nie da się wtedy wystawić: trzeba poczekać na tabelę albo wpisać kurs ręcznie.

### 4.5 Pozycje

Od 1 do 500 pozycji.

| Pole | Typ | Wymagane | Domyślnie | Zasady |
|---|---|---|---|---|
| Nazwa towaru lub usługi | tekst | tak | puste | do 512 znaków |
| Jednostka | tekst z podpowiedziami | tak | według scenariusza | szt., godz., dzień, usł., kpl., m-c, kg, m albo własna. Na PDF tłumaczone są tylko jednostki z listy, wpisane dokładnie tak samo |
| Ilość | liczba | tak | 1 | większa od zera, do 6 miejsc po przecinku |
| Cena netto | liczba | tak | puste | do 8 miejsc po przecinku |
| Stawka VAT | lista | tak | według scenariusza | stawki scenariusza albo wszystkie |
| GTU | lista | — | brak | GTU_01 – GTU_13 |
| PKWiU | tekst | — | puste | do 50 znaków |
| CN | tekst | — | puste | do 50 znaków |

Każda pozycja to wiersz tabeli, a ostatnia kolumna pokazuje jej wartość netto. GTU, PKWiU i CN są pod wierszem,
w zwijanej części **Kody GTU, PKWiU, CN**.

| Element | Działanie |
|---|---|
| Dodaj pozycję | dodaje pustą pozycję z jednostką i stawką scenariusza |
| Usuń pozycję (przy każdej pozycji) | dostępne, gdy pozycji jest więcej niż jedna |
| Pokaż wszystkie stawki | odblokowuje pełną listę 14 stawek |

Wszystkie stawki: 23%, 22%, 8%, 7%, 5%, 4%, 3%, 0% w kraju, 0% WDT, 0% eksport, zw., oo, np I, np II.

| Stawka | Warunek |
|---|---|
| np II | nabywca z numerem VAT UE z innego kraju Unii (bez Irlandii Północnej) |
| np I | nabywca spoza UE |
| 0% WDT | nabywca z numerem VAT UE z innego kraju Unii albo z Irlandii Północnej |
| oo | nabywca z polskim NIP-em |
| wszystkie oprócz zw., np I i np II | sprzedawca jest czynnym podatnikiem VAT |

### 4.6 Podstawa zwolnienia z VAT

Widoczna pod pozycjami, gdy któraś ma stawkę „zw.”.

| Pole | Typ | Wymagane | Zasady |
|---|---|---|---|
| Rodzaj podstawy | lista | tak | przepis ustawy, przepis dyrektywy, inna podstawa |
| Przepis | tekst z podpowiedziami | tak | do 256 znaków; podpowiedzi: art. 113 ust. 1, art. 113 ust. 9, art. 43 ust. 1 pkt … (numer punktu trzeba uzupełnić) |

W scenariuszu „sprzedawca zwolniony z VAT” oba pola są od razu wypełnione (art. 113 ust. 1 ustawy o VAT).

### 4.7 Dodatkowy opis

Dowolna liczba par (do 50), np. numer umowy lub zamówienia. Trafiają do XML i na PDF.

| Pole | Typ | Wymagane | Zasady |
|---|---|---|---|
| Nazwa | tekst | tak | do 256 znaków, np. `Agreement` |
| Treść | tekst | tak | do 256 znaków, np. `no. 1/2026` |

Przyciski: **Dodaj opis**, **Usuń**.

### 4.8 Adnotacje

Sekcja zwinięta; zaznaczone adnotacje widać w jej nagłówku. Same pola wyboru, domyślnie wyłączone.

| Pole | Zasady |
|---|---|
| odwrotne obciążenie | przy stawkach np II i oo włączone na stałe, z dopiskiem „wynika ze stawki”; poza tym można je zaznaczyć tylko przy stawce np I albo procedurze trójstronnej |
| mechanizm podzielonej płatności | — |
| metoda kasowa | — |
| samofakturowanie | — |
| procedura trójstronna (VAT-UE uproszczona) | widoczna tylko dla nabywcy z numerem VAT UE |

### 4.9 Płatność

| Pole | Typ | Wymagane | Domyślnie | Zasady |
|---|---|---|---|---|
| Termin płatności | data | — | 14 dni od daty wystawienia | przyciski 7 dni, 14 dni, 30 dni liczą od daty wystawienia; nie wcześniej niż 2016-07-01 |
| Forma płatności | lista | — | przelew | brak, gotówka, karta, bon, czek, kredyt, przelew, mobilna |
| Numer rachunku (IBAN) | tekst | warunkowo | z „Moja firma” | wymagany po podaniu SWIFT lub banku; suma kontrolna; do polskiego numeru `PL` dopisuje się samo |
| SWIFT/BIC | tekst | — | z „Moja firma” | 8 lub 11 znaków |
| Nazwa banku | tekst | — | z „Moja firma” | do 256 znaków |
| Zapłacono | pole wyboru | — | nie | — |
| Data zapłaty | data | warunkowo | puste | widoczna i wymagana po zaznaczeniu „Zapłacono”; nie wcześniej niż 2016-07-01 |

### 4.10 Podsumowanie

- Tabela według stawek: Stawka, Netto, VAT, Brutto.
- **Razem do zapłaty**, a dla obcej waluty także Wartość netto w złotych i VAT w złotych (gdy na fakturze jest VAT).
- Ostrzeżenia, które **nie blokują** wystawienia:
  - data wystawienia w przyszłości albo w przeszłości (nie dotyczy faktur poza KSeF),
  - przelew bez numeru rachunku,
  - brak terminu płatności albo termin przed datą wystawienia,
  - kwota powyżej 15 000 zł z VAT bez podzielonej płatności,
  - stawka np I bez zaznaczonego odwrotnego obciążenia,
  - WDT razem z inną sprzedażą na fakturze w obcej walucie (każda może wymagać innego kursu),
  - brak kursu NBP albo kurs tymczasowy na fakturze poza KSeF bez polskiego VAT-u (na pozostałych to błąd),
  - nabywca JST lub członek grupy VAT (KSeF wymaga wtedy danych, których aplikacja nie obsługuje),
  - znaki, których nie da się pokazać na PDF.

| Przycisk | Działanie |
|---|---|
| Generuj XML | sprawdza wszystkie pola, tworzy plik, sprawdza go ze schematem FA(3) i otwiera stronę faktury; przy edycji zastępuje poprzedni plik i usuwa gotowe PDF-y |
| Zapisz wersję roboczą | zapisuje bez sprawdzania i wraca do listy; dostępne dla nowej faktury i wersji roboczej |

---

## 5. Strona faktury

### 5.1 Dane i przyciski

Pokazuje numer, status, nabywcę, datę wystawienia, okres (jeśli jest i nie wgrano XML z KSeF) i kwotę brutto, a pod nimi
ostrzeżenia dotyczące faktury. Przy walucie innej niż PLN jest też kurs z numerem i datą tabeli NBP oraz kwota brutto
w złotych, także gdy PDF ma być bez przeliczenia. Wersja robocza pokazuje kurs na dziś, bez zapisywania. Link **Wróć do listy** jest na górze.

| Przycisk | Kiedy dostępny | Działanie |
|---|---|---|
| Edytuj | przed wpisaniem numeru KSeF | otwiera formularz |
| Wystaw podobną | zawsze | [szczegóły](#wystaw-podobną) |
| Usuń | przed wpisaniem numeru KSeF | usuwa fakturę po potwierdzeniu |

Widoczne sekcje zależą od stanu faktury:

| Stan | Plik XML | Wysyłka do KSeF | PDF dla nabywcy |
|---|---|---|---|
| wersja robocza | — | — | — |
| XML gotowy | podgląd i pobieranie | instrukcja i wpisanie numeru | informacja, że najpierw potrzebny jest numer |
| numer KSeF wpisany | pobieranie | numer, link, UPO | tworzenie i pobieranie |
| faktura poza KSeF | pobieranie | — | tworzenie i pobieranie |

### 5.2 Plik XML

| Element | Działanie |
|---|---|
| Podgląd: angielski / polski / czeski | otwiera w nowej karcie fakturę odczytaną z pliku XML, ze znakiem wodnym; dostępny przed wpisaniem numeru KSeF |
| Pobierz XML | plik do wysłania; po wgraniu XML z KSeF pobiera się tamten plik |
| Skrót SHA-256 (Base64URL) | „odcisk palca” pliku, ten sam, który jest w kodzie QR |

### 5.3 Wysyłka do KSeF

W środowisku testowym i demo zawsze jest tu ostrzeżenie, że faktury nie mają skutków prawnych.

Przed wpisaniem numeru: instrukcja w 5 krokach z linkiem do właściwej Aplikacji Podatnika.

Po wpisaniu numeru: numer KSeF, link **Sprawdź fakturę w KSeF** i **Pobierz UPO** (jeśli je wgrano).

| Przycisk | Działanie |
|---|---|
| Wpisz numer KSeF | otwiera okno z polami poniżej |
| Zmień numer lub dodaj pliki | to samo okno, gdy numer już jest |
| Usuń numer | po potwierdzeniu usuwa numer, UPO, plik z KSeF i gotowe PDF-y; fakturę znów można edytować |

**Okno numeru KSeF**

| Pole | Typ | Wymagane | Zasady |
|---|---|---|---|
| Numer KSeF | tekst | warunkowo | można pominąć, gdy wgrywasz UPO. Sprawdzane: format, suma kontrolna, NIP sprzedawcy, data nie wcześniejsza niż wystawienie, niepowtarzalność |
| UPO (plik XML) | plik | — | do 5 MB; aplikacja odczyta z niego numer i sprawdzi, czy KSeF przyjął dokładnie ten sam plik |
| XML pobrany z KSeF | plik | — | do 1 MB; potrzebny, gdy faktura w KSeF różni się od pliku z aplikacji; od tej chwili to z niego powstają PDF i kod QR, a strona pokazuje różnice |

Przyciski: **Zapisz**, **Anuluj**.

### 5.4 PDF dla nabywcy

| Pole | Typ | Domyślnie | Zasady |
|---|---|---|---|
| Język | lista | polski dla nabywcy z NIP-em, angielski dla pozostałych | angielski, polski, czeski |
| Wersja dwujęzyczna (z polskim) | pole wyboru | nie | widoczne dla języka innego niż polski |
| Dołącz wersję polską | pole wyboru | tak | widoczne dla języka innego niż polski; tworzy drugi plik |
| Pokaż przeliczenie na złote | pole wyboru, osobne dla każdego tworzonego pliku | jak w formularzu faktury, a gdy tam nic nie zmieniono, jak ostatnio dla tego kontrahenta | widoczne dla waluty innej niż PLN; plik bez zaznaczenia nie ma ani kursu, ani przeliczenia. Przy polskim VAT kurs i VAT w złotych są zawsze |
| Rozumiem, chcę utworzyć PDF faktury poza KSeF | pole wyboru | nie | widoczne razem z ostrzeżeniem przy fakturze poza KSeF z datą wystawienia od 1.01.2027; bez zaznaczenia nie da się utworzyć PDF |

| Przycisk | Działanie |
|---|---|
| Utwórz PDF / Utwórz PDF ponownie | tworzy pliki dla wybranych ustawień; pliki w innych językach zostają |
| Pobierz PDF: (język) | osobny przycisk dla każdego gotowego pliku |

PDF ma kod QR i numer KSeF. Faktura poza KSeF ma PDF bez nich.

### Wystaw podobną

Tworzy wersję roboczą z danymi z formularza faktury: nabywcą, pozycjami, walutą, dodatkowym opisem, adnotacjami, formą
płatności, rachunkiem i oznaczeniem „Faktura poza KSeF”. Zmian z XML pobranego z KSeF nie przenosi. Ustawia od nowa:

- numer na kolejny w miesiącu,
- datę wystawienia i sprzedaży na dzisiejszą, a okres na „od dnia po poprzednim okresie do dzisiaj”,
- termin płatności: ten sam odstęp od daty wystawienia,
- kurs na średni NBP, a zapłatę na „niezapłacono”.

---

## 6. Kontrahenci

Lista w kolejności alfabetycznej: nazwa, identyfikator z rodzajem (NIP, VAT UE albo kraj, który nadał numer), adres.
Formularz otwiera się obok listy, a edytowany kontrahent jest podświetlony. Na wąskim ekranie formularz zastępuje listę.

| Przycisk | Działanie |
|---|---|
| Dodaj kontrahenta | otwiera formularz |
| Edytuj | otwiera formularz z danymi |
| Usuń | po potwierdzeniu; wystawione faktury się nie zmieniają |

Formularz ma te same pola, zasady i sprawdzanie w VIES co [nabywca na fakturze](#43-nabywca), oprócz listy
„Zapisany kontrahent”. Przyciski: **Zapisz**, **Anuluj**. Dwóch kontrahentów z tym samym identyfikatorem nie da się zapisać;
kontrahenci bez identyfikatora mogą się powtarzać.

---

## 7. Moja firma

Dane sprzedawcy na nowych fakturach. Wystawione faktury zachowują dane z dnia wystawienia.

**Dane sprzedawcy i kontakt**

| Pole | Typ | Wymagane | Domyślnie | Zasady |
|---|---|---|---|---|
| NIP | tekst | tak | puste | 10 cyfr z poprawną sumą kontrolną; ten sam, na który logujesz się do KSeF |
| Status podatnika VAT | lista | tak | czynny podatnik VAT | albo zwolniony z VAT (np. art. 113): wtedy dostępne są tylko stawki zw., np I i np II |
| Pełna nazwa firmy | tekst | tak | puste | do 512 znaków |
| Adres, linia 1 | tekst | tak | puste | ulica i numer, do 512 znaków |
| Adres, linia 2 | tekst | — | puste | kod pocztowy i miejscowość, do 512 znaków |
| Kraj | lista | tak | Polska | 254 kraje |
| E-mail | e-mail | — | puste | do 255 znaków; trafia na fakturę |
| Telefon | telefon | — | puste | do 16 znaków; trafia na fakturę |

**Rachunek** podpowiadany na nowych fakturach

| Pole | Typ | Wymagane | Zasady |
|---|---|---|---|
| Numer rachunku (IBAN) | tekst | — | suma kontrolna; do polskiego numeru `PL` dopisuje się samo |
| SWIFT/BIC | tekst | — | 8 lub 11 znaków |
| Nazwa banku | tekst | — | do 256 znaków |

Przycisk **Zapisz**; po zapisie pojawia się „Zapisano.”.

---

## 8. Koszty

Prosta ewidencja kosztów w złotych, niezależna od faktur. Sumy z miesiąca są też w [Podsumowaniu](#9-podsumowanie).

**Miesiąc:** strzałki ‹ › (poprzedni i następny) albo wybór z kalendarza. Suma kosztów brutto jest nad listą pozycji.

**Dodaj koszt**

| Pole | Typ | Wymagane | Domyślnie | Zasady |
|---|---|---|---|---|
| Data | data | tak | dzisiaj | lata 2000–2100 |
| Kwota brutto (zł) | liczba | tak | puste | większa od zera, do 1 000 000,00 zł |
| Opis | tekst | tak | puste | do 200 znaków |
| Kategoria | lista | tak | Biuro | Biuro, Paliwo, Sprzęt, Oprogramowanie, Telefon/Internet, Usługi, Inne |

Przycisk **Dodaj**. Jeśli data jest z innego miesiąca, strona przełącza się na ten miesiąc.

**Lista pozycji:** data, opis, kategoria, kwota i przycisk **Usuń**. Najnowsze są na górze. Zapisanego kosztu nie można edytować.

---

## 9. Podsumowanie

Przychód, dane do VAT-UE, koszty i dochód z jednego miesiąca. Strona niczego nie zmienia w fakturach.

| Element | Działanie |
|---|---|
| Miesiąc | strzałki ‹ › albo wybór z kalendarza, jak w Kosztach; domyślnie bieżący |
| Pobierz CSV | cała strona w pliku dla Excela (UTF-8, średnik, przecinek dziesiętny), w języku interfejsu |

Na górze jest działanie **Przychód netto − Koszty brutto = Dochód** z liczbą faktur i kategorii kosztów.

**Zasada:** faktura należy do miesiąca, w którym wykonano usługę lub dostawę (dla okresu liczy się jego ostatni dzień),
a nie do miesiąca wystawienia. Bez osobnej daty wykonania liczy się data wystawienia. Wersje robocze są pomijane.

### Przychód

Tabela: numer (link do faktury), nabywca, data wykonania, netto w walucie faktury, kurs zapisany w fakturze i netto
w złotych. Pod nią jest **Suma netto**. Faktura bez zapisanego kursu ma dopisek „brak kursu” i nie wchodzi do sumy,
a strona informuje, że suma jest niepełna. Dotyczy to pliku z KSeF z różnymi
kursami w pozycjach oraz faktur poza KSeF, dla których NBP nie podał kursu albo wystawionych w wersji do 0.2.0 bez
przeliczenia. Tym ostatnim wystarczy otworzyć stronę faktury: aplikacja uzupełni wtedy kurs.

### VAT-UE (informacja podsumowująca)

Tylko stawki np II (usługi) i 0% WDT (dostawa towarów), zsumowane dla każdego nabywcy.

| Kolumna | Zawartość |
|---|---|
| Kod kraju, Numer VAT | numer VAT UE nabywcy podzielony tak jak w formularzu VAT-UE |
| Rodzaj | usługi albo dostawa towarów; transakcja trójstronna ma osobny wiersz |
| Netto, pełne złote | suma zaokrąglona do złotówki |
| Kopiuj | kopiuje kod kraju, numer i kwotę, rozdzielone tabulatorami |

- Usługi są w miesiącu wykonania, a WDT w miesiącu wystawienia faktury, najpóźniej 15. dnia miesiąca po dostawie.
  Dlatego WDT może być tu w innym miesiącu niż w przychodzie.
- **Termin złożenia** to 25. dzień następnego miesiąca, a gdy wypada w dzień wolny, najbliższy dzień roboczy.
  Na przykład za listopad 2026 jest to 28.12.2026. Widać go, gdy jest co wykazać.
- Faktura bez zapisanego kursu jest pomijana, a strona informuje, że zestawienie jest niepełne.

### Koszty i dochód

- **Koszty:** sumy brutto według kategorii i razem. Pasek porównuje kategorię z największą w miesiącu.
- **Dochód:** przychód netto minus koszty brutto, z podpisem „Dochód orientacyjny – bez korekt i składek ZUS”.
  Czynny podatnik VAT, który ma koszty w tym miesiącu, widzi też uwagę, że przy odliczaniu VAT od zakupów dochód jest wyższy.

---

## 10. Kopia zapasowa

### Pobieranie

**Pobierz kopię zapasową** tworzy plik `fakturownik-backup-RRRR-MM-DD-HHMM.zip` z całą bazą oraz osobnymi plikami XML,
UPO i PDF. Plik nie jest zaszyfrowany i zawiera dane kontrahentów. Nie ma w nim hasła do aplikacji ani pliku `.env`.

### Kopie na serwerze

Lista od najnowszej: data, rodzaj, rozmiar i przycisk **Pobierz**.

| Rodzaj | Kiedy powstaje |
|---|---|
| dzienna | sama, raz dziennie |
| sprzed przywrócenia | przed każdym przywracaniem, z danymi, które zostaną zastąpione |

Z każdego rodzaju zostaje 14 najnowszych; liczbę ustawia się na serwerze (`BACKUP_KEEP`, `0` wyłącza kopie dzienne).
Kopie leżą na tym samym dysku co baza, więc co jakiś czas trzeba pobrać kopię na swój komputer.

### Przywróć z kopii

| Krok | Działanie |
|---|---|
| Plik kopii | wybór pliku ZIP pobranego z aplikacji, do 200 MB |
| Sprawdź plik | sprawdza sumy kontrolne i wersję. Pokazuje datę kopii, wersję aplikacji oraz liczbę faktur, kosztów i kontrahentów w kopii i teraz w aplikacji. Danych nie zmienia |
| Zastąp obecne dane | po potwierdzeniu zastępuje **wszystkie** dane danymi z kopii; wcześniej serwer zapisuje kopię obecnych |

- Sprawdzony plik czeka na potwierdzenie 15 minut. Potem trzeba go sprawdzić ponownie.
- Kopię ze starszej wersji aplikacji można przywrócić. Kopia z nowszej jest odrzucana z prośbą o aktualizację.
- Uszkodzony plik, brakujący plik w środku albo zła suma kontrolna dają komunikat pod polem, a dane się nie zmieniają.
- Gdy kopia pochodzi z innego środowiska KSeF niż serwer, jest ostrzeżenie o kodach QR i linkach.
- Po przywróceniu nadal jesteś zalogowany.

---

## 11. Czego nie ma w interfejsie

- faktur korygujących, zaliczkowych, rozliczeniowych i uproszczonych,
- wysyłki do KSeF z aplikacji: plik XML wysyłasz sam w Aplikacji Podatnika,
- wysyłania faktur e-mailem,
- rabatów, procedury marży, załączników i dodatkowych podmiotów (np. odbiorcy innego niż nabywca),
- wielu użytkowników i wielu firm,
- edycji zapisanego kosztu, numeru dokumentu i sprzedawcy przy koszcie,
- eksportu list faktur i kosztów (jest tylko CSV z podsumowania miesiąca),
- zmiany hasła.

Plany na kolejne wersje: [ROADMAP.md](ROADMAP.md).

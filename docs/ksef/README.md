# Materiały Ministerstwa Finansów

Pobrane 2026-12-29. Pliki `.xsd` i `.xml` są zapisane **bajt w bajt** (pilnuje tego `.gitattributes`).

| Katalog | Zawartość | Źródło |
|---|---|---|
| `schemy/` | schemat FA(3) `1-0E` i schematy bazowe | [CRD ePUAP, wzór 13775](http://crd.gov.pl/wzor/2025/06/25/13775/) |
| `przyklady/` | 26 przykładowych faktur FA(3) (nazwy plików skrócone) | [ksef.podatki.gov.pl, pliki do pobrania](https://ksef.podatki.gov.pl/pliki-do-pobrania-ksef-20/) |
| `upo/` | schemat UPO 4.3 i przykłady | [CIRFMF/ksef-docs](https://github.com/CIRFMF/ksef-docs) (`ac7de0f`, licencja MIT) |

SHA-256 schematu `schemat.xsd`: `b646b6b525f51adf1bb2545f111fc8ca6e7aa6dd2f98948f1667d3695c06d958`
(identyczny w CRD i w repozytorium `ksef-docs`).

Aplikacja używa kopii osadzonej w `backend/internal/validate/schemas/`. Różni się ona wyłącznie adresami
`schemaLocation` (ścieżki lokalne zamiast `http://crd.gov.pl/...`), żeby walidacja nie wymagała sieci.
Zgodność obu kopii sprawdza test.

Dokumenty, których nie trzymamy w repozytorium ze względu na rozmiar:

- [Broszura informacyjna FA(3)](https://ksef.podatki.gov.pl/media/nuclnu0w/broszura-informacyjna-dotyczaca-struktury-logicznej-fa-3.pdf)
- [Podręcznik KSeF 2.0, cz. II](https://ksef.podatki.gov.pl/media/rronoxyt/podrecznik-ksef-20-cz-ii-wystawianie-i-otrzymywanie-faktur-w-ksef-06082026.pdf)
- [Podręcznik Aplikacji Podatnika KSeF](https://ksef.podatki.gov.pl/media/qocjn3ai/podrecznik-uzytkownika-aplikacji-podatnika-ksef-20_06082026.pdf)
- [Kody QR](https://github.com/CIRFMF/ksef-docs/blob/main/kody-qr.md), [numer KSeF](https://github.com/CIRFMF/ksef-docs/blob/main/faktury/numer-ksef.md), [weryfikacja faktury](https://github.com/CIRFMF/ksef-docs/blob/main/faktury/weryfikacja-faktury.md)

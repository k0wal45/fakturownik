package summary

import (
	"encoding/csv"
	"io"
	"strings"

	"github.com/k0wal45/fakturownik/internal/msg"
)

// WriteCSV zapisuje podsumowanie dla polskiego Excela: UTF-8 z BOM, średnik, przecinek dziesiętny.
func (r Report) WriteCSV(w io.Writer, lang string) error {
	if _, err := io.WriteString(w, "\uFEFF"); err != nil {
		return err
	}
	out := csv.NewWriter(w)
	out.Comma, out.UseCRLF = ';', true
	t := func(pl, en string) string { return msg.T(pl, en).In(lang) }
	netPLN := t("Netto PLN", "Net PLN")
	rows := [][]string{
		{t("Podsumowanie miesiąca", "Month summary"), r.Month},
		{},
		{t("Przychód", "Revenue")},
		{t("Numer", "Number"), t("Nabywca", "Buyer"), t("Data wykonania", "Completion date"), t("Netto", "Net"), t("Waluta", "Currency"), t("Kurs", "Rate"), netPLN},
	}
	for _, v := range r.Invoices {
		converted := t("brak kursu", "no rate")
		if v.NetPLN != nil {
			converted = number(*v.NetPLN)
		}
		rows = append(rows, []string{invoiceNumber(v.Number), text(v.Buyer), v.SaleDate, number(v.Net), v.Currency, number(v.Rate), converted})
	}
	rows = append(rows,
		[]string{t("Suma", "Total"), "", "", "", "", "", number(r.Revenue)},
		[]string{},
		[]string{"VAT-UE", t("termin", "due"), r.VATUEDeadline},
		[]string{t("Kod kraju", "Country code"), t("Numer VAT UE", "EU VAT number"), t("Rodzaj", "Type"), netPLN})
	for _, v := range r.VATUE {
		kind := t("usługi", "services")
		if v.Kind == Goods {
			kind = t("dostawa towarów", "supply of goods")
		}
		if v.Triangular {
			kind += t(" (transakcja trójstronna)", " (triangular transaction)")
		}
		// numer razem z prefiksem: sam „0123456789” Excel zamieniłby na liczbę bez zera
		rows = append(rows, []string{v.Country, text(v.Country + v.Number), kind, v.Total})
	}
	rows = append(rows,
		[]string{},
		[]string{t("Koszty", "Costs")},
		[]string{t("Kategoria", "Category"), t("Brutto PLN", "Gross PLN")})
	for _, c := range r.Costs {
		rows = append(rows, []string{text(c.Category), number(c.Total)})
	}
	rows = append(rows,
		[]string{t("Suma", "Total"), number(r.CostsTotal)},
		[]string{},
		[]string{t("Dochód orientacyjny – bez korekt i składek ZUS", "Estimated income – without corrections and social security contributions"), number(r.Income)})
	return out.WriteAll(rows)
}

func number(s string) string { return strings.Replace(s, ".", ",", 1) }

// invoiceNumber zapisuje numer jako ="1/12/2026". Bez tego Excel zamienia go na datę.
func invoiceNumber(s string) string { return `="` + strings.ReplaceAll(s, `"`, `""`) + `"` }

// text chroni przed wykonaniem treści faktury jako formuły po otwarciu pliku w Excelu.
func text(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

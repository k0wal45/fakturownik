// Package pdf rysuje wizualizację faktury z pliku FA(3).
//
// Danymi wejściowymi jest zawsze XML, a nie formularz: PDF pokazuje dokładnie
// to, co jest (albo będzie) w KSeF.
package pdf

import (
	"bytes"
	"fmt"
	"image/png"
	"slices"
	"strconv"
	"strings"

	"codeberg.org/go-pdf/fpdf"
	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/qr"
	"github.com/shopspring/decimal"

	"github.com/k0wal45/fakturownik/internal/fa3"
	"github.com/k0wal45/fakturownik/internal/model"
)

// Options to dane, których nie ma w pliku XML.
type Options struct {
	Lang   string // główny język
	Second string // drugi język wersji dwujęzycznej; pusty = jeden język
	Ksef   *Ksef  // nil dla faktury poza KSeF
	Rate   *Rate  // przeliczenie na złote; nil = tylko kurs z pliku XML
	// HideRate: wersja bez kursu i przeliczenia. Przy VAT w złotych kurs i tak zostaje.
	HideRate bool
	// Preview: podgląd przed wysłaniem do KSeF, ze znakiem wodnym na każdej stronie
	Preview bool
}

// Ksef to numer nadany przez KSeF i link z kodu QR.
type Ksef struct{ Number, URL string }

// Rate to kurs waluty. Table i Date są puste dla kursu wpisanego ręcznie.
type Rate struct {
	Value       decimal.Decimal
	Table, Date string
}

const (
	margin     = 15.0
	pageWidth  = 210.0
	pageHeight = 297.0
	content    = pageWidth - 2*margin
	bottom     = pageHeight - 20 // niżej jest stopka
	font       = "dejavu"
	qrSize     = 34.0
	qrColumn   = 54.0
	gap        = 6.0
)

type doc struct {
	*fpdf.Fpdf
	t  tr
	fa fa3.Faktura
	o  Options
	// pierwszy błąd odczytu; błędy rysowania zbiera sam fpdf
	err error
}

// Render tworzy PDF. Faktura musi pochodzić z fa3.Parse.
func Render(fa fa3.Faktura, o Options) ([]byte, error) {
	langs := []string{o.Lang}
	if o.Second != "" && o.Second != o.Lang {
		langs = append(langs, o.Second)
	}
	t, err := newTr(langs...)
	if err != nil {
		return nil, err
	}
	d := &doc{Fpdf: fpdf.New("P", "mm", "A4", ""), t: t, fa: fa, o: o}
	d.AddUTF8FontFromBytes(font, "", regularFont)
	d.AddUTF8FontFromBytes(font, "B", boldFont)
	d.SetMargins(margin, margin, margin)
	d.SetAutoPageBreak(false, 0) // o podziale decyduje need()
	d.SetCellMargin(0)
	d.SetTitle(d.clean(t.text("title")+" "+fa.Fa.P2), true)
	d.SetAuthor(d.clean(fa.Podmiot1.DaneIdentyfikacyjne.Nazwa), true)
	d.SetCreator("Fakturownik", true)
	d.SetLang(o.Lang)
	if o.Preview {
		d.SetHeaderFunc(d.watermark)
	}
	d.AddPage()

	d.header()
	d.parties()
	d.items()
	d.summary()
	d.conversion()
	d.annotations()
	d.payment()
	d.notes()
	d.footers()

	if d.err != nil {
		return nil, d.err
	}
	var buf bytes.Buffer
	if err := d.Output(&buf); err != nil {
		return nil, fmt.Errorf("tworzenie PDF: %w", err)
	}
	return buf.Bytes(), nil
}

// watermark odróżnia podgląd od faktury dla nabywcy. Jest rysowany przed treścią, więc jej nie zasłania.
func (d *doc) watermark() {
	const x, y = pageWidth / 2, pageHeight / 2
	text := d.t.text("preview")
	d.style("B", 90)
	d.SetTextColor(228, 232, 238)
	d.TransformBegin()
	d.TransformRotate(50, x, y)
	d.Text(x-d.GetStringWidth(text)/2, y, text)
	d.TransformEnd()
}

// ---------- klocki ----------

func (d *doc) clean(s string) string {
	out, _, err := printable(model.CleanText(s))
	d.fail(err)
	return out
}

func (d *doc) fail(err error) {
	if d.err == nil {
		d.err = err
	}
}

func (d *doc) amount(s string) decimal.Decimal {
	if s == "" {
		return decimal.Zero
	}
	v, err := decimal.NewFromString(s)
	d.fail(err)
	return v
}

func (d *doc) money(v decimal.Decimal) string { return d.t.number(v, 2) }

func (d *doc) style(style string, size float64) { d.SetFont(font, style, size) }

func (d *doc) muted() { d.SetTextColor(95, 105, 120) }
func (d *doc) dark()  { d.SetTextColor(20, 28, 40) }

func lineHeight(size float64) float64 { return size * 0.46 }

// need przechodzi na nową stronę, gdy na bieżącej nie zmieści się h milimetrów.
func (d *doc) need(h float64) bool {
	if d.GetY()+h <= bottom {
		return false
	}
	d.nextPage()
	return true
}

// nextPage: druga kolumna (nabywca) może wejść na stronę dodaną już przez pierwszą.
func (d *doc) nextPage() {
	if d.PageNo() < d.PageCount() {
		d.SetPage(d.PageNo() + 1)
		d.SetXY(margin, margin)
		return
	}
	d.AddPage()
}

// block pisze tekst zawijany do szerokości w, od bieżącej wysokości.
func (d *doc) block(x, w float64, text, style string, size float64) {
	h := lineHeight(size)
	d.style(style, size)
	for _, line := range d.SplitText(d.clean(text), w) {
		if d.need(h) {
			d.style(style, size)
		}
		d.SetX(x)
		d.CellFormat(w, h, strings.TrimSpace(line), "", 1, "L", false, 0, "")
	}
}

func (d *doc) heading(text string) {
	d.need(18) // nagłówek nie zostaje sam na dole strony
	d.Ln(gap)
	d.dark()
	d.block(margin, content, text, "B", 10)
	d.Ln(1)
}

// fact pisze "etykieta: wartość" w kolumnie.
func (d *doc) fact(x, labelWidth, w float64, label, value string) {
	if value == "" {
		return
	}
	const size = 8.5
	d.style("", size)
	labels := d.SplitText(d.clean(label), labelWidth-2)
	values := d.SplitText(d.clean(value), w-labelWidth)
	h := lineHeight(size)
	for i := range max(len(labels), len(values)) {
		d.need(h)
		d.style("", size)
		if i < len(labels) {
			d.muted()
			d.SetX(x)
			d.CellFormat(labelWidth, h, strings.TrimSpace(labels[i]), "", 0, "L", false, 0, "")
		}
		if i < len(values) {
			d.dark()
			d.SetX(x + labelWidth)
			d.CellFormat(w-labelWidth, h, strings.TrimSpace(values[i]), "", 0, "L", false, 0, "")
		}
		d.Ln(h)
	}
	d.Ln(0.6)
}

type column struct {
	title string
	width float64
	align string
}

const cellPadding = 1.7

// row rysuje wiersz tabeli o wysokości najwyższej komórki i zwraca false, gdy się nie mieści.
func (d *doc) row(cols []column, cells []string, style string, fill, force bool) bool {
	const size = 8
	h := lineHeight(size)
	d.style(style, size)
	split := make([][]string, len(cols))
	height := h
	for i, c := range cols {
		split[i] = d.SplitText(d.clean(cells[i]), c.width-2*cellPadding)
		height = max(height, h*float64(len(split[i])))
	}
	height += 2 * cellPadding
	if !force && d.GetY()+height > bottom {
		return false
	}
	x, y := margin, d.GetY()
	if fill {
		d.SetFillColor(234, 238, 244)
		d.Rect(margin, y, content, height, "F")
	}
	d.dark()
	for i, c := range cols {
		for n, line := range split[i] {
			d.SetXY(x+cellPadding, y+cellPadding+h*float64(n))
			d.CellFormat(c.width-2*cellPadding, h, strings.TrimSpace(line), "", 0, c.align, false, 0, "")
		}
		x += c.width
	}
	d.SetDrawColor(205, 212, 222)
	d.Line(margin, y+height, margin+content, y+height)
	d.SetXY(margin, y+height)
	return true
}

// table rysuje tabelę, powtarzając nagłówek na każdej stronie.
func (d *doc) table(cols []column, rows [][]string) {
	titles := make([]string, len(cols))
	for i, c := range cols {
		titles[i] = c.title
	}
	d.row(cols, titles, "B", true, true)
	for _, cells := range rows {
		if !d.row(cols, cells, "", false, false) {
			d.nextPage()
			d.row(cols, titles, "B", true, true)
			d.row(cols, cells, "", false, true)
		}
	}
}

// ---------- treść ----------

func (d *doc) header() {
	fa := d.fa.Fa
	top := d.GetY()
	width := content
	if d.o.Ksef != nil {
		width -= qrColumn + gap
		d.qrCode(margin+width+gap, top)
	}
	qrBottom := d.GetY()

	d.SetXY(margin, top)
	d.dark()
	d.block(margin, width, d.t.text("title"), "B", 18)
	d.block(margin, width, fa.P2, "B", 13)
	d.Ln(3)
	const label = 52
	facts := [][2]string{{"issueDate", d.t.date(fa.P1)}, {"issuePlace", fa.P1M}}
	if fa.P6 != "" {
		facts = append(facts, [2]string{"saleDate", d.t.date(fa.P6)})
	}
	if fa.OkresFa != nil {
		facts = append(facts, [2]string{"period", d.t.date(fa.OkresFa.Od) + " – " + d.t.date(fa.OkresFa.Do)})
	}
	for _, f := range facts {
		d.fact(margin, label, width, d.t.text(f[0]), f[1])
	}
	d.SetXY(margin, max(d.GetY(), qrBottom)+2)
}

// qrCode rysuje KOD I, a pod nim numer KSeF (wymóg MF: ksef-docs, kody-qr.md).
func (d *doc) qrCode(x, y float64) {
	code, err := qr.Encode(d.o.Ksef.URL, qr.M, qr.Auto)
	if err != nil {
		d.fail(fmt.Errorf("kod QR: %w", err))
		return
	}
	// całkowita skala: każdy moduł ma tyle samo pikseli
	size := code.Bounds().Dx() * 8
	scaled, err := barcode.Scale(code, size, size)
	if err != nil {
		d.fail(fmt.Errorf("kod QR: %w", err))
		return
	}
	var img bytes.Buffer
	if err := png.Encode(&img, scaled); err != nil {
		d.fail(fmt.Errorf("kod QR: %w", err))
		return
	}
	opt := fpdf.ImageOptions{ImageType: "PNG"}
	d.RegisterImageOptionsReader("qr", opt, &img)
	left := x + (qrColumn-qrSize)/2
	d.ImageOptions("qr", left, y, qrSize, qrSize, false, opt, 0, d.o.Ksef.URL)
	// odstęp to strefa ciszy kodu (4 moduły)
	d.SetXY(x, y+qrSize+3.5)
	d.dark()
	d.style("", 6.8)
	d.CellFormat(qrColumn, 3.4, d.o.Ksef.Number, "", 2, "C", false, 0, "")
	d.muted()
	d.style("", 6.5)
	for _, line := range d.t.lines("verify") {
		d.CellFormat(qrColumn, 3.2, line, "", 2, "C", false, 0, d.o.Ksef.URL)
	}
}

func (d *doc) parties() {
	const width = (content - gap) / 2
	d.need(40)
	d.Ln(gap / 2)
	page, top := d.PageNo(), d.GetY()
	s := d.fa.Podmiot1
	d.party(margin, width, "seller", s.DaneIdentyfikacyjne.Nazwa, &s.Adres, s.DaneKontaktowe, d.sellerIDs())
	endPage, end := d.PageNo(), d.GetY()

	d.SetPage(page)
	d.SetY(top)
	b := d.fa.Podmiot2
	d.party(margin+width+gap, width, "buyer", b.DaneIdentyfikacyjne.Nazwa, b.Adres, b.DaneKontaktowe, d.buyerIDs())
	if d.PageNo() < endPage || d.PageNo() == endPage && d.GetY() < end {
		d.SetPage(endPage)
		d.SetY(end)
	}
	d.Ln(gap)
}

func (d *doc) sellerIDs() [][2]string {
	s := d.fa.Podmiot1
	ids := [][2]string{{d.t.text("nip"), s.DaneIdentyfikacyjne.NIP}}
	if s.PrefiksPodatnika != "" {
		ids = append(ids, [2]string{d.t.text("vatId"), s.PrefiksPodatnika + s.DaneIdentyfikacyjne.NIP})
	}
	return ids
}

func (d *doc) buyerIDs() [][2]string {
	b := d.fa.Podmiot2
	id := b.DaneIdentyfikacyjne
	var ids [][2]string
	switch {
	case id.NIP != "":
		ids = append(ids, [2]string{d.t.text("nip"), id.NIP})
	case id.NrVatUE != "":
		ids = append(ids, [2]string{d.t.text("vatId"), id.KodUE + id.NrVatUE})
	case id.NrID != "":
		ids = append(ids, [2]string{d.t.text("taxId"), strings.TrimSpace(id.KodKraju + " " + id.NrID)})
	}
	return append(ids, [2]string{d.t.text("customerNumber"), b.NrKlienta})
}

func (d *doc) party(x, w float64, role, name string, address *fa3.Adres, contacts []fa3.DaneKontaktowe, ids [][2]string) {
	d.muted()
	d.block(x, w, d.t.text(role), "", 8.5)
	d.Ln(0.8)
	d.dark()
	if name != "" {
		d.block(x, w, name, "B", 10)
	}
	if address != nil {
		for _, line := range []string{address.AdresL1, address.AdresL2, d.t.country(address.KodKraju)} {
			if line != "" {
				d.block(x, w, line, "", 9)
			}
		}
	}
	d.Ln(1.2)
	const label = 34
	for _, id := range ids {
		d.fact(x, label, w, id[0], id[1])
	}
	for _, c := range contacts {
		d.fact(x, label, w, d.t.text("email"), c.Email)
		d.fact(x, label, w, d.t.text("phone"), c.Telefon)
	}
}

func (d *doc) items() {
	currency := " (" + d.fa.Fa.KodWaluty + ")"
	cols := []column{
		{d.t.text("no"), 11, "L"}, {d.t.text("name"), 0, "L"}, {d.t.text("unit"), 18, "L"}, {d.t.text("quantity"), 20, "R"},
		{d.t.text("unitPrice") + currency, 26, "R"}, {d.t.text("vatRate"), 24, "L"}, {d.t.text("net") + currency, 28, "R"},
	}
	fillWidth(cols)
	var rows [][]string
	for _, l := range d.fa.Fa.FaWiersz {
		name := l.P7
		for _, c := range [][2]string{{"PKWiU ", l.PKWiU}, {"CN ", l.CN}, {"", l.GTU}} {
			if c[1] != "" {
				name += ", " + c[0] + c[1]
			}
		}
		rows = append(rows, []string{
			l.NrWierszaFa, name, d.t.unit(l.P8A), d.optional(l.P8B, 0), d.optional(l.P9A, 2), d.t.vatRate(l.P12), d.optional(l.P11, 2),
		})
	}
	d.table(cols, rows)
}

// fillWidth oddaje kolumnie o szerokości 0 resztę miejsca.
func fillWidth(cols []column) {
	rest := content
	for _, c := range cols {
		rest -= c.width
	}
	for i := range cols {
		if cols[i].width == 0 {
			cols[i].width = rest
		}
	}
}

// optional formatuje liczbę, której XSD nie wymaga.
func (d *doc) optional(s string, places int32) string {
	if s == "" {
		return ""
	}
	return d.t.number(d.amount(s), places)
}

// group to suma jednego pola P_13_x wraz z podatkiem.
type group struct {
	rates            []string
	net, vat, vatPLN string
	taxed            bool
}

func groups(fa fa3.Fa) []group {
	all := []group{
		{rates: []string{"23", "22"}, net: fa.P13_1, vat: fa.P14_1, vatPLN: fa.P14_1W, taxed: true},
		{rates: []string{"8", "7"}, net: fa.P13_2, vat: fa.P14_2, vatPLN: fa.P14_2W, taxed: true},
		{rates: []string{"5"}, net: fa.P13_3, vat: fa.P14_3, vatPLN: fa.P14_3W, taxed: true},
		{rates: []string{"4", "3"}, net: fa.P13_4, vat: fa.P14_4, vatPLN: fa.P14_4W, taxed: true},
		{rates: []string{"0 KR"}, net: fa.P13_6_1},
		{rates: []string{model.RateWDT}, net: fa.P13_6_2},
		{rates: []string{"0 EX"}, net: fa.P13_6_3},
		{rates: []string{model.RateZW}, net: fa.P13_7},
		{rates: []string{model.RateNpI}, net: fa.P13_8},
		{rates: []string{model.RateNpII}, net: fa.P13_9},
		{rates: []string{model.RateOO}, net: fa.P13_10},
	}
	var out []group
	for _, g := range all {
		if g.net == "" && g.vat == "" {
			continue
		}
		// wspólne pole dwóch stawek: pokaż te, które są w pozycjach
		used := slices.DeleteFunc(slices.Clone(g.rates), func(rate string) bool {
			return !slices.ContainsFunc(fa.FaWiersz, func(l fa3.FaWiersz) bool { return l.P12 == rate })
		})
		if len(used) > 0 {
			g.rates = used
		}
		out = append(out, g)
	}
	return out
}

func (d *doc) summary() {
	fa := d.fa.Fa
	currency := " (" + fa.KodWaluty + ")"
	list := groups(fa)
	withPLN := slices.ContainsFunc(list, func(g group) bool { return g.vatPLN != "" })
	cols := []column{{d.t.text("vatRate"), 0, "L"}, {d.t.text("net") + currency, 32, "R"}, {d.t.text("vat") + currency, 32, "R"}}
	if withPLN {
		cols = append(cols, column{d.t.text("vatPln"), 32, "R"})
	}
	cols = append(cols, column{d.t.text("gross") + currency, 36, "R"})
	fillWidth(cols)

	var rows [][]string
	var net, vat, pln decimal.Decimal
	line := func(name string, n, v, p decimal.Decimal, taxed bool) []string {
		cells := []string{name, d.money(n), d.money(v)}
		switch {
		case withPLN && taxed:
			cells = append(cells, d.money(p))
		case withPLN:
			cells = append(cells, "")
		}
		return append(cells, d.money(n.Add(v)))
	}
	for _, g := range list {
		n, v, p := d.amount(g.net), d.amount(g.vat), d.amount(g.vatPLN)
		net, vat, pln = net.Add(n), vat.Add(v), pln.Add(p)
		names := make([]string, len(g.rates))
		for i, r := range g.rates {
			names[i] = d.t.vatRate(r)
		}
		rows = append(rows, line(strings.Join(names, ", "), n, v, p, g.taxed && g.vatPLN != ""))
	}
	if len(rows) > 1 {
		rows = append(rows, line(d.t.text("total"), net, vat, pln, true))
	}
	d.need(34)
	d.Ln(gap)
	d.table(cols, rows)

	// P_15 pochodzi wprost z faktury, a nie z sumowania powyżej
	d.need(12)
	d.Ln(3)
	d.style("B", 12)
	value := d.money(d.amount(fa.P15)) + " " + fa.KodWaluty
	valueWidth := d.GetStringWidth(value) + 2
	h := lineHeight(12) + 1
	d.dark()
	d.style("B", 10)
	d.CellFormat(content-valueWidth, h, d.clean(d.t.text("amountDue"))+":  ", "", 0, "R", false, 0, "")
	d.style("B", 12)
	d.CellFormat(valueWidth, h, value, "", 1, "R", false, 0, "")
}

// lineRates to kursy zapisane w pozycjach faktury (KursWaluty), bez powtórzeń.
func lineRates(fa fa3.Fa) []string {
	var out []string
	for _, l := range fa.FaWiersz {
		if l.KursWaluty != "" && !slices.Contains(out, l.KursWaluty) {
			out = append(out, l.KursWaluty)
		}
	}
	return out
}

func (d *doc) conversion() {
	fa := d.fa.Fa
	rates := lineRates(fa)
	if fa.KodWaluty == "PLN" || (d.o.Rate == nil || d.o.HideRate) && len(rates) == 0 {
		return
	}
	if d.o.HideRate && !slices.ContainsFunc(groups(fa), func(g group) bool { return g.vatPLN != "" }) {
		return
	}
	const label = 60
	d.heading(d.t.text("conversion"))
	rate := func(v decimal.Decimal) string { return "1 " + fa.KodWaluty + " = " + d.t.number(v, 4) + " PLN" }
	if d.o.Rate == nil || d.o.HideRate {
		for _, r := range rates {
			d.fact(margin, label, content, d.t.text("rate"), rate(d.amount(r)))
		}
		return
	}
	r := *d.o.Rate
	d.fact(margin, label, content, d.t.text("rate"), rate(r.Value))
	if r.Table != "" {
		for _, line := range d.t.lines("nbpTable", "{table}", r.Table, "{date}", d.t.date(r.Date)) {
			d.fact(margin, label, content, " ", line)
		}
	}
	var net decimal.Decimal
	for _, g := range groups(fa) {
		net = net.Add(d.amount(g.net))
	}
	d.fact(margin, label, content, d.t.text("netPln"), d.money(net.Mul(r.Value).Round(2))+" PLN")
}

func (d *doc) annotations() {
	fa := d.fa.Fa
	a := fa.Adnotacje
	has := func(rate string) bool {
		return slices.ContainsFunc(fa.FaWiersz, func(l fa3.FaWiersz) bool { return l.P12 == rate })
	}
	var lines []string
	add := func(show bool, key string, args ...string) {
		if show {
			lines = append(lines, d.t.lines(key, args...)...)
		}
	}
	reverse := a.P18 == fa3.Yes
	add(reverse && has(model.RateNpII), "reverseChargeEU")
	add(reverse && !has(model.RateNpII), "reverseCharge")
	add(has(model.RateNpI) || has(model.RateNpII) && !reverse, "notSubject")
	add(has(model.RateWDT), "wdt")
	add(has("0 EX"), "export")
	basis := a.Zwolnienie.P19A + a.Zwolnienie.P19B + a.Zwolnienie.P19C // XSD: najwyżej jedno
	add(a.Zwolnienie.P19 == fa3.Yes, "exempt", "{basis}", basis)
	add(a.P16 == fa3.Yes, "cashMethod")
	add(a.P17 == fa3.Yes, "selfBilling")
	add(a.P18A == fa3.Yes, "splitPayment")
	add(a.P23 == fa3.Yes, "triangular")
	add(d.fa.Podmiot2.JST == fa3.Yes, "jst")
	add(d.fa.Podmiot2.GV == fa3.Yes, "gv")
	if len(lines) == 0 {
		return
	}
	d.heading(d.t.text("annotations"))
	for _, l := range lines {
		d.block(margin, content, l, "", 9)
		d.Ln(0.6)
	}
}

func (d *doc) payment() {
	p := d.fa.Fa.Platnosc
	if p == nil {
		return
	}
	const label = 60
	d.heading(d.t.text("payment"))
	if p.Zaplacono == fa3.Yes {
		d.fact(margin, label, content, d.t.text("paid"), d.t.date(p.DataZaplaty))
	}
	for _, t := range p.TerminPlatnosci {
		d.fact(margin, label, content, d.t.text("dueDate"), d.t.date(t.Termin))
	}
	if p.FormaPlatnosci != "" {
		d.fact(margin, label, content, d.t.text("method"), d.t.paymentMethod(p.FormaPlatnosci))
	}
	for _, r := range p.RachunekBankowy {
		d.fact(margin, label, content, d.t.text("iban"), groupIBAN(r.NrRB))
		d.fact(margin, label, content, d.t.text("swift"), r.SWIFT)
		d.fact(margin, label, content, d.t.text("bank"), r.NazwaBanku)
	}
}

// groupIBAN dzieli numer rachunku na czwórki, żeby dało się go przepisać.
func groupIBAN(s string) string {
	var b strings.Builder
	for i, r := range []rune(s) {
		if i > 0 && i%4 == 0 {
			b.WriteByte(' ')
		}
		b.WriteRune(r)
	}
	return b.String()
}

func (d *doc) notes() {
	list := d.fa.Fa.DodatkowyOpis
	if len(list) == 0 {
		return
	}
	d.heading(d.t.text("notes"))
	for _, n := range list {
		key := n.Klucz
		if n.NrWiersza != "" {
			key += " (" + d.t.text("item") + " " + n.NrWiersza + ")"
		}
		d.fact(margin, 60, content, key, n.Wartosc)
	}
}

// footers dopisuje stopki na końcu, gdy znana jest już liczba stron.
func (d *doc) footers() {
	pages := d.PageCount()
	for page := 1; page <= pages; page++ {
		d.SetPage(page)
		d.SetY(bottom + 11)
		d.muted()
		d.style("", 7)
		invoice := ""
		if parts := d.SplitText(d.clean(d.fa.Fa.P2), content/2); len(parts) > 0 {
			invoice = parts[0] // bardzo długi numer nie może wyjść poza stronę
		}
		number := strings.Join(d.t.lines("page", "{page}", strconv.Itoa(page), "{pages}", strconv.Itoa(pages)), " / ")
		d.CellFormat(content, 3.4, invoice+"  ·  "+number, "", 0, "R", false, 0, "")
	}
}

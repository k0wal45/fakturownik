// Package workdays zna dni wolne od pracy w Polsce (ustawa z 18 stycznia 1951 r.,
// Dz. U. z 2025 r. poz. 296). Daty mają postać RRRR-MM-DD.
package workdays

import "time"

// od 2025 r. Wigilia jest dniem wolnym (Dz. U. z 2024 r. poz. 1965)
const christmasEveSince = 2025

type day struct {
	month time.Month
	day   int
}

var fixed = map[day]bool{
	{time.January, 1}: true, {time.January, 6}: true, {time.May, 1}: true, {time.May, 3}: true, {time.August, 15}: true,
	{time.November, 1}: true, {time.November, 11}: true, {time.December, 25}: true, {time.December, 26}: true,
}

// Holiday mówi, czy dzień jest świętem ustawowym. Soboty i zwykłe niedziele nie są tu świętami.
func Holiday(d time.Time) bool {
	y, m, n := d.Date()
	if fixed[day{m, n}] || m == time.December && n == 24 && y >= christmasEveSince {
		return true
	}
	// Wielkanoc i poniedziałek po niej, Zielone Świątki, Boże Ciało
	switch time.Date(y, m, n, 0, 0, 0, 0, time.UTC).Sub(easter(y)) / (24 * time.Hour) {
	case 0, 1, 49, 60:
		return true
	}
	return false
}

// Working mówi, czy to dzień roboczy: nie sobota, nie niedziela i nie święto.
func Working(d time.Time) bool {
	return d.Weekday() != time.Saturday && d.Weekday() != time.Sunday && !Holiday(d)
}

// OnOrAfter zwraca podany dzień, a gdy jest wolny, najbliższy roboczy po nim.
// Tak przesuwa się termin podatkowy (art. 12 § 5 Ordynacji podatkowej).
func OnOrAfter(d time.Time) time.Time {
	for !Working(d) {
		d = d.AddDate(0, 0, 1)
	}
	return d
}

// easter liczy niedzielę wielkanocną (algorytm Meeusa/Jonesa/Butchera).
func easter(year int) time.Time {
	a, b, c := year%19, year/100, year%100
	d, e := b/4, b%4
	g := (8*b + 13) / 25
	h := (19*a + b - d - g + 15) % 30
	i, k := c/4, c%4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	n := h + l - 7*m + 114
	return time.Date(year, time.Month(n/31), n%31+1, 0, 0, 0, 0, time.UTC)
}

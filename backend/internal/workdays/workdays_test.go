package workdays

import (
	"slices"
	"testing"
	"time"
)

func parse(t *testing.T, s string) time.Time {
	t.Helper()
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func holidays(year int) (out []string) {
	for d := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC); d.Year() == year; d = d.AddDate(0, 0, 1) {
		if Holiday(d) {
			out = append(out, d.Format("01-02"))
		}
	}
	return out
}

func TestHolidays(t *testing.T) {
	for year, want := range map[int][]string{
		2024: {"01-01", "01-06", "03-31", "04-01", "05-01", "05-03", "05-19", "05-30", "08-15", "11-01", "11-11", "12-25", "12-26"},
		2026: {"01-01", "01-06", "04-05", "04-06", "05-01", "05-03", "05-24", "06-04", "08-15", "11-01", "11-11", "12-24", "12-25", "12-26"},
		2027: {"01-01", "01-06", "03-28", "03-29", "05-01", "05-03", "05-16", "05-27", "08-15", "11-01", "11-11", "12-24", "12-25", "12-26"},
	} {
		if got := holidays(year); !slices.Equal(got, want) {
			t.Errorf("%d: %v\noczekiwano %v", year, got, want)
		}
	}
}

func TestEaster(t *testing.T) {
	// daty skrajne i zwykłe, także z wyjątkami algorytmu (1954, 1981)
	for year, want := range map[int]string{1954: "04-18", 1981: "04-19", 2008: "03-23", 2025: "04-20", 2030: "04-21", 2038: "04-25", 2049: "04-18"} {
		if got := easter(year).Format("01-02"); got != want {
			t.Errorf("%d: %s, oczekiwano %s", year, got, want)
		}
	}
}

func TestOnOrAfter(t *testing.T) {
	for in, want := range map[string]string{
		"2026-12-25": "2026-12-28", // piątek świąteczny, sobota, niedziela
		"2026-11-25": "2026-11-25",
		"2026-07-25": "2026-07-27", // sobota
		"2027-01-01": "2027-01-04",
	} {
		if got := OnOrAfter(parse(t, in)).Format(time.DateOnly); got != want {
			t.Errorf("%s: %s, oczekiwano %s", in, got, want)
		}
	}
	// godzina i strefa nie zmieniają dnia
	warsaw := time.FixedZone("CET", 3600)
	if !Holiday(time.Date(2026, 4, 6, 0, 30, 0, 0, warsaw)) || Holiday(time.Date(2026, 4, 7, 0, 30, 0, 0, warsaw)) {
		t.Error("poniedziałek wielkanocny w czasie polskim")
	}
}

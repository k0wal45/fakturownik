package model

import (
	"fmt"
	"regexp"

	"github.com/shopspring/decimal"
)

// Limity cyfr: część ułamkowa z XSD (TIlosci: 6, TKwotowy2: 8), część całkowita
// ograniczona tak, żeby iloczyn mieścił się w typie TKwotowy.
const (
	maxIntDigits      = 9
	quantityFraction  = 6
	unitPriceFraction = 8
	rateFraction      = 6
)

var numberPatterns = map[int]*regexp.Regexp{
	quantityFraction:  regexp.MustCompile(fmt.Sprintf(`^\d{1,%d}(\.\d{1,%d})?$`, maxIntDigits, quantityFraction)),
	unitPriceFraction: regexp.MustCompile(fmt.Sprintf(`^\d{1,%d}(\.\d{1,%d})?$`, maxIntDigits, unitPriceFraction)),
}

// parseNumber dopuszcza tylko zwykły zapis dziesiętny. Wyrażenie regularne jest
// sprawdzane PRZED parsowaniem: decimal przyjąłby też "1e999999999", a operacje
// na takiej liczbie zajęłyby całą pamięć.
func parseNumber(s string, fraction int) (decimal.Decimal, bool) {
	if !numberPatterns[fraction].MatchString(s) {
		return decimal.Zero, false
	}
	d, err := decimal.NewFromString(s)
	return d, err == nil
}

// ParseQuantity czyta ilość (P_8B): do 6 miejsc po kropce, większa od zera.
func ParseQuantity(s string) (decimal.Decimal, bool) {
	d, ok := parseNumber(s, quantityFraction)
	return d, ok && d.IsPositive()
}

// ParseUnitPrice czyta cenę netto (P_9A): do 8 miejsc po kropce, nieujemna.
func ParseUnitPrice(s string) (decimal.Decimal, bool) {
	return parseNumber(s, unitPriceFraction)
}

// ParseRate czyta kurs waluty: do 6 miejsc po kropce, większy od zera.
func ParseRate(s string) (decimal.Decimal, bool) {
	d, ok := parseNumber(s, rateFraction)
	return d, ok && d.IsPositive()
}

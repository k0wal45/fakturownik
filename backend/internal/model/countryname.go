package model

import (
	"golang.org/x/text/language"
	"golang.org/x/text/language/display"
)

var regionNamers = map[string]display.Namer{
	"pl": display.Regions(language.Polish),
	"en": display.Regions(language.English),
	"cs": display.Regions(language.Czech),
}

// kody, których nie ma w ISO 3166-1
var extraRegions = map[string]map[string]string{
	"XI": {"pl": "Irlandia Północna", "en": "Northern Ireland", "cs": "Severní Irsko"},
}

// CountryName zwraca nazwę kraju w języku pl, en albo cs; dla nieznanego kodu sam kod.
func CountryName(code, lang string) string {
	if n, ok := extraRegions[code][lang]; ok {
		return n
	}
	if code == "EL" { // prefiks VAT Grecji
		code = "GR"
	}
	region, err := language.ParseRegion(code)
	if err != nil {
		return code
	}
	if namer := regionNamers[lang]; namer != nil {
		if n := namer.Name(region); n != "" {
			return n
		}
	}
	return code
}

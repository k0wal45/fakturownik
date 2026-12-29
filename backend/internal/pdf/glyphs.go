package pdf

import (
	_ "embed"
	"slices"
	"strings"
	"sync"

	"golang.org/x/image/font/sfnt"
	"golang.org/x/text/unicode/norm"
)

// DejaVu Sans Condensed 2.37 (licencja: fonts/LICENSE).
var (
	//go:embed fonts/DejaVuSansCondensed.ttf
	regularFont []byte
	//go:embed fonts/DejaVuSansCondensed-Bold.ttf
	boldFont []byte
)

// placeholder zastępuje znak, którego nie ma w czcionce.
const placeholder = '□'

var parsedFonts = sync.OnceValues(func() ([]*sfnt.Font, error) {
	var out []*sfnt.Font
	for _, data := range [][]byte{regularFont, boldFont} {
		f, err := sfnt.Parse(data)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, nil
})

// printable zamienia znaki spoza czcionki na □ i zwraca listę zamienionych.
// Biblioteka PDF obsługuje tylko podstawową płaszczyznę Unicode, więc emoji odpadają zawsze.
func printable(s string) (string, []rune, error) {
	fonts, err := parsedFonts()
	if err != nil {
		return "", nil, err
	}
	var buf sfnt.Buffer
	var missing []rune
	out := strings.Map(func(r rune) rune {
		if r < 0x80 {
			return r
		}
		ok := r <= 0xFFFF
		for _, f := range fonts {
			if i, e := f.GlyphIndex(&buf, r); e != nil || i == 0 {
				ok = false
			}
		}
		if ok {
			return r
		}
		if !slices.Contains(missing, r) {
			missing = append(missing, r)
		}
		return placeholder
	}, norm.NFC.String(s))
	return out, missing, nil
}

// Missing zwraca znaki z tekstu (np. z pliku XML), których PDF nie pokaże.
func Missing(text string) (string, error) {
	_, missing, err := printable(text)
	return string(missing), err
}

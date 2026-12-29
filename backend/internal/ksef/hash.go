// Package ksef zawiera to, co wiąże fakturę z KSeF: skrót pliku, link w kodzie
// QR, numer KSeF i UPO.
package ksef

import (
	"crypto/sha256"
	"encoding/base64"
)

// Hash to SHA-256 dokładnych bajtów pliku XML, zapisany w Base64URL bez
// znaków "=" (tak wymaga link weryfikacyjny).
func Hash(xml []byte) string {
	sum := sha256.Sum256(xml)
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

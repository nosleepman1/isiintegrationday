package domain

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
)

var nonDigitsRe = regexp.MustCompile(`\D+`)

// NormalizePhone normalizes Senegalese phone numbers to +221XXXXXXXXX when applicable.
func NormalizePhone(raw string) (string, error) {
	digits := nonDigitsRe.ReplaceAllString(strings.TrimSpace(raw), "")
	if strings.HasPrefix(digits, "00221") {
		digits = digits[2:]
	}
	if strings.HasPrefix(digits, "221") && len(digits) == 12 {
		return "+" + digits, nil
	}
	if len(digits) == 9 && (digits[0] == '7' || digits[0] == '3') {
		return "+221" + digits, nil
	}
	if len(digits) >= 8 && len(digits) <= 15 {
		return "+" + digits, nil
	}
	return "", fmt.Errorf("%w: numéro de téléphone invalide", ErrInvalidInput)
}

// NormalizeWaveTxID cleans and validates Wave transaction references.
func NormalizeWaveTxID(raw string) (string, error) {
	clean := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(raw), " ", ""))
	if len(clean) < 5 || len(clean) > 64 {
		return "", fmt.Errorf("%w: ID de transaction Wave invalide (5 à 64 caractères)", ErrInvalidInput)
	}
	return clean, nil
}

// NewID generates a 16-byte random hex identifier.
func NewID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// NewShortCode generates a readable uppercase code with prefix (e.g. TKT-A7K9M2).
func NewShortCode(prefix string) string {
	const alphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	var sb strings.Builder
	sb.WriteString(prefix)
	sb.WriteByte('-')
	for _, v := range b {
		sb.WriteByte(alphabet[int(v)%len(alphabet)])
	}
	return sb.String()
}

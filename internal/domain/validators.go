package domain

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode"
)

var (
	nonDigitsRe  = regexp.MustCompile(`\D+`)
	multiSpaceRe = regexp.MustCompile(`\s+`)
)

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

// ValidatePersonName cleans and validates a human name (blocks HTML/CSV injection chars).
func ValidatePersonName(raw, fieldLabel string) (string, error) {
	cleaned := multiSpaceRe.ReplaceAllString(strings.TrimSpace(raw), " ")
	runes := []rune(cleaned)
	if len(runes) < 2 || len(runes) > 60 {
		return "", fmt.Errorf("%w: %s invalide (2 à 60 caractères)", ErrInvalidInput, fieldLabel)
	}
	for _, r := range runes {
		if unicode.IsLetter(r) || unicode.IsMark(r) || r == ' ' || r == '-' || r == '\'' || r == '’' || r == '.' {
			continue
		}
		return "", fmt.Errorf("%w: %s contient des caractères non autorisés", ErrInvalidInput, fieldLabel)
	}
	return cleaned, nil
}

// ValidateHTTPSURL ensures links stored in settings cannot carry javascript: or data: URIs.
func ValidateHTTPSURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return "", fmt.Errorf("%w: le lien doit être une URL HTTPS valide", ErrInvalidInput)
	}
	return trimmed, nil
}

// SanitizeCSVCell neutralizes spreadsheet formula injection (=, +, -, @, tab, CR).
func SanitizeCSVCell(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	switch trimmed[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + trimmed
	default:
		return trimmed
	}
}

// NamesMatch compares last names case- and accent-insensitively for student lookup verification.
func NamesMatch(input, stored string) bool {
	a := normalizeComparable(input)
	b := normalizeComparable(stored)
	return a != "" && b != "" && a == b
}

func normalizeComparable(s string) string {
	s = multiSpaceRe.ReplaceAllString(strings.TrimSpace(strings.ToLower(s)), " ")
	replacer := strings.NewReplacer(
		"é", "e", "è", "e", "ê", "e", "ë", "e",
		"à", "a", "â", "a", "ä", "a",
		"î", "i", "ï", "i",
		"ô", "o", "ö", "o",
		"ù", "u", "û", "u", "ü", "u",
		"ç", "c", "’", "'",
	)
	return replacer.Replace(s)
}

// NormalizeWaveTxID cleans and validates Wave transaction references.
func NormalizeWaveTxID(raw string) (string, error) {
	clean := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(raw), " ", ""))
	if len(clean) < 5 || len(clean) > 64 {
		return "", fmt.Errorf("%w: ID de transaction Wave invalide (5 à 64 caractères)", ErrInvalidInput)
	}
	for _, r := range clean {
		if !((r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_') {
			return "", fmt.Errorf("%w: ID de transaction Wave invalide", ErrInvalidInput)
		}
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

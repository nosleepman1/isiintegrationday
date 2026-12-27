package domain

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// SignQRPayload produces an HMAC-SHA256 signed QR payload: ISI26:<ticketCode>:<sig16>.
func SignQRPayload(ticketCode, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("ISI26:" + ticketCode))
	sig := hex.EncodeToString(mac.Sum(nil))[:16]
	return fmt.Sprintf("ISI26:%s:%s", ticketCode, strings.ToUpper(sig))
}

// VerifyQRPayload validates the cryptographic signature and returns the ticketCode.
func VerifyQRPayload(payload, secret string) (string, bool) {
	trimmed := strings.TrimSpace(payload)
	parts := strings.Split(trimmed, ":")
	if len(parts) != 3 || parts[0] != "ISI26" {
		return "", false
	}
	ticketCode := strings.ToUpper(strings.TrimSpace(parts[1]))
	expected := SignQRPayload(ticketCode, secret)
	if !hmac.Equal([]byte(strings.ToUpper(trimmed)), []byte(expected)) {
		return "", false
	}
	return ticketCode, true
}

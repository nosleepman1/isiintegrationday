package domain

import "testing"

func TestNormalizePhone(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{"local 9 digits", "77 123 45 67", "+221771234567", false},
		{"with +221", "+221 78-999-11-22", "+221789991122", false},
		{"with 00221", "00221761234567", "+221761234567", false},
		{"too short", "1234", "", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NormalizePhone(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q, got %q", tc.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestNormalizeWaveTxID(t *testing.T) {
	got, err := NormalizeWaveTxID("  t2026 isi 99  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "T2026ISI99" {
		t.Fatalf("got %q, want T2026ISI99", got)
	}
	if _, err := NormalizeWaveTxID("abc"); err == nil {
		t.Fatal("expected error for too short TxID")
	}
}

func TestSignAndVerifyQRPayload(t *testing.T) {
	secret := "super-secret-isi-key"
	payload := SignQRPayload("TKT-ABC123", secret)

	code, ok := VerifyQRPayload(payload, secret)
	if !ok || code != "TKT-ABC123" {
		t.Fatalf("expected valid payload, got ok=%v code=%q", ok, code)
	}
	if _, ok := VerifyQRPayload(payload+"X", secret); ok {
		t.Fatal("tampered payload must fail verification")
	}
	if _, ok := VerifyQRPayload(payload, "wrong-secret"); ok {
		t.Fatal("wrong secret must fail verification")
	}
}

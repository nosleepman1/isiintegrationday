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
		{"new 71 prefix", "71 234 56 78", "+221712345678", false},
		{"foreign rejected", "+33 6 12 34 56 78", "", true},
		{"invalid senegal prefix", "79 123 45 67", "", true},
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

func TestSecurityValidators(t *testing.T) {
	if got, err := ValidatePersonName("  Élodie  N'Diaye ", "prénom"); err != nil || got != "Élodie N'Diaye" {
		t.Fatalf("valid name failed: got=%q err=%v", got, err)
	}
	if _, err := ValidatePersonName("=CMD|calc", "prénom"); err == nil {
		t.Fatal("expected formula-like name to be rejected")
	}
	if _, err := ValidatePersonName("<script>alert(1)</script>", "nom"); err == nil {
		t.Fatal("expected HTML script tag in name to be rejected")
	}
	if _, err := ValidateHTTPSURL("javascript:alert(1)"); err == nil {
		t.Fatal("expected javascript: URL to be rejected")
	}
	if got, err := ValidateHTTPSURL("https://pay.wave.com/m/M_isi_km"); err != nil || got != "https://pay.wave.com/m/M_isi_km" {
		t.Fatalf("valid https URL failed: got=%q err=%v", got, err)
	}
	if got := SanitizeCSVCell("=SUM(A1:A2)"); got != "'=SUM(A1:A2)" {
		t.Fatalf("csv injection not neutralized: %q", got)
	}
	if !NamesMatch("  diop ", "Diop") || !NamesMatch("sene", "Sène") || NamesMatch("Fall", "Diop") {
		t.Fatal("NamesMatch failed expected cases")
	}
}

func TestEventSettingsPriceForLevel(t *testing.T) {
	st := EventSettings{L1TicketPrice: 6000, TicketPrice: 7000}
	if got := st.PriceForLevel("L1"); got != 6000 {
		t.Fatalf("L1 price = %d, want 6000", got)
	}
	for _, lvl := range []string{"L2", "L3", "Master", "M1", "M2"} {
		if got := st.PriceForLevel(lvl); got != 7000 {
			t.Fatalf("%s price = %d, want 7000", lvl, got)
		}
	}
}

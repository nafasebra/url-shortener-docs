package libs

import "testing"

// TestEncodeDecodeBase62 verifies that encoding and decoding round-trip.
func TestEncodeDecodeBase62(t *testing.T) {
	cases := []uint64{0, 1, 61, 62, 12345, 18446744073709551615}
	for _, n := range cases {
		encoded := EncodeBase62(n)
		decoded, err := DecodeBase62(encoded)
		if err != nil {
			t.Fatalf("DecodeBase62(%q) error: %v", encoded, err)
		}
		if decoded != n {
			t.Fatalf("round trip mismatch: got %d want %d", decoded, n)
		}
	}
}

// TestGenerateShortCode verifies length, alphabet, and basic uniqueness.
func TestGenerateShortCode(t *testing.T) {
	seen := make(map[string]bool)
	for i := 0; i < 1000; i++ {
		code, err := GenerateShortCodeN(ShortCodeLength)
		if err != nil {
			t.Fatalf("GenerateShortCodeN error: %v", err)
		}
		if len(code) != ShortCodeLength {
			t.Fatalf("got length %d want %d", len(code), ShortCodeLength)
		}
		if seen[code] {
			t.Fatalf("duplicate code generated: %q", code)
		}
		seen[code] = true
		for _, c := range code {
			if indexOf(byte(c)) < 0 {
				t.Fatalf("code %q contains invalid character %q", code, c)
			}
		}
	}
}

// TestGenerateShortCodeNInvalid rejects non-positive lengths.
func TestGenerateShortCodeNInvalid(t *testing.T) {
	if _, err := GenerateShortCodeN(0); err == nil {
		t.Fatal("expected error for length 0")
	}
}

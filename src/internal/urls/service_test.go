package urls

import (
	"testing"
	"time"
)

// TestNormalizeURL verifies conservative normalization rules.
func TestNormalizeURL(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{name: "lowercase scheme and host", input: "HTTPS://Example.COM/Path", want: "https://example.com/Path"},
		{name: "remove http default port", input: "http://example.com:80/a", want: "http://example.com/a"},
		{name: "remove https default port", input: "https://example.com:443/a", want: "https://example.com/a"},
		{name: "keep non-default port", input: "https://example.com:8443/a", want: "https://example.com:8443/a"},
		{name: "keep query and fragment", input: "https://example.com/a?b=1#c", want: "https://example.com/a?b=1#c"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NormalizeURL(tc.input, defaultMaxURLLength)
			if err != nil {
				t.Fatalf("NormalizeURL() error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("NormalizeURL() = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestNormalizeURLRejectsInvalidInput covers malformed and unsupported URLs.
func TestNormalizeURLRejectsInvalidInput(t *testing.T) {
	cases := []string{
		"",
		"   ",
		"example.com",
		"ftp://example.com/file",
		"http://",
		"https://exa mple.com",
		"mailto:user@example.com",
	}

	for _, input := range cases {
		if _, err := NormalizeURL(input, defaultMaxURLLength); err == nil {
			t.Fatalf("NormalizeURL(%q) expected error", input)
		}
	}
}

// TestNormalizeURLMaxLength rejects URLs over the configured length.
func TestNormalizeURLMaxLength(t *testing.T) {
	if _, err := NormalizeURL("https://example.com/a/very/long/path", 10); err == nil {
		t.Fatal("expected error for URL longer than max length")
	}
}

// TestValidShortCode verifies the Base62 short code check.
func TestValidShortCode(t *testing.T) {
	if !ValidShortCode("aZ09bY1") {
		t.Fatal("expected valid short code")
	}
	for _, code := range []string{"", "abc-def", "abc def", "abc/def", "abc_def"} {
		if ValidShortCode(code) {
			t.Fatalf("expected %q to be invalid", code)
		}
	}
}

// TestCursorRoundTrip verifies cursor encoding and decoding.
func TestCursorRoundTrip(t *testing.T) {
	createdAt := time.Date(2026, 9, 21, 10, 0, 0, 123456789, time.UTC)
	cursor := encodeCursor(createdAt, 123)

	decoded, err := decodeCursor(cursor)
	if err != nil {
		t.Fatalf("decodeCursor() error: %v", err)
	}
	if !decoded.createdAt.Equal(createdAt) || decoded.id != 123 {
		t.Fatalf("decoded cursor = %+v, want %s/123", decoded, createdAt)
	}

	if _, err := decodeCursor("not-a-cursor"); err == nil {
		t.Fatal("expected error for invalid cursor")
	}
}

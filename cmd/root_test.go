package cmd

import "testing"

func TestNormalizeURL(t *testing.T) {
	tests := map[string]string{
		"example.com":         "http://example.com",
		"localhost:8080/path": "http://localhost:8080/path",
		"127.0.0.1":           "http://127.0.0.1",
		"::1":                 "http://[::1]",
		"http://example.com":  "http://example.com",
		"https://example.com": "https://example.com",
		"HTTP://example.com":  "HTTP://example.com",
		"HttpS://example.com": "HttpS://example.com",
	}
	for in, want := range tests {
		if got := normalizeURL(in); got != want {
			t.Errorf("normalizeURL(%q) = %q, want %q", in, got, want)
		}
	}
}

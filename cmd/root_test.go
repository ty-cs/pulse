package cmd

import (
	"strings"
	"testing"

	"github.com/ty-cs/pulse/pkg/trace"
)

func TestRender(t *testing.T) {
	first := &trace.Result{URL: "http://first.test", StatusCode: 301}
	last := &trace.Result{URL: "http://last.test", StatusCode: 200}
	both := []*trace.Result{first, last}

	tests := []struct {
		name            string
		results         []*trace.Result
		failed, verbose bool
		charts, urls    int
	}{
		{"nothing completed", nil, true, false, 0, 0},
		{"single response", both[1:], false, false, 1, 1},
		{"redirect", both, false, false, 1, 3},
		{"redirect, verbose", both, false, true, 2, 2},
		{"failed after a redirect", both[:1], true, false, 0, 1},
		{"failed after a redirect, verbose", both[:1], true, true, 1, 1},
	}
	for _, tt := range tests {
		got := render(tt.results, tt.failed, tt.verbose, trace.DefaultBarWidth)
		if charts := strings.Count(got, "Server  "); charts != tt.charts {
			t.Errorf("%s: %d charts, want %d:\n%s", tt.name, charts, tt.charts, got)
		}
		if urls := strings.Count(got, "http://"); urls != tt.urls {
			t.Errorf("%s: %d URLs, want %d:\n%s", tt.name, urls, tt.urls, got)
		}
	}
}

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

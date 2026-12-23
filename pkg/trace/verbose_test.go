package trace

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestFormatVerbose(t *testing.T) {
	r := sample()
	r.LocalAddr, r.ALPN = "192.168.1.5:50000", "h2"
	r.Header = http.Header{"Set-Cookie": {"a=1", "b=2"}, "Content-Type": {"text/html"}}

	got := ansi.Strip(FormatVerbose(r, DefaultBarWidth))
	chart, details, _ := strings.Cut(got, "\nTiming\n")
	if !strings.HasPrefix(ansi.Strip(FormatResult(r, DefaultBarWidth)), chart) {
		t.Errorf("chart differs from the normal output:\n%s", chart)
	}
	want := `  DNS lookup         2.1ms          started at 100µs
  TCP connection     16.5ms         started at 2.2ms
  TLS handshake      22.1ms         started at 18.7ms
  Server processing  49.2ms         started at 41.2ms
  Content transfer   2.4ms          started at 90.4ms
  Total              92.8ms

Connection
  Remote address     142.250.193.228:443
  Local address      192.168.1.5:50000
  Reused             no
  Resolved IPs       142.250.193.228
                     2404:6800:4001:804::2004

TLS
  Version            TLS 1.3
  Cipher suite       TLS_AES_128_GCM_SHA256
  ALPN               h2

Response
  Protocol           HTTP/2.0
  Size               18266 bytes
  Speed              7.3 MB/s

Response headers
  Content-Type: text/html
  Set-Cookie: a=1
  Set-Cookie: b=2
`
	if details != want {
		t.Errorf("got:\n%s\nwant:\n%s", details, want)
	}
}

func TestVerboseDetailsFromRealRequest(t *testing.T) {
	server := httptest.NewUnstartedServer(newMux())
	server.EnableHTTP2 = true
	server.StartTLS()
	t.Cleanup(server.Close)

	original := http.DefaultTransport
	http.DefaultTransport = server.Client().Transport
	t.Cleanup(func() { http.DefaultTransport = original })

	results, err := Trace(server.URL + "/relative")
	if err != nil {
		t.Fatal(err)
	}
	for i, r := range results { // The second hop reuses the connection and must keep the details
		if r.LocalAddr == "" || r.ALPN != "h2" || r.Certificate == nil {
			t.Fatalf("hop %d is missing details: %+v", i, r)
		}
		got := ansi.Strip(FormatVerbose(r, DefaultBarWidth))
		for _, want := range []string{"O=Acme Co", "example.com", r.Certificate.NotAfter.Format(dateFormat), "days left"} {
			if !strings.Contains(got, want) {
				t.Errorf("hop %d does not mention %q:\n%s", i, want, got)
			}
		}
	}
	if got := ansi.Strip(FormatVerbose(results[0], DefaultBarWidth)); !strings.Contains(got, "Location: /ok") {
		t.Errorf("redirect does not show its headers:\n%s", got)
	}
}

func TestHeadersCannotSendEscapeCodes(t *testing.T) {
	got := formatHeaders(&Result{Header: http.Header{"X-Test": {"a\x1b]0;title\x07b"}}})
	if strings.Contains(got, "\x1b]") || strings.Contains(got, "\x07") {
		t.Errorf("control characters were printed: %q", got)
	}
}

func TestFormatNames(t *testing.T) {
	if got, want := formatNames([]string{"a", "b"}), "a, b"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if got, want := formatNames(strings.Split("abcdefg", "")), "a, b, c, d, e (+2 more)"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

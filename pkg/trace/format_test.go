package trace

import (
	"crypto/tls"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
)

func ms(n float64) time.Duration { return time.Duration(n * float64(time.Millisecond)) }

func sample() *Result {
	return &Result{
		URL: "https://www.google.com", StatusCode: 200, Protocol: "HTTP/2.0", ContentSize: 18266,
		DNSStart: ms(0.1), DNSLookup: ms(2.1), TCPStart: ms(2.2), TCPConnection: ms(16.5),
		TLSStart: ms(18.7), TLSHandshake: ms(22.1), ServerStart: ms(41.2), ServerProcessing: ms(49.2),
		TransferStart: ms(90.4), ContentTransfer: ms(2.4), Total: ms(92.8),
		RemoteAddr: "142.250.193.228:443", ResolvedIPs: []string{"142.250.193.228", "2404:6800:4001:804::2004"},
		TLSVersion: tls.VersionTLS13, CipherSuite: tls.TLS_AES_128_GCM_SHA256,
	}
}

func TestFormatResult(t *testing.T) {
	want := `https://www.google.com
200 OK · HTTP/2.0 · 17.8 KB · 92.8ms

DNS       ▆                                            2.1ms    2%
TCP        ▆▆▆▆▆▆▆                                    16.5ms   18%
TLS               ▆▆▆▆▆▆▆▆▆▆                          22.1ms   24%
Server                      ▆▆▆▆▆▆▆▆▆▆▆▆▆▆▆▆▆▆▆▆▆     49.2ms   53%
Transfer                                         ▆     2.4ms    3%

Address   142.250.193.228:443
Resolved  1 IPv4, 1 IPv6 (-v to list)
Security  TLS 1.3 · AES_128_GCM_SHA256
Speed     7.3 MB/s
`
	if got := ansi.Strip(FormatResult(sample(), DefaultBarWidth)); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestFormatResultHidesSkippedPhases(t *testing.T) {
	got := ansi.Strip(FormatResult(&Result{
		URL: "http://example.com", StatusCode: 204, ConnectionReused: true, RemoteAddr: "1.2.3.4:80",
		ServerProcessing: ms(5), TransferStart: ms(5), Total: ms(5),
	}, DefaultBarWidth))
	for _, hidden := range []string{"DNS", "TCP", "TLS", "Security", "Resolved", "Speed"} {
		if strings.Contains(got, hidden) {
			t.Errorf("output should not mention %s:\n%s", hidden, got)
		}
	}
	if !strings.Contains(got, "1.2.3.4:80 (connection reused)") {
		t.Errorf("output does not say the connection was reused:\n%s", got)
	}
}

func TestChartRowsFitWidth(t *testing.T) {
	for _, width := range []int{MinBarWidth, 23, MaxBarWidth} {
		for _, line := range strings.Split(FormatResult(sample(), width), "\n") {
			if strings.Contains(line, "▆") && ansi.StringWidth(line) != width+LabelsWidth {
				t.Errorf("row is %d columns, want %d: %q", ansi.StringWidth(line), width+LabelsWidth, line)
			}
		}
	}
}

func TestFormatBarStaysInBounds(t *testing.T) {
	for _, p := range []phase{
		{start: 0, duration: 0}, {start: ms(10), duration: 0}, {start: ms(10), duration: ms(10)}, {duration: ms(99)},
	} {
		for _, total := range []time.Duration{0, ms(10)} {
			bar := ansi.Strip(formatBar(p, total, 20))
			if ansi.StringWidth(bar) != 20 || !strings.Contains(bar, "▆") {
				t.Errorf("formatBar(%+v, %v) = %q", p, total, bar)
			}
		}
	}
}

func TestCountIPs(t *testing.T) {
	tests := []struct {
		ips  []string
		want string
	}{
		{[]string{"1.1.1.1", "2.2.2.2"}, "2 IPv4"},
		{[]string{"::1", "fe80::1%en0"}, "2 IPv6"},
		{[]string{"1.1.1.1", "::1", "::2"}, "1 IPv4, 2 IPv6"},
	}
	for _, tt := range tests {
		if got := countIPs(tt.ips); got != tt.want {
			t.Errorf("countIPs(%v) = %q, want %q", tt.ips, got, tt.want)
		}
	}
}

func TestFormatHops(t *testing.T) {
	got := ansi.Strip(FormatHops([]*Result{
		{URL: "http://google.com", StatusCode: 301, Total: ms(30.9)}, sample(),
	}))
	want := "301  http://google.com       →    30.9ms\n" +
		"200  https://www.google.com       92.8ms\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestFormatUnits(t *testing.T) {
	durations := map[time.Duration]string{
		0: "0µs", 172256: "172µs", 999_600: "1.0ms", ms(16.48): "16.5ms", ms(999.96): "1.00s", ms(2346): "2.35s",
	}
	for in, want := range durations {
		if got := formatDuration(in); got != want {
			t.Errorf("formatDuration(%d) = %q, want %q", in, got, want)
		}
	}
	sizes := map[float64]string{
		0: "0 B", 1023: "1023 B", 1023.7: "1.0 KB", 18266: "17.8 KB", 1024*1024 - 1: "1.0 MB", 5 << 30: "5.0 GB",
	}
	for in, want := range sizes {
		if got := formatSize(in); got != want {
			t.Errorf("formatSize(%v) = %q, want %q", in, got, want)
		}
	}
}

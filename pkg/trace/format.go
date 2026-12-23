package trace

import (
	"crypto/tls"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
)

const (
	DefaultBarWidth = 40
	MinBarWidth     = 10
	MaxBarWidth     = 60

	// LabelsWidth is the space a chart row needs besides its bar.
	LabelsWidth = labelWidth + timeWidth + percentWidth

	labelWidth   = 10
	timeWidth    = 10
	percentWidth = 6

	// maxURLPadding keeps one very long URL from pushing every other row's time off screen.
	maxURLPadding = 60
)

var (
	boldStyle = lipgloss.NewStyle().Bold(true)
	dimStyle  = lipgloss.NewStyle().Faint(true)
)

type phase struct {
	label, name     string // Short name for the chart, and full name for the verbose timings
	color           string
	start, duration time.Duration
}

// phases returns the phases that took place. The server and transfer phases always do.
func phases(r *Result) []phase {
	all := []phase{
		{"DNS", "DNS lookup", "6", r.DNSStart, r.DNSLookup},
		{"TCP", "TCP connection", "3", r.TCPStart, r.TCPConnection},
		{"TLS", "TLS handshake", "5", r.TLSStart, r.TLSHandshake},
	}
	var shown []phase
	for _, p := range all {
		if p.duration > 0 {
			shown = append(shown, p)
		}
	}
	return append(shown,
		phase{"Server", "Server processing", "2", r.ServerStart, r.ServerProcessing},
		phase{"Transfer", "Content transfer", "4", r.TransferStart, r.ContentTransfer},
	)
}

// FormatResult formats one request as a waterfall chart, followed by the main connection details.
// The chart's bars are barWidth columns wide.
func FormatResult(r *Result, barWidth int) string {
	return formatChart(r, barWidth) + "\n" + formatSummary(r)
}

func formatChart(r *Result, barWidth int) string {
	var b strings.Builder

	fmt.Fprintln(&b, boldStyle.Render(r.URL))
	status := strings.TrimSpace(fmt.Sprintf("%d %s", r.StatusCode, http.StatusText(r.StatusCode)))
	fmt.Fprintf(&b, "%s%s%s\n\n",
		statusStyle(r.StatusCode).Render(status),
		dimStyle.Render(fmt.Sprintf(" · %s · %s · ", r.Protocol, formatSize(float64(r.ContentSize)))),
		boldStyle.Render(formatDuration(r.Total)))

	shown := phases(r)
	var slowest time.Duration
	for _, p := range shown {
		slowest = max(slowest, p.duration)
	}
	for _, p := range shown {
		label := fmt.Sprintf("%-*s", labelWidth, p.label)
		duration := fmt.Sprintf("%*s", timeWidth, formatDuration(p.duration))
		if p.duration == slowest {
			label, duration = boldStyle.Render(label), boldStyle.Render(duration)
		}
		percent := 0.0
		if r.Total > 0 {
			percent = 100 * float64(p.duration) / float64(r.Total)
		}
		fmt.Fprintf(&b, "%s%s%s%s\n", label, formatBar(p, r.Total, barWidth), duration,
			dimStyle.Render(fmt.Sprintf("%*.0f%%", percentWidth-1, percent)))
	}

	return b.String()
}

func formatSummary(r *Result) string {
	var b strings.Builder
	detail := func(label, value string) {
		fmt.Fprintf(&b, "%s%s\n", dimStyle.Render(fmt.Sprintf("%-*s", labelWidth, label)), value)
	}
	if r.ConnectionReused {
		detail("Address", r.RemoteAddr+" (connection reused)")
	} else {
		detail("Address", r.RemoteAddr)
	}
	if len(r.ResolvedIPs) > 1 {
		detail("Resolved", countIPs(r.ResolvedIPs)+dimStyle.Render(" (-v to list)"))
	}
	if r.TLSVersion != 0 {
		detail("Security", fmt.Sprintf("%s · %s", tls.VersionName(r.TLSVersion),
			strings.TrimPrefix(tls.CipherSuiteName(r.CipherSuite), "TLS_")))
	}
	if r.ContentSize > 0 && r.ContentTransfer > 0 {
		detail("Speed", formatSize(float64(r.ContentSize)/r.ContentTransfer.Seconds())+"/s")
	}

	return b.String()
}

// countIPs summarizes the addresses, because a host can resolve to too many to list on one line.
func countIPs(ips []string) string {
	v6 := 0
	for _, ip := range ips {
		if strings.Contains(ip, ":") {
			v6++
		}
	}
	v4 := len(ips) - v6
	switch {
	case v6 == 0:
		return fmt.Sprintf("%d IPv4", v4)
	case v4 == 0:
		return fmt.Sprintf("%d IPv6", v6)
	default:
		return fmt.Sprintf("%d IPv4, %d IPv6", v4, v6)
	}
}

// FormatHops formats a chain of requests with one line for each.
func FormatHops(results []*Result) string {
	urlWidth := 0
	for _, r := range results {
		urlWidth = max(urlWidth, lipgloss.Width(r.URL))
	}
	urlWidth = min(urlWidth, maxURLPadding)

	var b strings.Builder
	for _, r := range results {
		arrow := " "
		if r.StatusCode >= 300 && r.StatusCode < 400 {
			arrow = "→"
		}
		padding := strings.Repeat(" ", max(urlWidth-lipgloss.Width(r.URL), 0))
		fmt.Fprintf(&b, "%s  %s%s  %s%s\n",
			statusStyle(r.StatusCode).Render(fmt.Sprint(r.StatusCode)),
			r.URL, padding, dimStyle.Render(arrow),
			dimStyle.Render(fmt.Sprintf("%*s", timeWidth, formatDuration(r.Total))))
	}
	return b.String()
}

// formatBar draws a phase at its place in the request. Every phase gets at least one block. The
// blocks are not quite full height, which keeps neighbouring rows apart.
func formatBar(p phase, total time.Duration, width int) string {
	column := func(d time.Duration) int {
		if total <= 0 {
			return 0
		}
		return int(math.Round(float64(d) / float64(total) * float64(width)))
	}
	start := min(max(column(p.start), 0), width-1)
	end := min(max(column(p.start+p.duration), start+1), width)

	return strings.Repeat(" ", start) +
		lipgloss.NewStyle().Foreground(lipgloss.Color(p.color)).Render(strings.Repeat("▆", end-start)) +
		strings.Repeat(" ", width-end)
}

func statusStyle(code int) lipgloss.Style {
	color := "1"
	switch {
	case code < 300:
		color = "2"
	case code < 400:
		color = "3"
	}
	return boldStyle.Foreground(lipgloss.Color(color))
}

// formatDuration rounds before picking the unit, so 999.96ms becomes 1.00s and not 1000.0ms.
func formatDuration(d time.Duration) string {
	if micros := d.Round(time.Microsecond); micros < time.Millisecond {
		return fmt.Sprintf("%dµs", micros.Microseconds())
	}
	if millis := d.Round(100 * time.Microsecond); millis < time.Second {
		return fmt.Sprintf("%.1fms", float64(millis)/float64(time.Millisecond))
	}
	return fmt.Sprintf("%.2fs", d.Seconds())
}

func formatSize(bytes float64) string {
	if math.Round(bytes) < 1024 {
		return fmt.Sprintf("%.0f B", bytes)
	}
	units := []string{"KB", "MB", "GB", "TB"}
	i := 0
	for bytes /= 1024; bytes >= 1023.95 && i < len(units)-1; i++ {
		bytes /= 1024
	}
	return fmt.Sprintf("%.1f %s", bytes, units[i])
}

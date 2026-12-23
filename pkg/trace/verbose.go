package trace

import (
	"crypto/tls"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
)

const (
	dateFormat = "2006-01-02"

	// detailWidth fits the longest label, "Server processing", so that all sections line up.
	detailWidth = 17
)

// FormatVerbose formats one request as a waterfall chart, followed by everything known about it.
func FormatVerbose(r *Result, barWidth int) string {
	sections := []string{formatChart(r, barWidth), formatTiming(r), formatConnection(r)}
	if r.TLSVersion != 0 {
		sections = append(sections, formatTLS(r))
	}
	sections = append(sections, formatResponse(r))
	if len(r.Header) > 0 {
		sections = append(sections, formatHeaders(r))
	}
	return strings.Join(sections, "\n")
}

// row is a label and its values, which are shown on a line each.
type row struct {
	label  string
	values []string
}

func formatSection(title string, rows []row) string {
	var b strings.Builder
	fmt.Fprintln(&b, boldStyle.Render(title))
	for _, r := range rows {
		label := r.label
		for _, value := range r.values {
			fmt.Fprintf(&b, "  %s  %s\n", dimStyle.Render(fmt.Sprintf("%-*s", detailWidth, label)), printable(value))
			label = ""
		}
	}
	return b.String()
}

func formatTiming(r *Result) string {
	var rows []row
	for _, p := range phases(r) {
		rows = append(rows, row{p.name, []string{
			fmt.Sprintf("%-14v started at %s", p.duration, formatDuration(p.start)),
		}})
	}
	return formatSection("Timing", append(rows, row{"Total", []string{r.Total.String()}}))
}

func formatConnection(r *Result) string {
	reused := "no"
	if r.ConnectionReused {
		reused = "yes, so there was no DNS, TCP or TLS setup"
	}
	return formatSection("Connection", []row{
		{"Remote address", []string{r.RemoteAddr}},
		{"Local address", []string{r.LocalAddr}},
		{"Reused", []string{reused}},
		{"Resolved IPs", r.ResolvedIPs},
	})
}

func formatTLS(r *Result) string {
	rows := []row{
		{"Version", []string{tls.VersionName(r.TLSVersion)}},
		{"Cipher suite", []string{tls.CipherSuiteName(r.CipherSuite)}},
	}
	if r.ALPN != "" {
		rows = append(rows, row{"ALPN", []string{r.ALPN}})
	}
	if cert := r.Certificate; cert != nil {
		if subject := cert.Subject.String(); subject != "" {
			rows = append(rows, row{"Subject", []string{subject}})
		}
		days := int(time.Until(cert.NotAfter).Hours() / 24)
		rows = append(rows,
			row{"Issuer", []string{cert.Issuer.String()}},
			row{"Valid", []string{fmt.Sprintf("%s to %s (%d days left)",
				cert.NotBefore.Format(dateFormat), cert.NotAfter.Format(dateFormat), days)}},
		)
		if len(cert.DNSNames) > 0 {
			rows = append(rows, row{"Names", []string{formatNames(cert.DNSNames)}})
		}
	}
	return formatSection("TLS", rows)
}

// formatNames shortens the list, because some certificates cover a hundred names or more.
func formatNames(names []string) string {
	const limit = 5
	if len(names) <= limit {
		return strings.Join(names, ", ")
	}
	return fmt.Sprintf("%s (+%d more)", strings.Join(names[:limit], ", "), len(names)-limit)
}

func formatResponse(r *Result) string {
	rows := []row{
		{"Protocol", []string{r.Protocol}},
		{"Size", []string{fmt.Sprintf("%d bytes", r.ContentSize)}},
	}
	if r.ContentSize > 0 && r.ContentTransfer > 0 {
		rows = append(rows, row{"Speed", []string{
			formatSize(float64(r.ContentSize)/r.ContentTransfer.Seconds()) + "/s"}})
	}
	return formatSection("Response", rows)
}

func formatHeaders(r *Result) string {
	names := make([]string, 0, len(r.Header))
	for name := range r.Header {
		names = append(names, name)
	}
	slices.Sort(names)

	var b strings.Builder
	fmt.Fprintln(&b, boldStyle.Render("Response headers"))
	for _, name := range names {
		for _, value := range r.Header[name] {
			fmt.Fprintf(&b, "  %s %s\n", dimStyle.Render(printable(name)+":"), printable(value))
		}
	}
	return b.String()
}

// printable replaces control characters, so that a server can't send escape codes to the terminal.
func printable(s string) string {
	return strings.Map(func(c rune) rune {
		if unicode.IsControl(c) {
			return unicode.ReplacementChar
		}
		return c
	}, s)
}

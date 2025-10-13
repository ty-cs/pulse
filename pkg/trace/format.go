package trace

import (
	"crypto/tls"
	"fmt"
	"time"

	"github.com/charmbracelet/lipgloss"
)

const MaxWidth = 40

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("3"))
	barStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Width(MaxWidth)
)

// FormatResult formats the tracing result into a human-readable string.
func FormatResult(result *Result) string {
	var output string

	output += fmt.Sprintf("%s %s\n", titleStyle.Render("Trace for"), result.URL)
	output += fmt.Sprintf("%s\n", titleStyle.Render("Timing Breakdown:"))
	output += formatBar("DNS Lookup", result.DNSLookup, result.Total)
	output += fmt.Sprintf("  Resolved IPs: %v\n", result.ResolvedIPs)
	output += formatBar("TCP Connection", result.TCPConnection, result.Total)
	output += fmt.Sprintf("  Remote Addr: %s (reused: %v)\n", result.RemoteAddr, result.ConnectionReused)
	output += formatBar("TLS Handshake", result.TLSHandshake, result.Total)
	output += fmt.Sprintf("  TLS Version: %s, Cipher: %s\n", tlsVersionToString(result.TLSVersion), tlsCipherSuiteToString(result.CipherSuite))
	output += formatBar("Server Processing", result.ServerProcessing, result.Total)
	output += fmt.Sprintf("  HTTP Status: %d, Protocol: %s\n", result.StatusCode, result.Protocol)
	output += formatBar("Content Transfer", result.ContentTransfer, result.Total)
	output += fmt.Sprintf("  Content Size: %d bytes, Speed: %.2f KB/s\n", result.ContentSize, float64(result.ContentSize)/result.ContentTransfer.Seconds()/1024)
	output += fmt.Sprintf("\n%s: %v\n", titleStyle.Render("Total"), result.Total)

	return output
}

func formatBar(label string, value, total time.Duration) string {
	percentage := float64(value) / float64(total)
	barWidth := int(percentage * MaxWidth)

	bar := ""
	for i := 0; i < barWidth; i++ {
		bar += "#"
	}

	return fmt.Sprintf("%-20s [%s] %v\n", label, barStyle.Render(bar), value)
}

func tlsVersionToString(version uint16) string {
	switch version {
	case tls.VersionTLS10:
		return "TLS 1.0"
	case tls.VersionTLS11:
		return "TLS 1.1"
	case tls.VersionTLS12:
		return "TLS 1.2"
	case tls.VersionTLS13:
		return "TLS 1.3"
	default:
		return "Unknown"
	}
}

func tlsCipherSuiteToString(cipherSuite uint16) string {
	switch cipherSuite {
	case tls.TLS_RSA_WITH_RC4_128_SHA:
		return "TLS_RSA_WITH_RC4_128_SHA"
	case tls.TLS_RSA_WITH_3DES_EDE_CBC_SHA:
		return "TLS_RSA_WITH_3DES_EDE_CBC_SHA"
	case tls.TLS_RSA_WITH_AES_128_CBC_SHA:
		return "TLS_RSA_WITH_AES_128_CBC_SHA"
	case tls.TLS_RSA_WITH_AES_256_CBC_SHA:
		return "TLS_RSA_WITH_AES_256_CBC_SHA"
	case tls.TLS_RSA_WITH_AES_128_CBC_SHA256:
		return "TLS_RSA_WITH_AES_128_CBC_SHA256"
	case tls.TLS_RSA_WITH_AES_128_GCM_SHA256:
		return "TLS_RSA_WITH_AES_128_GCM_SHA256"
	case tls.TLS_RSA_WITH_AES_256_GCM_SHA384:
		return "TLS_RSA_WITH_AES_256_GCM_SHA384"
	case tls.TLS_ECDHE_ECDSA_WITH_RC4_128_SHA:
		return "TLS_ECDHE_ECDSA_WITH_RC4_128_SHA"
	case tls.TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA:
		return "TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA"
	case tls.TLS_ECDHE_ECDSA_WITH_AES_256_CBC_SHA:
		return "TLS_ECDHE_ECDSA_WITH_AES_256_CBC_SHA"
	case tls.TLS_ECDHE_RSA_WITH_RC4_128_SHA:
		return "TLS_ECDHE_RSA_WITH_RC4_128_SHA"
	case tls.TLS_ECDHE_RSA_WITH_3DES_EDE_CBC_SHA:
		return "TLS_ECDHE_RSA_WITH_3DES_EDE_CBC_SHA"
	case tls.TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA:
		return "TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA"
	case tls.TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA:
		return "TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA"
	case tls.TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA256:
		return "TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA256"
	case tls.TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA256:
		return "TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA256"
	case tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256:
		return "TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256"
	case tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256:
		return "TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256"
	case tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384:
		return "TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384"
	case tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384:
		return "TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384"
	case tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256:
		return "TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256"
	case tls.TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256:
		return "TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256"
	case tls.TLS_AES_128_GCM_SHA256:
		return "TLS_AES_128_GCM_SHA256"
	case tls.TLS_AES_256_GCM_SHA384:
		return "TLS_AES_256_GCM_SHA384"
	case tls.TLS_CHACHA20_POLY1305_SHA256:
		return "TLS_CHACHA20_POLY1305_SHA256"
	default:
		return "Unknown"
	}
}

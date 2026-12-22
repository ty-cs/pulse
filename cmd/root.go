package cmd

import (
	"fmt"
	"net"
	"os"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"
	"github.com/ty-cs/pulse/pkg/trace"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "pulse [url]",
	Short: "A CLI tool to trace network requests and visualize timing breakdowns.",
	Long: `pulse provides a detailed breakdown of network request timings,
including DNS, TCP, TLS, and HTTP phases, similar to Chrome's DevTools.

Usage:
  pulse https://example.com`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		// On failure, results still holds every hop that completed.
		results, err := trace.Trace(normalizeURL(args[0]))
		for i, result := range results {
			if i > 0 {
				fmt.Println()
			}
			// Lip Gloss's Println drops colors when the output is not a terminal.
			_, _ = lipgloss.Println(trace.FormatResult(result))
		}

		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	},
}

// normalizeURL adds the http scheme to a URL that has none. Schemes are case-insensitive.
func normalizeURL(url string) string {
	lower := strings.ToLower(url)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		return url
	}
	if ip := net.ParseIP(url); ip != nil && ip.To4() == nil { // is IPv6
		return fmt.Sprintf("http://[%s]", url)
	}
	return "http://" + url
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

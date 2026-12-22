package cmd

import (
	"fmt"
	"net"
	"os"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"
	"github.com/ty-cs/pulse/pkg/trace"
)

var verbose bool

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
		// Lip Gloss's Print drops colors when the output is not a terminal.
		_, _ = lipgloss.Print(render(results, err != nil, verbose, barWidth()))

		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	},
}

func init() {
	rootCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "show the full breakdown of every redirect")
}

// render lays out the completed hops. Redirects are summarized in one line each, and the final
// response gets the full breakdown. If the trace failed there is no final response to show.
func render(results []*trace.Result, failed, verbose bool, barWidth int) string {
	if len(results) == 0 {
		return ""
	}
	if verbose {
		blocks := make([]string, len(results))
		for i, result := range results {
			blocks[i] = trace.FormatResult(result, barWidth)
		}
		return strings.Join(blocks, "\n")
	}
	if failed {
		return trace.FormatHops(results)
	}
	output := trace.FormatResult(results[len(results)-1], barWidth)
	if len(results) > 1 {
		output = trace.FormatHops(results) + "\n" + output
	}
	return output
}

// barWidth fits the chart to the terminal, or uses the default when the output is piped.
func barWidth() int {
	width, _, err := term.GetSize(os.Stdout.Fd())
	if err != nil || width <= 0 {
		return trace.DefaultBarWidth
	}
	return min(max(width-trace.LabelsWidth, trace.MinBarWidth), trace.MaxBarWidth)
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

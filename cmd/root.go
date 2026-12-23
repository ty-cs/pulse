package cmd

import (
	"fmt"
	"net"
	"os"
	"runtime/debug"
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
	Long: `Pulse requests a URL and shows where the time went: DNS lookup, TCP connection,
TLS handshake, server processing and content transfer, like the network tab in
your browser's developer tools. Redirects are followed and timed separately.`,
	Example: `  pulse example.com
  pulse -v https://example.com`,
	Version: version(),
	Args:    cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		// On failure, results still holds every hop that completed.
		url := normalizeURL(args[0])
		clearStatus := showStatus("Tracing…")
		results, err := trace.Trace(url)
		clearStatus()

		// Lip Gloss's Print drops colors when the output is not a terminal.
		_, _ = lipgloss.Print(render(results, err != nil, verbose, barWidth()))

		if err != nil {
			label := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("1")).Render("Error:")
			_, _ = lipgloss.Fprintln(os.Stderr, label, describeError(err))
			os.Exit(1)
		}
	},
}

func init() {
	rootCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "show exact timings, connection, certificate and header details for every hop")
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
			blocks[i] = trace.FormatVerbose(result, barWidth)
		}
		rule := lipgloss.NewStyle().Faint(true).Render(strings.Repeat("─", trace.LabelsWidth+barWidth))
		return strings.Join(blocks, "\n"+rule+"\n\n")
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

// showStatus shows a message while pulse waits, and returns a function that erases it.
// It does nothing when stderr is not a terminal.
func showStatus(message string) (clear func()) {
	if !term.IsTerminal(os.Stderr.Fd()) {
		return func() {}
	}
	_, _ = lipgloss.Fprint(os.Stderr, lipgloss.NewStyle().Faint(true).Render(message))
	return func() { fmt.Fprint(os.Stderr, "\r\x1b[K") }
}

// version returns the module version that "go install" or "go build" recorded in the binary.
func version() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "unknown"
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

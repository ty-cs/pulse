package cmd

import (
	"fmt"
	"net"
	"os"
	"strings"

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
		url := args[0]
		if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
			if ip := net.ParseIP(url); ip != nil && ip.To4() == nil { // is IPv6
				url = fmt.Sprintf("http://[%s]", url)
			} else {
				url = "http://" + url
			}
		}
		results, err := trace.Trace(url)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		for i, result := range results {
			if i > 0 {
				fmt.Println()
			}
			fmt.Println(trace.FormatResult(result))
		}
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.pulse.yaml)")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
}

package cmd

import (
	"fmt"
	"os"

	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use: "fenrir", Short: "Leviathan X exposure intelligence in your terminal",
	SilenceErrors: true, SilenceUsage: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		if !term.IsTerminal(os.Stdin.Fd()) || !term.IsTerminal(os.Stdout.Fd()) {
			return cmd.Help()
		}
		return runTUI()
	},
}

func init() {
	rootCmd.AddGroup(&cobra.Group{ID: "api", Title: "Leviathan X API commands"})
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, safeReportText(err.Error()))
		os.Exit(1)
	}
}

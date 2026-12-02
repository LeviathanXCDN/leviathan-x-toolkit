package cmd

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/LeviathanXCDN/leviathan-x-toolkit/pkg/leviathan"
	"github.com/spf13/cobra"
)

func init() {
	for _, op := range leviathan.Operations() {
		rootCmd.AddCommand(apiCommand(op))
	}
	rootCmd.AddCommand(mcpCommand())
}

func inputUsage(op leviathan.Operation) string {
	switch op.Input {
	case leviathan.NoInput:
		return ""
	case leviathan.OptionalQuery:
		return " [query]"
	case leviathan.Prefix:
		return " <sha1-prefix>"
	case leviathan.IP:
		return " <ip>"
	case leviathan.DomainOrIP:
		return " <domain-or-ip>"
	default:
		return " <" + string(op.Input) + ">"
	}
}

func apiCommand(op leviathan.Operation) *cobra.Command {
	var page, limit int
	var scoped, rawJSON, kevOnly bool
	var sort string
	command := &cobra.Command{
		Use: op.Name + inputUsage(op), Short: op.Description, GroupID: "api",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			input := ""
			if len(args) > 0 {
				input = args[0]
			}
			if _, err := op.Normalize(input); err != nil {
				return err
			}
			if op.RequiresScope(input) && !scoped {
				return fmt.Errorf("use --authorized to confirm this lookup is within your scope")
			}
			options := make(url.Values)
			if cmd.Flags().Changed("limit") {
				if limit < 1 {
					return fmt.Errorf("limit must be positive")
				}
				options.Set("limit", strconv.Itoa(limit))
			}
			if cmd.Flags().Changed("kev-only") {
				options.Set("kev_only", strconv.FormatBool(kevOnly))
			}
			if sort != "" {
				options.Set("sort", sort)
			}
			client, err := leviathan.NewFromEnv()
			if err != nil {
				return err
			}
			response, err := client.Execute(cmd.Context(), op, input, page, options)
			if err != nil {
				return err
			}
			if rawJSON {
				_, err = fmt.Fprintln(cmd.OutOrStdout(), string(response.Data))
				return err
			}
			report, _ := formatAPIResponse(op, response, page)
			_, err = fmt.Fprintln(cmd.OutOrStdout(), report)
			return err
		},
	}
	switch op.Input {
	case leviathan.NoInput:
		command.Args = cobra.NoArgs
	case leviathan.OptionalQuery:
		command.Args = cobra.MaximumNArgs(1)
	}
	if op.Scoped {
		command.Flags().BoolVar(&scoped, "authorized", false, "Confirm this lookup is within your authorized scope")
	}
	if op.Paged {
		command.Flags().IntVar(&page, "page", 1, "Page number (24 hosts per page)")
	}
	if op.Name == "cves" {
		command.Flags().IntVar(&limit, "limit", 25, "Maximum CVE records")
		command.Flags().BoolVar(&kevOnly, "kev-only", false, "Only CISA KEV-listed records")
		command.Flags().StringVar(&sort, "sort", "", "Sort order, e.g. epss")
	}
	if op.Name == "search" {
		command.Example = `  ` + commandName + ` search 'asn:ASN15169 port:443' --authorized
  Qualifiers: port:, country:, asn:, org:, product:, tag:, cve:, kev:true, has_vuln:true`
	}
	command.Flags().BoolVar(&rawJSON, "json", false, "Print the API response body as JSON")
	return command
}

func mcpCommand() *cobra.Command {
	return &cobra.Command{
		Use: "mcp-config", Short: "Print the Leviathan X remote MCP configuration", GroupID: "api", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			config := map[string]any{"mcpServers": map[string]any{"leviathanx": map[string]any{
				"type": "http", "url": leviathan.MCPURL,
				"headers": map[string]string{"x-api-key": "YOUR_LEV_KEY"},
			}}}
			encoder := json.NewEncoder(cmd.OutOrStdout())
			encoder.SetIndent("", "  ")
			return encoder.Encode(config)
		},
	}
}

func safeReportText(value string) string {
	return strings.Map(func(r rune) rune {
		if r < 0x20 || (r >= 0x7f && r <= 0x9f) {
			return -1
		}
		return r
	}, value)
}

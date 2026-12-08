// Package cli wires the lacard command-line interface.
package cli

import (
	"github.com/spf13/cobra"

	"github.com/alienpingu/lacard/internal/platform/buildinfo"
)

func newRootCmd() *cobra.Command {
	opts := &globalOptions{}

	root := &cobra.Command{
		Use:           "lacard",
		Short:         "LaCard — minimal Trello-like boards",
		Long:          "LaCard is a minimal Trello-like board server with a REST API, a CLI and an MCP interface.",
		Version:       buildinfo.Version,
		SilenceUsage:  true,
		SilenceErrors: false,
	}

	root.PersistentFlags().StringVar(&opts.url, "url", "", "API origin (default: LACARD_URL, config file, or http://localhost:8080)")
	root.PersistentFlags().StringVar(&opts.token, "token", "", "Bearer token (default: LACARD_TOKEN or the stored token)")
	root.PersistentFlags().StringVar(&opts.configPath, "config", "", "Config file path (default: user config directory)")
	root.PersistentFlags().BoolVar(&opts.json, "json", false, "Print machine-readable JSON")

	root.AddCommand(
		newAuthCmd(opts),
		newBoardsCmd(opts),
		newMembersCmd(opts),
		newColumnsCmd(opts),
		newCardsCmd(opts),
		newChecklistCmd(opts),
		newCommentsCmd(opts),
		newTagsCmd(opts),
		newMCPCmd(opts),
		newServeCmd(),
		newMigrateCmd(),
		newHealthcheckCmd(),
		newVersionCmd(),
	)

	return root
}

// Execute runs the root command.
func Execute() error {
	return newRootCmd().Execute()
}

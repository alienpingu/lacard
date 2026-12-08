package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/alienpingu/lacard/internal/adapter/apiclient"
)

func newColumnsCmd(opts *globalOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "columns",
		Short: "List and manage board columns",
	}
	cmd.AddCommand(
		newColumnsListCmd(opts),
		newColumnsCreateCmd(opts),
		newColumnsRenameCmd(opts),
		newColumnsMoveCmd(opts),
		newColumnsDeleteCmd(opts),
	)
	return cmd
}

func newColumnsListCmd(opts *globalOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "list <board>",
		Short: "List a board's columns",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			columns, err := client.ListColumns(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, map[string]any{"items": columns})
			}
			return printColumns(cmd, columns)
		},
	}
}

func printColumns(cmd *cobra.Command, columns []apiclient.Column) error {
	table := newTable(cmd)
	printRow(table, "ID", "TITLE", "POSITION")
	for _, column := range columns {
		printRow(table, column.ID, column.Title, fmt.Sprint(column.Position))
	}
	return table.Flush()
}

func newColumnsCreateCmd(opts *globalOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "create <board> <title>",
		Short: "Append a column to a board",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			column, err := client.CreateColumn(cmd.Context(), args[0], args[1])
			if err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, column)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Created column %s (%s).\n", column.Title, column.ID)
			return nil
		},
	}
}

func newColumnsRenameCmd(opts *globalOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "rename <column> <title>",
		Short: "Rename a column",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			column, err := client.RenameColumn(cmd.Context(), args[0], args[1])
			if err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, column)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Renamed column to %s.\n", column.Title)
			return nil
		},
	}
}

func newColumnsMoveCmd(opts *globalOptions) *cobra.Command {
	var before, after string
	cmd := &cobra.Command{
		Use:   "move <column>",
		Short: "Move a column before or after a sibling (default: append)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if before != "" && after != "" {
				return fmt.Errorf("use only one of --before or --after")
			}
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			column, err := client.MoveColumn(cmd.Context(), args[0], optional(before), optional(after))
			if err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, column)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Moved column %s to position %d.\n", column.ID, column.Position)
			return nil
		},
	}
	cmd.Flags().StringVar(&before, "before", "", "Place before this column ID")
	cmd.Flags().StringVar(&after, "after", "", "Place after this column ID")
	return cmd
}

func newColumnsDeleteCmd(opts *globalOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <column>",
		Short: "Delete an empty column",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireYes(cmd); err != nil {
				return err
			}
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			if err := client.DeleteColumn(cmd.Context(), args[0]); err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, map[string]any{"deleted": args[0]})
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Deleted column %s.\n", args[0])
			return nil
		},
	}
	cmd.Flags().Bool("yes", false, "Confirm deletion")
	return cmd
}

func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

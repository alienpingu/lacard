package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/alienpingu/lacard/internal/adapter/apiclient"
)

func newChecklistCmd(opts *globalOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "checklist",
		Short: "List and manage checklist items",
	}
	cmd.AddCommand(
		newChecklistListCmd(opts),
		newChecklistAddCmd(opts),
		newChecklistUpdateCmd(opts),
		newChecklistDeleteCmd(opts),
	)
	return cmd
}

func newChecklistListCmd(opts *globalOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "list <card>",
		Short: "List a card's checklist",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			items, err := client.ListChecklist(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, map[string]any{"items": items})
			}
			return printChecklist(cmd, items)
		},
	}
}

func printChecklist(cmd *cobra.Command, items []apiclient.ChecklistItem) error {
	table := newTable(cmd)
	printRow(table, "ID", "DONE", "TEXT", "POSITION")
	for _, item := range items {
		printRow(table, item.ID, formatBool(item.Done), item.Text, fmt.Sprint(item.Position))
	}
	return table.Flush()
}

func newChecklistAddCmd(opts *globalOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "add <card> <text>",
		Short: "Append a checklist item",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			item, err := client.AddChecklistItem(cmd.Context(), args[0], args[1])
			if err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, item)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Added checklist item %s (%s).\n", item.Text, item.ID)
			return nil
		},
	}
}

func newChecklistUpdateCmd(opts *globalOptions) *cobra.Command {
	var (
		text   string
		done   bool
		undone bool
	)
	cmd := &cobra.Command{
		Use:   "update <item>",
		Short: "Update checklist text or completion",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if done && undone {
				return fmt.Errorf("use only one of --done or --undone")
			}
			var textPointer *string
			if cmd.Flags().Changed("text") {
				textPointer = &text
			}
			var donePointer *bool
			if done || undone {
				value := done
				donePointer = &value
			}
			if textPointer == nil && donePointer == nil {
				return fmt.Errorf("nothing to update: pass --text, --done, or --undone")
			}

			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			item, err := client.UpdateChecklistItem(cmd.Context(), args[0], textPointer, donePointer)
			if err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, item)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Updated checklist item %s.\n", item.ID)
			return nil
		},
	}
	cmd.Flags().StringVar(&text, "text", "", "New item text")
	cmd.Flags().BoolVar(&done, "done", false, "Mark the item complete")
	cmd.Flags().BoolVar(&undone, "undone", false, "Mark the item incomplete")
	return cmd
}

func newChecklistDeleteCmd(opts *globalOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <item>",
		Short: "Delete a checklist item",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireYes(cmd); err != nil {
				return err
			}
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			if err := client.DeleteChecklistItem(cmd.Context(), args[0]); err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, map[string]any{"deleted": args[0]})
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Deleted checklist item %s.\n", args[0])
			return nil
		},
	}
	cmd.Flags().Bool("yes", false, "Confirm deletion")
	return cmd
}

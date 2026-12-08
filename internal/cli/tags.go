package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/alienpingu/lacard/internal/adapter/apiclient"
)

func newTagsCmd(opts *globalOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tags",
		Short: "List and manage board tags",
	}
	cmd.AddCommand(
		newTagsListCmd(opts),
		newTagsCreateCmd(opts),
		newTagsUpdateCmd(opts),
		newTagsDeleteCmd(opts),
	)
	return cmd
}

func newTagsListCmd(opts *globalOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "list <board>",
		Short: "List a board's tags",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			tags, err := client.ListTags(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, map[string]any{"items": tags})
			}
			return printTags(cmd, tags)
		},
	}
}

func printTags(cmd *cobra.Command, tags []apiclient.Tag) error {
	table := newTable(cmd)
	printRow(table, "ID", "NAME", "COLOR")
	for _, tag := range tags {
		printRow(table, tag.ID, tag.Name, tag.Color)
	}
	return table.Flush()
}

func newTagsCreateCmd(opts *globalOptions) *cobra.Command {
	var color string
	cmd := &cobra.Command{
		Use:   "create <board> <name>",
		Short: "Create a board tag",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			tag, err := client.CreateTag(cmd.Context(), args[0], args[1], color)
			if err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, tag)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Created tag %s (%s).\n", tag.Name, tag.ID)
			return nil
		},
	}
	cmd.Flags().StringVar(&color, "color", "#5e6ad2", "Hex color, e.g. #36b37e")
	return cmd
}

func newTagsUpdateCmd(opts *globalOptions) *cobra.Command {
	var name, color string
	cmd := &cobra.Command{
		Use:   "update <tag>",
		Short: "Update a tag's name or color",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var namePointer, colorPointer *string
			if cmd.Flags().Changed("name") {
				namePointer = &name
			}
			if cmd.Flags().Changed("color") {
				colorPointer = &color
			}
			if namePointer == nil && colorPointer == nil {
				return fmt.Errorf("nothing to update: pass --name or --color")
			}
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			tag, err := client.UpdateTag(cmd.Context(), args[0], namePointer, colorPointer)
			if err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, tag)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Updated tag %s.\n", tag.ID)
			return nil
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "New tag name")
	cmd.Flags().StringVar(&color, "color", "", "New hex color")
	return cmd
}

func newTagsDeleteCmd(opts *globalOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <tag>",
		Short: "Delete a tag and remove it from every card",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireYes(cmd); err != nil {
				return err
			}
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			if err := client.DeleteTag(cmd.Context(), args[0]); err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, map[string]any{"deleted": args[0]})
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Deleted tag %s.\n", args[0])
			return nil
		},
	}
	cmd.Flags().Bool("yes", false, "Confirm deletion")
	return cmd
}

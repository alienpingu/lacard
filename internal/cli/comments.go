package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/alienpingu/lacard/internal/adapter/apiclient"
)

func newCommentsCmd(opts *globalOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "comments",
		Short: "List and manage card comments",
	}
	cmd.AddCommand(
		newCommentsListCmd(opts),
		newCommentsAddCmd(opts),
		newCommentsUpdateCmd(opts),
		newCommentsDeleteCmd(opts),
	)
	return cmd
}

func newCommentsListCmd(opts *globalOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "list <card>",
		Short: "List a card's comments",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			comments, err := client.ListComments(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, map[string]any{"items": comments})
			}
			return printComments(cmd, comments)
		},
	}
}

func printComments(cmd *cobra.Command, comments []apiclient.Comment) error {
	table := newTable(cmd)
	printRow(table, "ID", "AUTHOR", "CREATED", "BODY")
	for _, comment := range comments {
		printRow(
			table,
			comment.ID,
			comment.AuthorName,
			comment.CreatedAt.Local().Format("2006-01-02 15:04"),
			comment.Body,
		)
	}
	return table.Flush()
}

func newCommentsAddCmd(opts *globalOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "add <card> <body>",
		Short: "Add a comment to a card",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			comment, err := client.AddComment(cmd.Context(), args[0], args[1])
			if err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, comment)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Added comment %s.\n", comment.ID)
			return nil
		},
	}
}

func newCommentsUpdateCmd(opts *globalOptions) *cobra.Command {
	var body string
	cmd := &cobra.Command{
		Use:   "update <comment>",
		Short: "Edit a comment body",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if body == "" {
				return fmt.Errorf("pass --body")
			}
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			comment, err := client.UpdateComment(cmd.Context(), args[0], body)
			if err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, comment)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Updated comment %s.\n", comment.ID)
			return nil
		},
	}
	cmd.Flags().StringVar(&body, "body", "", "New comment body")
	return cmd
}

func newCommentsDeleteCmd(opts *globalOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <comment>",
		Short: "Delete a comment",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireYes(cmd); err != nil {
				return err
			}
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			if err := client.DeleteComment(cmd.Context(), args[0]); err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, map[string]any{"deleted": args[0]})
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Deleted comment %s.\n", args[0])
			return nil
		},
	}
	cmd.Flags().Bool("yes", false, "Confirm deletion")
	return cmd
}

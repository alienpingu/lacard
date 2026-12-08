package cli

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/alienpingu/lacard/internal/adapter/apiclient"
)

func newBoardsCmd(opts *globalOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "boards",
		Short: "List and manage boards",
	}
	cmd.AddCommand(
		newBoardsListCmd(opts),
		newBoardsCreateCmd(opts),
		newBoardsGetCmd(opts),
		newBoardsRenameCmd(opts),
		newBoardsDeleteCmd(opts),
	)
	return cmd
}

func newBoardsListCmd(opts *globalOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List your boards",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			boards, err := client.ListBoards(cmd.Context())
			if err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, map[string]any{"items": boards})
			}
			return printBoards(cmd, boards)
		},
	}
}

func printBoards(cmd *cobra.Command, boards []apiclient.Board) error {
	table := newTable(cmd)
	printRow(table, "ID", "NAME", "ROLE", "VERSION", "UPDATED")
	for _, board := range boards {
		printRow(table, board.ID, board.Name, board.Role, fmt.Sprint(board.Version), board.UpdatedAt.Local().Format("2006-01-02"))
	}
	if err := table.Flush(); err != nil {
		return err
	}
	if len(boards) == 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "No boards yet. Create one with `lacard boards create <name>`.")
	}
	return nil
}

func newBoardsCreateCmd(opts *globalOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "create <name>",
		Short: "Create a board",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			board, err := client.CreateBoard(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, board)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Created %s (%s).\n", board.Name, board.ID)
			return nil
		},
	}
}

func newBoardsGetCmd(opts *globalOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "get <board>",
		Short: "Show a board and its members",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			board, err := client.GetBoard(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, board)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s\n", board.Name)
			fmt.Fprintf(cmd.OutOrStdout(), "ID: %s  Role: %s  Version: %d\n\n", board.ID, board.Role, board.Version)
			return printMembers(cmd, board.Members)
		},
	}
}

func newBoardsRenameCmd(opts *globalOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "rename <board> <name>",
		Short: "Rename a board (owner only)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			board, err := client.RenameBoard(cmd.Context(), args[0], args[1])
			if err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, board)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Renamed board to %s.\n", board.Name)
			return nil
		},
	}
}

func newBoardsDeleteCmd(opts *globalOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <board>",
		Short: "Delete a board and all of its content (owner only)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireYes(cmd); err != nil {
				return err
			}
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			if err := client.DeleteBoard(cmd.Context(), args[0]); err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, map[string]any{"deleted": args[0]})
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Deleted board %s.\n", args[0])
			return nil
		},
	}
	cmd.Flags().Bool("yes", false, "Confirm deletion")
	return cmd
}

func newMembersCmd(opts *globalOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "members",
		Short: "List and manage board membership",
	}
	cmd.AddCommand(
		newMembersListCmd(opts),
		newMembersAddCmd(opts),
		newMembersRemoveCmd(opts),
	)
	return cmd
}

func newMembersListCmd(opts *globalOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "list <board>",
		Short: "List board members",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			board, err := client.GetBoard(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, map[string]any{"items": board.Members})
			}
			return printMembers(cmd, board.Members)
		},
	}
}

func printMembers(cmd *cobra.Command, members []apiclient.Member) error {
	table := newTable(cmd)
	printRow(table, "USER ID", "NAME", "EMAIL", "ROLE", "JOINED")
	for _, member := range members {
		printRow(table, member.UserID, member.DisplayName, member.Email, member.Role, formatMemberDate(member.JoinedAt))
	}
	return table.Flush()
}

func formatMemberDate(value time.Time) string {
	return value.Local().Format("2006-01-02")
}

func newMembersAddCmd(opts *globalOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "add <board> <email>",
		Short: "Add an existing account to a board (owner only)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			member, err := client.AddMember(cmd.Context(), args[0], args[1])
			if err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, member)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Added %s <%s> as %s.\n", member.DisplayName, member.Email, member.Role)
			return nil
		},
	}
}

func newMembersRemoveCmd(opts *globalOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "remove <board> <user-id>",
		Short: "Remove a member from a board (owner only)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireYes(cmd); err != nil {
				return err
			}
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			if err := client.RemoveMember(cmd.Context(), args[0], args[1]); err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, map[string]any{"removed": args[1]})
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Removed %s from board %s.\n", args[1], args[0])
			return nil
		},
	}
	cmd.Flags().Bool("yes", false, "Confirm removal")
	return cmd
}

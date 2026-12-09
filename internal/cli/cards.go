package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/alienpingu/lacard/internal/adapter/apiclient"
)

func newCardsCmd(opts *globalOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "cards",
		Short: "List and manage cards",
	}
	cmd.AddCommand(
		newCardsListCmd(opts),
		newCardsMineCmd(opts),
		newCardsGetCmd(opts),
		newCardsCreateCmd(opts),
		newCardsUpdateCmd(opts),
		newCardsMoveCmd(opts),
		newCardsTagCmd(opts),
		newCardsCloneCmd(opts),
		newCardsDeleteCmd(opts),
	)
	return cmd
}

type cardFilterFlags struct {
	column   string
	parent   string
	assignee string
	tag      string
	query    string
	due      string
	tz       string
	limit    int
	offset   int
	done     bool
	undone   bool
}

func (f *cardFilterFlags) register(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.column, "column", "", "Filter by column ID")
	cmd.Flags().StringVar(&f.parent, "parent", "", "Filter by parent card ID")
	cmd.Flags().StringVar(&f.assignee, "assignee", "", "Filter by assignee user ID")
	cmd.Flags().StringVar(&f.tag, "tag", "", "Filter by tag ID")
	cmd.Flags().StringVarP(&f.query, "query", "q", "", "Text search in title and description")
	cmd.Flags().StringVar(&f.due, "due", "", "Due filter: overdue, today, week, or none")
	cmd.Flags().StringVar(&f.tz, "tz", "", "IANA timezone for --due today/week (default: local)")
	cmd.Flags().IntVar(&f.limit, "limit", 0, "Maximum cards to return (default: server)")
	cmd.Flags().IntVar(&f.offset, "offset", 0, "Number of cards to skip")
	cmd.Flags().BoolVar(&f.done, "done", false, "Only completed cards")
	cmd.Flags().BoolVar(&f.undone, "undone", false, "Only incomplete cards")
}

func (f *cardFilterFlags) filter() (apiclient.CardFilter, error) {
	if f.done && f.undone {
		return apiclient.CardFilter{}, fmt.Errorf("use only one of --done or --undone")
	}
	var done *bool
	if f.done {
		value := true
		done = &value
	}
	if f.undone {
		value := false
		done = &value
	}
	tz := f.tz
	if tz == "" && (f.due == "today" || f.due == "week") {
		tz = defaultTimezone()
	}
	return apiclient.CardFilter{
		ColumnID:   f.column,
		ParentID:   f.parent,
		AssigneeID: f.assignee,
		TagID:      f.tag,
		Query:      f.query,
		Done:       done,
		Due:        f.due,
		Timezone:   tz,
		Limit:      f.limit,
		Offset:     f.offset,
	}, nil
}

func newCardsListCmd(opts *globalOptions) *cobra.Command {
	var flags cardFilterFlags
	cmd := &cobra.Command{
		Use:   "list <board>",
		Short: "Search cards in a board",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			filter, err := flags.filter()
			if err != nil {
				return err
			}
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			cards, err := client.ListCards(cmd.Context(), args[0], filter)
			if err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, map[string]any{"items": cards})
			}
			return printCards(cmd, cards, false)
		},
	}
	flags.register(cmd)
	return cmd
}

func newCardsMineCmd(opts *globalOptions) *cobra.Command {
	var flags cardFilterFlags
	cmd := &cobra.Command{
		Use:   "mine",
		Short: "Cards assigned to you",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			filter, err := flags.filter()
			if err != nil {
				return err
			}
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			cards, err := client.MyCards(cmd.Context(), filter)
			if err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, map[string]any{"items": cards})
			}
			return printCards(cmd, cards, true)
		},
	}
	flags.register(cmd)
	return cmd
}

func printCards(cmd *cobra.Command, cards []apiclient.Card, showBoard bool) error {
	table := newTable(cmd)
	header := []string{"ID", "TITLE"}
	if showBoard {
		header = append(header, "BOARD")
	}
	header = append(header, "START", "DUE", "EST", "BLOCKED", "DONE", "ASSIGNEE")
	printRow(table, header...)
	for _, card := range cards {
		row := []string{card.ID, card.Title}
		if showBoard {
			row = append(row, card.BoardID)
		}
		row = append(row,
			formatTime(card.StartAt),
			formatTime(card.DueAt),
			formatEstimate(card.Estimate),
			formatBool(card.Blocked),
			formatBool(card.Done),
			dash(pointerValue(card.AssigneeID)),
		)
		printRow(table, row...)
	}
	return table.Flush()
}

func newCardsGetCmd(opts *globalOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "get <card>",
		Short: "Show a card with tags, checklist, and sub-cards",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			card, err := client.GetCard(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, card)
			}
			printCard(cmd, card)
			return nil
		},
	}
}

func printCard(cmd *cobra.Command, card apiclient.Card) {
	out := cmd.OutOrStdout()
	fmt.Fprintf(out, "%s\n", card.Title)
	fmt.Fprintf(out, "ID: %s  Board: %s  Done: %s\n", card.ID, card.BoardID, formatBool(card.Done))
	if card.ColumnID != nil {
		fmt.Fprintf(out, "Column: %s\n", *card.ColumnID)
	}
	if card.ParentID != nil {
		fmt.Fprintf(out, "Parent: %s\n", *card.ParentID)
	}
	fmt.Fprintf(out, "Start: %s  Due: %s\n", formatTime(card.StartAt), formatTime(card.DueAt))
	fmt.Fprintf(out, "Estimate: %s  Blocked: %s", formatEstimate(card.Estimate), formatBool(card.Blocked))
	if card.BlockedByCardID != nil {
		fmt.Fprintf(out, " (by %s)", *card.BlockedByCardID)
	}
	fmt.Fprintf(out, "\nAssignee: %s\n", dash(pointerValue(card.AssigneeID)))
	if len(card.Tags) > 0 {
		names := make([]string, 0, len(card.Tags))
		for _, tag := range card.Tags {
			names = append(names, tag.Name)
		}
		fmt.Fprintf(out, "Tags: %s\n", strings.Join(names, ", "))
	}
	if card.Description != "" {
		fmt.Fprintf(out, "\n%s\n", card.Description)
	}
	if len(card.Checklist) > 0 {
		fmt.Fprintln(out, "\nChecklist:")
		for _, item := range card.Checklist {
			mark := "[ ]"
			if item.Done {
				mark = "[x]"
			}
			fmt.Fprintf(out, "  %s %s (%s)\n", mark, item.Text, item.ID)
		}
	}
	if len(card.Children) > 0 {
		fmt.Fprintln(out, "\nSub-cards:")
		for _, child := range card.Children {
			fmt.Fprintf(out, "  %s %s\n", child.ID, child.Title)
		}
	}
}

func newCardsCreateCmd(opts *globalOptions) *cobra.Command {
	var (
		title       string
		column      string
		parent      string
		description string
		start       string
		due         string
		estimate    float64
		blockedBy   string
		assignee    string
		tags        []string
	)
	cmd := &cobra.Command{
		Use:   "create <board>",
		Short: "Create a card (--column) or sub-card (--parent)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(title) == "" {
				return fmt.Errorf("--title is required")
			}
			if (column == "") == (parent == "") {
				return fmt.Errorf("use exactly one of --column or --parent")
			}
			startAt, err := parseStart(start)
			if err != nil {
				return err
			}
			dueAt, err := parseDue(due)
			if err != nil {
				return err
			}
			input := apiclient.CreateCardInput{
				Title:       title,
				Description: description,
				TagIDs:      tags,
			}
			if startAt != nil {
				input.StartAt = *startAt
			}
			if dueAt != nil {
				input.DueAt = *dueAt
			}
			if cmd.Flags().Changed("estimate") {
				input.Estimate = &estimate
			}
			if column != "" {
				input.ColumnID = &column
			}
			if parent != "" {
				input.ParentID = &parent
			}
			if blockedBy != "" {
				input.BlockedByCardID = &blockedBy
			}
			if assignee != "" {
				input.AssigneeID = &assignee
			}
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			card, err := client.CreateCard(cmd.Context(), args[0], input)
			if err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, card)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Created card %s (%s).\n", card.Title, card.ID)
			return nil
		},
	}
	cmd.Flags().StringVar(&title, "title", "", "Card title (required)")
	cmd.Flags().StringVar(&column, "column", "", "Column ID for a top-level card")
	cmd.Flags().StringVar(&parent, "parent", "", "Parent card ID for a sub-card")
	cmd.Flags().StringVar(&description, "description", "", "Card description")
	cmd.Flags().StringVar(&start, "start", "", "Start date (YYYY-MM-DD, local date-time, or RFC3339)")
	cmd.Flags().StringVar(&due, "due", "", "Due date (YYYY-MM-DD, local date-time, or RFC3339)")
	cmd.Flags().Float64Var(&estimate, "estimate", 0, "Estimate in points")
	cmd.Flags().StringVar(&blockedBy, "blocked-by", "", "Blocking card ID (same board)")
	cmd.Flags().StringVar(&assignee, "assignee", "", "Assignee user ID (must be a board member)")
	cmd.Flags().StringArrayVar(&tags, "tag", nil, "Tag ID to attach (repeatable)")
	return cmd
}

func newCardsUpdateCmd(opts *globalOptions) *cobra.Command {
	var (
		title       string
		description string
		start       string
		noStart     bool
		due         string
		noDue       bool
		estimate    float64
		noEstimate  bool
		blockedBy   string
		noBlockedBy bool
		assignee    string
		noAssignee  bool
		done        bool
		undone      bool
	)
	cmd := &cobra.Command{
		Use:   "update <card>",
		Short: "Update a card's schedule, estimate, blocking, title, description, assignee, or completion",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if start != "" && noStart {
				return fmt.Errorf("use only one of --start or --no-start")
			}
			if cmd.Flags().Changed("estimate") && noEstimate {
				return fmt.Errorf("use only one of --estimate or --no-estimate")
			}
			if blockedBy != "" && noBlockedBy {
				return fmt.Errorf("use only one of --blocked-by or --no-blocked-by")
			}
			if due != "" && noDue {
				return fmt.Errorf("use only one of --due or --no-due")
			}
			if assignee != "" && noAssignee {
				return fmt.Errorf("use only one of --assignee or --no-assignee")
			}
			if done && undone {
				return fmt.Errorf("use only one of --done or --undone")
			}

			input := apiclient.UpdateCardInput{}
			changed := false
			if cmd.Flags().Changed("title") {
				input.Title = &title
				changed = true
			}
			if cmd.Flags().Changed("description") {
				input.Description = &description
				changed = true
			}
			if cmd.Flags().Changed("start") {
				startAt, err := parseStart(start)
				if err != nil {
					return err
				}
				if startAt == nil {
					input.ClearStartAt = true
				} else {
					input.StartAt = startAt
				}
				changed = true
			}
			if noStart {
				input.ClearStartAt = true
				changed = true
			}
			if cmd.Flags().Changed("due") {
				dueAt, err := parseDue(due)
				if err != nil {
					return err
				}
				if dueAt == nil {
					input.ClearDueAt = true
				} else {
					input.DueAt = dueAt
				}
				changed = true
			}
			if noDue {
				input.ClearDueAt = true
				changed = true
			}
			if cmd.Flags().Changed("estimate") {
				value := estimate
				input.Estimate = &value
				changed = true
			}
			if noEstimate {
				input.ClearEstimate = true
				changed = true
			}
			if cmd.Flags().Changed("blocked-by") {
				if blockedBy == "" {
					input.ClearBlockedBy = true
				} else {
					input.BlockedByCardID = &blockedBy
				}
				changed = true
			}
			if noBlockedBy {
				input.ClearBlockedBy = true
				changed = true
			}
			if cmd.Flags().Changed("assignee") {
				if assignee == "" {
					input.ClearAssignee = true
				} else {
					input.AssigneeID = &assignee
				}
				changed = true
			}
			if noAssignee {
				input.ClearAssignee = true
				changed = true
			}
			if done || undone {
				value := done
				input.Done = &value
				changed = true
			}
			if !changed {
				return fmt.Errorf("nothing to update: pass at least one flag")
			}

			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			card, err := client.UpdateCard(cmd.Context(), args[0], input)
			if err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, card)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Updated card %s.\n", card.ID)
			return nil
		},
	}
	cmd.Flags().StringVar(&title, "title", "", "New title")
	cmd.Flags().StringVar(&description, "description", "", "New description")
	cmd.Flags().StringVar(&start, "start", "", "New start date; pass 'none' to clear")
	cmd.Flags().BoolVar(&noStart, "no-start", false, "Clear the start date")
	cmd.Flags().StringVar(&due, "due", "", "New due date; pass 'none' to clear")
	cmd.Flags().BoolVar(&noDue, "no-due", false, "Clear the due date")
	cmd.Flags().Float64Var(&estimate, "estimate", 0, "New estimate in points")
	cmd.Flags().BoolVar(&noEstimate, "no-estimate", false, "Clear the estimate")
	cmd.Flags().StringVar(&blockedBy, "blocked-by", "", "New blocking card ID; pass 'none' to clear")
	cmd.Flags().BoolVar(&noBlockedBy, "no-blocked-by", false, "Clear the blocking card")
	cmd.Flags().StringVar(&assignee, "assignee", "", "New assignee user ID")
	cmd.Flags().BoolVar(&noAssignee, "no-assignee", false, "Clear the assignee")
	cmd.Flags().BoolVar(&done, "done", false, "Mark the card complete")
	cmd.Flags().BoolVar(&undone, "undone", false, "Mark the card incomplete")
	return cmd
}

func newCardsMoveCmd(opts *globalOptions) *cobra.Command {
	var column, before, after string
	cmd := &cobra.Command{
		Use:   "move <card>",
		Short: "Move a card to a column and/or before or after a sibling",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if before != "" && after != "" {
				return fmt.Errorf("use only one of --before or --after")
			}
			if column == "" && before == "" && after == "" {
				return fmt.Errorf("pass at least one of --column, --before, or --after")
			}
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			card, err := client.MoveCard(cmd.Context(), args[0], optional(column), optional(before), optional(after))
			if err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, card)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Moved card %s.\n", card.ID)
			return nil
		},
	}
	cmd.Flags().StringVar(&column, "column", "", "Destination column ID")
	cmd.Flags().StringVar(&before, "before", "", "Place before this card ID")
	cmd.Flags().StringVar(&after, "after", "", "Place after this card ID")
	return cmd
}

func newCardsTagCmd(opts *globalOptions) *cobra.Command {
	var clear bool
	cmd := &cobra.Command{
		Use:   "tag <card> [tag-id...]",
		Short: "Replace a card's tags (no IDs prints the current tags)",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			cardID := args[0]
			tagIDs := args[1:]
			if clear && len(tagIDs) > 0 {
				return fmt.Errorf("use --clear without tag IDs")
			}
			if clear {
				if err := client.SetCardTags(cmd.Context(), cardID, nil); err != nil {
					return err
				}
				if opts.json {
					return jsonOutput(cmd, map[string]any{"card_id": cardID, "tag_ids": []string{}})
				}
				fmt.Fprintf(cmd.OutOrStdout(), "Cleared tags on card %s.\n", cardID)
				return nil
			}
			if len(tagIDs) == 0 {
				card, err := client.GetCard(cmd.Context(), cardID)
				if err != nil {
					return err
				}
				if opts.json {
					return jsonOutput(cmd, card.Tags)
				}
				if len(card.Tags) == 0 {
					fmt.Fprintln(cmd.OutOrStdout(), "No tags.")
					return nil
				}
				return printTags(cmd, card.Tags)
			}
			if err := client.SetCardTags(cmd.Context(), cardID, tagIDs); err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, map[string]any{"card_id": cardID, "tag_ids": tagIDs})
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Set %d tag(s) on card %s.\n", len(tagIDs), cardID)
			return nil
		},
	}
	cmd.Flags().BoolVar(&clear, "clear", false, "Remove all tags from the card")
	return cmd
}

func newCardsCloneCmd(opts *globalOptions) *cobra.Command {
	var column, parent string
	var noChildren bool
	cmd := &cobra.Command{
		Use:   "clone <card>",
		Short: "Duplicate a card and its sub-cards",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if column != "" && parent != "" {
				return fmt.Errorf("use only one of --column or --parent")
			}
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			includeChildren := !noChildren
			card, err := client.CloneCard(cmd.Context(), args[0], optional(column), optional(parent), &includeChildren)
			if err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, card)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Cloned card %s → %s (%s).\n", args[0], card.Title, card.ID)
			return nil
		},
	}
	cmd.Flags().StringVar(&column, "column", "", "Target column ID (default: same column)")
	cmd.Flags().StringVar(&parent, "parent", "", "Target parent card ID")
	cmd.Flags().BoolVar(&noChildren, "no-children", false, "Clone only the card, not its sub-cards")
	return cmd
}

func newCardsDeleteCmd(opts *globalOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <card>",
		Short: "Delete a card and its sub-cards",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireYes(cmd); err != nil {
				return err
			}
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			if err := client.DeleteCard(cmd.Context(), args[0]); err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, map[string]any{"deleted": args[0]})
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Deleted card %s.\n", args[0])
			return nil
		},
	}
	cmd.Flags().Bool("yes", false, "Confirm deletion")
	return cmd
}

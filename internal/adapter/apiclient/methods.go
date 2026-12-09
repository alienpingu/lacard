package apiclient

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// Login exchanges credentials for a personal access token.
func (c *Client) Login(ctx context.Context, email, password, name string, expiresInDays *int) (LoginResult, error) {
	body := map[string]any{
		"email":    email,
		"password": password,
	}
	if name != "" {
		body["name"] = name
	}
	if expiresInDays != nil {
		body["expires_in_days"] = *expiresInDays
	}
	var out LoginResult
	err := c.request(ctx, http.MethodPost, "/api/v1/auth/token", nil, body, &out)
	return out, err
}

// Me returns the authenticated account and credential kind.
func (c *Client) Me(ctx context.Context) (Me, error) {
	var out Me
	err := c.request(ctx, http.MethodGet, "/api/v1/auth/me", nil, nil, &out)
	return out, err
}

// ListBoards returns boards the caller belongs to.
func (c *Client) ListBoards(ctx context.Context) ([]Board, error) {
	var out listResponse[Board]
	err := c.request(ctx, http.MethodGet, "/api/v1/boards", nil, nil, &out)
	return out.Items, err
}

// CreateBoard creates a board owned by the caller.
func (c *Client) CreateBoard(ctx context.Context, name string) (Board, error) {
	var out Board
	err := c.request(ctx, http.MethodPost, "/api/v1/boards", nil, map[string]string{"name": name}, &out)
	return out, err
}

// GetBoard returns a board with its members.
func (c *Client) GetBoard(ctx context.Context, boardID string) (Board, error) {
	var out Board
	err := c.request(ctx, http.MethodGet, "/api/v1/boards/"+url.PathEscape(boardID), nil, nil, &out)
	return out, err
}

// RenameBoard changes a board name.
func (c *Client) RenameBoard(ctx context.Context, boardID, name string) (Board, error) {
	var out Board
	err := c.request(ctx, http.MethodPatch, "/api/v1/boards/"+url.PathEscape(boardID), nil, map[string]string{"name": name}, &out)
	return out, err
}

// DeleteBoard removes a board and its content.
func (c *Client) DeleteBoard(ctx context.Context, boardID string) error {
	return c.request(ctx, http.MethodDelete, "/api/v1/boards/"+url.PathEscape(boardID), nil, nil, nil)
}

// AddMember adds an existing account to a board by email.
func (c *Client) AddMember(ctx context.Context, boardID, email string) (Member, error) {
	var out Member
	err := c.request(ctx, http.MethodPost, "/api/v1/boards/"+url.PathEscape(boardID)+"/members", nil, map[string]string{"email": email}, &out)
	return out, err
}

// RemoveMember removes a user from a board.
func (c *Client) RemoveMember(ctx context.Context, boardID, userID string) error {
	path := "/api/v1/boards/" + url.PathEscape(boardID) + "/members/" + url.PathEscape(userID)
	return c.request(ctx, http.MethodDelete, path, nil, nil, nil)
}

// ListColumns returns a board's columns in order.
func (c *Client) ListColumns(ctx context.Context, boardID string) ([]Column, error) {
	var out listResponse[Column]
	err := c.request(ctx, http.MethodGet, "/api/v1/boards/"+url.PathEscape(boardID)+"/columns", nil, nil, &out)
	return out.Items, err
}

// CreateColumn appends a column to a board.
func (c *Client) CreateColumn(ctx context.Context, boardID, title string) (Column, error) {
	var out Column
	err := c.request(ctx, http.MethodPost, "/api/v1/boards/"+url.PathEscape(boardID)+"/columns", nil, map[string]string{"title": title}, &out)
	return out, err
}

// RenameColumn changes a column title.
func (c *Client) RenameColumn(ctx context.Context, columnID, title string) (Column, error) {
	var out Column
	err := c.request(ctx, http.MethodPatch, "/api/v1/columns/"+url.PathEscape(columnID), nil, map[string]string{"title": title}, &out)
	return out, err
}

// MoveColumn places a column before or after a sibling, or appends it.
func (c *Client) MoveColumn(ctx context.Context, columnID string, beforeID, afterID *string) (Column, error) {
	body := map[string]any{}
	if beforeID != nil {
		body["before_id"] = *beforeID
	}
	if afterID != nil {
		body["after_id"] = *afterID
	}
	var out Column
	err := c.request(ctx, http.MethodPost, "/api/v1/columns/"+url.PathEscape(columnID)+"/move", nil, body, &out)
	return out, err
}

// DeleteColumn removes an empty column.
func (c *Client) DeleteColumn(ctx context.Context, columnID string) error {
	return c.request(ctx, http.MethodDelete, "/api/v1/columns/"+url.PathEscape(columnID), nil, nil, nil)
}

// CardFilter narrows a card search.
type CardFilter struct {
	ColumnID   string
	ParentID   string
	AssigneeID string
	TagID      string
	Query      string
	Done       *bool
	Due        string
	Timezone   string
	Limit      int
	Offset     int
}

func (f CardFilter) values() url.Values {
	values := url.Values{}
	set := func(key, value string) {
		if value != "" {
			values.Set(key, value)
		}
	}
	set("column_id", f.ColumnID)
	set("parent_id", f.ParentID)
	set("assignee_id", f.AssigneeID)
	set("tag_id", f.TagID)
	set("q", f.Query)
	if f.Done != nil {
		values.Set("done", strconv.FormatBool(*f.Done))
	}
	set("due", f.Due)
	set("tz", f.Timezone)
	if f.Limit > 0 {
		values.Set("limit", strconv.Itoa(f.Limit))
	}
	if f.Offset > 0 {
		values.Set("offset", strconv.Itoa(f.Offset))
	}
	return values
}

// ListCards searches cards in a board.
func (c *Client) ListCards(ctx context.Context, boardID string, filter CardFilter) ([]Card, error) {
	var out listResponse[Card]
	err := c.request(ctx, http.MethodGet, "/api/v1/boards/"+url.PathEscape(boardID)+"/cards", filter.values(), nil, &out)
	return out.Items, err
}

// MyCards returns cards assigned to the caller.
func (c *Client) MyCards(ctx context.Context, filter CardFilter) ([]Card, error) {
	var out listResponse[Card]
	err := c.request(ctx, http.MethodGet, "/api/v1/me/cards", filter.values(), nil, &out)
	return out.Items, err
}

// GetCard returns a card with tags, checklist, and direct children.
func (c *Client) GetCard(ctx context.Context, cardID string) (Card, error) {
	var out Card
	err := c.request(ctx, http.MethodGet, "/api/v1/cards/"+url.PathEscape(cardID), nil, nil, &out)
	return out, err
}

// Snapshot returns a board, its members, columns, card tree, and tags.
func (c *Client) Snapshot(ctx context.Context, boardID string, maxCards int) (Snapshot, error) {
	values := url.Values{}
	if maxCards > 0 {
		values.Set("max_cards", strconv.Itoa(maxCards))
	}
	var out Snapshot
	err := c.request(ctx, http.MethodGet, "/api/v1/boards/"+url.PathEscape(boardID)+"/snapshot", values, nil, &out)
	return out, err
}

// CreateCardInput is the payload for a new top-level card or sub-card.
type CreateCardInput struct {
	ColumnID        *string   `json:"column_id,omitempty"`
	ParentID        *string   `json:"parent_id,omitempty"`
	Title           string    `json:"title"`
	Description     string    `json:"description,omitempty"`
	StartAt         time.Time `json:"start_at,omitempty"`
	DueAt           time.Time `json:"due_at,omitempty"`
	Estimate        *float64  `json:"estimate,omitempty"`
	BlockedByCardID *string   `json:"blocked_by_card_id,omitempty"`
	AssigneeID      *string   `json:"assignee_id,omitempty"`
	TagIDs          []string  `json:"tag_ids,omitempty"`
}

// CreateCard creates a top-level card (ColumnID) or sub-card (ParentID).
func (c *Client) CreateCard(ctx context.Context, boardID string, input CreateCardInput) (Card, error) {
	body := map[string]any{
		"title": input.Title,
	}
	if input.ColumnID != nil {
		body["column_id"] = *input.ColumnID
	}
	if input.ParentID != nil {
		body["parent_id"] = *input.ParentID
	}
	if input.Description != "" {
		body["description"] = input.Description
	}
	if !input.StartAt.IsZero() {
		body["start_at"] = input.StartAt
	}
	if !input.DueAt.IsZero() {
		body["due_at"] = input.DueAt
	}
	if input.Estimate != nil {
		body["estimate"] = *input.Estimate
	}
	if input.BlockedByCardID != nil {
		body["blocked_by_card_id"] = *input.BlockedByCardID
	}
	if input.AssigneeID != nil {
		body["assignee_id"] = *input.AssigneeID
	}
	if len(input.TagIDs) > 0 {
		body["tag_ids"] = input.TagIDs
	}
	var out Card
	err := c.request(ctx, http.MethodPost, "/api/v1/boards/"+url.PathEscape(boardID)+"/cards", nil, body, &out)
	return out, err
}

// UpdateCardInput applies partial edits; nil leaves a field unchanged.
type UpdateCardInput struct {
	Title           *string
	Description     *string
	StartAt         *time.Time
	ClearStartAt    bool
	DueAt           *time.Time
	ClearDueAt      bool
	Estimate        *float64
	ClearEstimate   bool
	BlockedByCardID *string
	ClearBlockedBy  bool
	AssigneeID      *string
	ClearAssignee   bool
	Done            *bool
}

// UpdateCard patches a card.
func (c *Client) UpdateCard(ctx context.Context, cardID string, input UpdateCardInput) (Card, error) {
	body := map[string]any{}
	if input.Title != nil {
		body["title"] = *input.Title
	}
	if input.Description != nil {
		body["description"] = *input.Description
	}
	if input.StartAt != nil {
		body["start_at"] = *input.StartAt
	}
	if input.ClearStartAt {
		body["clear_start_at"] = true
	}
	if input.DueAt != nil {
		body["due_at"] = *input.DueAt
	}
	if input.ClearDueAt {
		body["clear_due_at"] = true
	}
	if input.Estimate != nil {
		body["estimate"] = *input.Estimate
	}
	if input.ClearEstimate {
		body["clear_estimate"] = true
	}
	if input.BlockedByCardID != nil {
		body["blocked_by_card_id"] = *input.BlockedByCardID
	}
	if input.ClearBlockedBy {
		body["clear_blocked_by"] = true
	}
	if input.AssigneeID != nil {
		body["assignee_id"] = *input.AssigneeID
	}
	if input.ClearAssignee {
		body["clear_assignee"] = true
	}
	if input.Done != nil {
		body["done"] = *input.Done
	}
	var out Card
	err := c.request(ctx, http.MethodPatch, "/api/v1/cards/"+url.PathEscape(cardID), nil, body, &out)
	return out, err
}

// MoveCard changes a card's column or position.
func (c *Client) MoveCard(ctx context.Context, cardID string, columnID, beforeID, afterID *string) (Card, error) {
	body := map[string]any{}
	if columnID != nil {
		body["column_id"] = *columnID
	}
	if beforeID != nil {
		body["before_id"] = *beforeID
	}
	if afterID != nil {
		body["after_id"] = *afterID
	}
	var out Card
	err := c.request(ctx, http.MethodPost, "/api/v1/cards/"+url.PathEscape(cardID)+"/move", nil, body, &out)
	return out, err
}

// CloneCard duplicates a card and optionally its subtree.
func (c *Client) CloneCard(ctx context.Context, cardID string, targetColumnID, targetParentID *string, includeChildren *bool) (Card, error) {
	body := map[string]any{}
	if targetColumnID != nil {
		body["target_column_id"] = *targetColumnID
	}
	if targetParentID != nil {
		body["target_parent_id"] = *targetParentID
	}
	if includeChildren != nil {
		body["include_children"] = *includeChildren
	}
	var out Card
	err := c.request(ctx, http.MethodPost, "/api/v1/cards/"+url.PathEscape(cardID)+"/clone", nil, body, &out)
	return out, err
}

// DeleteCard removes a card and its subtree.
func (c *Client) DeleteCard(ctx context.Context, cardID string) error {
	return c.request(ctx, http.MethodDelete, "/api/v1/cards/"+url.PathEscape(cardID), nil, nil, nil)
}

// SetCardTags replaces a card's tag set.
func (c *Client) SetCardTags(ctx context.Context, cardID string, tagIDs []string) error {
	if tagIDs == nil {
		tagIDs = []string{}
	}
	return c.request(ctx, http.MethodPut, "/api/v1/cards/"+url.PathEscape(cardID)+"/tags", nil, map[string][]string{"tag_ids": tagIDs}, nil)
}

// ListChecklist returns a card's checklist.
func (c *Client) ListChecklist(ctx context.Context, cardID string) ([]ChecklistItem, error) {
	var out listResponse[ChecklistItem]
	err := c.request(ctx, http.MethodGet, "/api/v1/cards/"+url.PathEscape(cardID)+"/checklist", nil, nil, &out)
	return out.Items, err
}

// AddChecklistItem appends an item to a card's checklist.
func (c *Client) AddChecklistItem(ctx context.Context, cardID, text string) (ChecklistItem, error) {
	var out ChecklistItem
	err := c.request(ctx, http.MethodPost, "/api/v1/cards/"+url.PathEscape(cardID)+"/checklist", nil, map[string]string{"text": text}, &out)
	return out, err
}

// UpdateChecklistItem changes text and/or done state.
func (c *Client) UpdateChecklistItem(ctx context.Context, itemID string, text *string, done *bool) (ChecklistItem, error) {
	body := map[string]any{}
	if text != nil {
		body["text"] = *text
	}
	if done != nil {
		body["done"] = *done
	}
	var out ChecklistItem
	err := c.request(ctx, http.MethodPatch, "/api/v1/checklist/"+url.PathEscape(itemID), nil, body, &out)
	return out, err
}

// DeleteChecklistItem removes a checklist item.
func (c *Client) DeleteChecklistItem(ctx context.Context, itemID string) error {
	return c.request(ctx, http.MethodDelete, "/api/v1/checklist/"+url.PathEscape(itemID), nil, nil, nil)
}

// ListComments returns a card's comments.
func (c *Client) ListComments(ctx context.Context, cardID string) ([]Comment, error) {
	var out listResponse[Comment]
	err := c.request(ctx, http.MethodGet, "/api/v1/cards/"+url.PathEscape(cardID)+"/comments", nil, nil, &out)
	return out.Items, err
}

// AddComment appends a comment to a card.
func (c *Client) AddComment(ctx context.Context, cardID, body string) (Comment, error) {
	var out Comment
	err := c.request(ctx, http.MethodPost, "/api/v1/cards/"+url.PathEscape(cardID)+"/comments", nil, map[string]string{"body": body}, &out)
	return out, err
}

// UpdateComment changes a comment body.
func (c *Client) UpdateComment(ctx context.Context, commentID, body string) (Comment, error) {
	var out Comment
	err := c.request(ctx, http.MethodPatch, "/api/v1/comments/"+url.PathEscape(commentID), nil, map[string]string{"body": body}, &out)
	return out, err
}

// DeleteComment removes a comment.
func (c *Client) DeleteComment(ctx context.Context, commentID string) error {
	return c.request(ctx, http.MethodDelete, "/api/v1/comments/"+url.PathEscape(commentID), nil, nil, nil)
}

// ListTags returns a board's tags.
func (c *Client) ListTags(ctx context.Context, boardID string) ([]Tag, error) {
	var out listResponse[Tag]
	err := c.request(ctx, http.MethodGet, "/api/v1/boards/"+url.PathEscape(boardID)+"/tags", nil, nil, &out)
	return out.Items, err
}

// CreateTag creates a board tag.
func (c *Client) CreateTag(ctx context.Context, boardID, name, color string) (Tag, error) {
	var out Tag
	err := c.request(ctx, http.MethodPost, "/api/v1/boards/"+url.PathEscape(boardID)+"/tags", nil, map[string]string{
		"name":  name,
		"color": color,
	}, &out)
	return out, err
}

// UpdateTag changes a tag name and/or color.
func (c *Client) UpdateTag(ctx context.Context, tagID string, name, color *string) (Tag, error) {
	body := map[string]any{}
	if name != nil {
		body["name"] = *name
	}
	if color != nil {
		body["color"] = *color
	}
	var out Tag
	err := c.request(ctx, http.MethodPatch, "/api/v1/tags/"+url.PathEscape(tagID), nil, body, &out)
	return out, err
}

// DeleteTag removes a tag from the board and every card.
func (c *Client) DeleteTag(ctx context.Context, tagID string) error {
	return c.request(ctx, http.MethodDelete, "/api/v1/tags/"+url.PathEscape(tagID), nil, nil, nil)
}

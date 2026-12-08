// Package apiclient is the HTTP client used by the CLI and MCP adapters.
package apiclient

import "time"

type User struct {
	ID          string    `json:"id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
	CreatedAt   time.Time `json:"created_at"`
}

type AuthInfo struct {
	Kind   string   `json:"kind"`
	Scopes []string `json:"scopes"`
}

type Me struct {
	User User     `json:"user"`
	Auth AuthInfo `json:"auth"`
}

type TokenInfo struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Prefix    string     `json:"prefix"`
	Scopes    []string   `json:"scopes"`
	ExpiresAt *time.Time `json:"expires_at"`
	CreatedAt time.Time  `json:"created_at"`
}

type LoginResult struct {
	Token     string    `json:"token"`
	TokenInfo TokenInfo `json:"token_info"`
	User      User      `json:"user"`
}

type Member struct {
	UserID      string    `json:"user_id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
	Role        string    `json:"role"`
	JoinedAt    time.Time `json:"joined_at"`
}

type Board struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	Version   int64     `json:"version"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Members   []Member  `json:"members"`
}

type Column struct {
	ID        string    `json:"id"`
	BoardID   string    `json:"board_id"`
	Title     string    `json:"title"`
	Position  int64     `json:"position"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Tag struct {
	ID        string    `json:"id"`
	BoardID   string    `json:"board_id"`
	Name      string    `json:"name"`
	Color     string    `json:"color"`
	CreatedAt time.Time `json:"created_at"`
}

type ChecklistItem struct {
	ID        string    `json:"id"`
	CardID    string    `json:"card_id"`
	Text      string    `json:"text"`
	Done      bool      `json:"done"`
	Position  int64     `json:"position"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Comment struct {
	ID          string    `json:"id"`
	BoardID     string    `json:"board_id"`
	CardID      string    `json:"card_id"`
	AuthorID    string    `json:"author_id"`
	AuthorName  string    `json:"author_name"`
	AuthorEmail string    `json:"author_email"`
	Body        string    `json:"body"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Card struct {
	ID                 string          `json:"id"`
	BoardID            string          `json:"board_id"`
	ColumnID           *string         `json:"column_id"`
	ParentID           *string         `json:"parent_id"`
	Title              string          `json:"title"`
	Description        string          `json:"description"`
	Position           int64           `json:"position"`
	StartAt            *time.Time      `json:"start_at"`
	DueAt              *time.Time      `json:"due_at"`
	Estimate           *float64        `json:"estimate"`
	DescendantEstimate float64         `json:"descendant_estimate"`
	DescendantCount    int             `json:"descendant_count"`
	CommentCount       int             `json:"comment_count"`
	BlockedByCardID    *string         `json:"blocked_by_card_id"`
	Blocked            bool            `json:"blocked"`
	Done               bool            `json:"done"`
	AssigneeID         *string         `json:"assignee_id"`
	CreatedBy          string          `json:"created_by"`
	CreatedAt          time.Time       `json:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at"`
	Tags               []Tag           `json:"tags"`
	Checklist          []ChecklistItem `json:"checklist"`
	Comments           []Comment       `json:"comments"`
	Children           []Card          `json:"children"`
}

type ColumnView struct {
	Column
	Cards []Card `json:"cards"`
}

type Snapshot struct {
	Board     Board        `json:"board"`
	Members   []Member     `json:"members"`
	Columns   []ColumnView `json:"columns"`
	Tags      []Tag        `json:"tags"`
	CardCount int          `json:"card_count"`
	Truncated bool         `json:"truncated"`
}

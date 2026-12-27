package httpapi

import (
	"time"

	"github.com/alienpingu/lacard/internal/app"
	"github.com/alienpingu/lacard/internal/domain"
)

type userDTO struct {
	ID          string     `json:"id"`
	Email       string     `json:"email"`
	DisplayName string     `json:"display_name"`
	AvatarURL   string     `json:"avatar_url,omitempty"`
	IsAdmin     bool       `json:"is_admin"`
	DisabledAt  *time.Time `json:"disabled_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

func newUserDTO(user domain.User) userDTO {
	dto := userDTO{
		ID:          user.ID.String(),
		Email:       user.Email,
		DisplayName: user.DisplayName,
		AvatarURL:   user.AvatarURL,
		IsAdmin:     user.IsAdmin,
		CreatedAt:   user.CreatedAt.UTC(),
	}
	if user.DisabledAt != nil {
		value := user.DisabledAt.UTC()
		dto.DisabledAt = &value
	}
	return dto
}

type memberDTO struct {
	UserID      string    `json:"user_id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
	AvatarURL   string    `json:"avatar_url,omitempty"`
	Role        string    `json:"role"`
	JoinedAt    time.Time `json:"joined_at"`
}

func newMemberDTO(member domain.Member) memberDTO {
	return memberDTO{
		UserID:      member.UserID.String(),
		Email:       member.Email,
		DisplayName: member.DisplayName,
		AvatarURL:   member.AvatarURL,
		Role:        string(member.Role),
		JoinedAt:    member.JoinedAt.UTC(),
	}
}

type boardDTO struct {
	ID            string      `json:"id"`
	Name          string      `json:"name"`
	Role          string      `json:"role"`
	Version       int64       `json:"version"`
	SpaceID       *string     `json:"space_id,omitempty"`
	SpacePosition int64       `json:"space_position,omitempty"`
	MeetURL       string      `json:"meet_url,omitempty"`
	IssueURL      string      `json:"issue_url,omitempty"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`
	Members       []memberDTO `json:"members,omitempty"`
}

func newBoardDTO(board domain.Board, role domain.Role) boardDTO {
	dto := boardDTO{
		ID:            board.ID.String(),
		Name:          board.Name,
		Role:          string(role),
		Version:       board.Version,
		SpacePosition: board.SpacePosition,
		MeetURL:       board.MeetURL,
		IssueURL:      board.IssueURL,
		CreatedAt:     board.CreatedAt.UTC(),
		UpdatedAt:     board.UpdatedAt.UTC(),
	}
	if board.SpaceID != nil {
		value := board.SpaceID.String()
		dto.SpaceID = &value
	}
	return dto
}

func newBoardViewDTO(view app.BoardView) boardDTO {
	dto := newBoardDTO(view.Board, view.Role)
	dto.Members = make([]memberDTO, 0, len(view.Members))
	for _, member := range view.Members {
		dto.Members = append(dto.Members, newMemberDTO(member))
	}
	return dto
}

type tokenDTO struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Prefix     string     `json:"prefix"`
	Scopes     []string   `json:"scopes"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

func newTokenDTO(token domain.APIToken) tokenDTO {
	dto := tokenDTO{
		ID:        token.ID.String(),
		Name:      token.Name,
		Prefix:    token.Prefix,
		Scopes:    token.Scopes,
		CreatedAt: token.CreatedAt.UTC(),
	}
	if token.ExpiresAt != nil {
		expiresAt := token.ExpiresAt.UTC()
		dto.ExpiresAt = &expiresAt
	}
	if token.LastUsedAt != nil {
		lastUsedAt := token.LastUsedAt.UTC()
		dto.LastUsedAt = &lastUsedAt
	}
	return dto
}

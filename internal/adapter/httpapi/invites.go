package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/app"
	"github.com/alienpingu/lacard/internal/domain"
)

type inviteDTO struct {
	ID         string     `json:"id"`
	BoardID    string     `json:"board_id"`
	Email      string     `json:"email"`
	Role       string     `json:"role"`
	ExpiresAt  time.Time  `json:"expires_at"`
	AcceptedAt *time.Time `json:"accepted_at,omitempty"`
	RevokedAt  *time.Time `json:"revoked_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	Status     string     `json:"status"`
}

func newInviteDTO(invite domain.BoardInvite) inviteDTO {
	now := time.Now()
	status := "pending"
	if invite.AcceptedAt != nil {
		status = "accepted"
	} else if invite.RevokedAt != nil {
		status = "revoked"
	} else if !invite.ExpiresAt.After(now) {
		status = "expired"
	}
	dto := inviteDTO{
		ID: invite.ID.String(), BoardID: invite.BoardID.String(), Email: invite.Email,
		Role: string(invite.Role), ExpiresAt: invite.ExpiresAt.UTC(), CreatedAt: invite.CreatedAt.UTC(), Status: status,
	}
	if invite.AcceptedAt != nil {
		v := invite.AcceptedAt.UTC()
		dto.AcceptedAt = &v
	}
	if invite.RevokedAt != nil {
		v := invite.RevokedAt.UTC()
		dto.RevokedAt = &v
	}
	return dto
}

type inviteCreatedDTO struct {
	Invite    inviteDTO `json:"invite"`
	AcceptURL string    `json:"accept_url"`
}

type inviteCreateInput struct {
	BoardID string `path:"boardID" format:"uuid"`
	Body    struct {
		Email string `json:"email" format:"email" maxLength:"320"`
	}
}

type inviteCreatedOutput struct {
	Body inviteCreatedDTO
}

type inviteListOutput struct {
	Body struct {
		Items []inviteDTO `json:"items"`
	}
}

type invitePathInput struct {
	BoardID  string `path:"boardID" format:"uuid"`
	InviteID string `path:"inviteID" format:"uuid"`
}

type inviteTokenInput struct {
	Token string `path:"token"`
}

type invitePreviewOutput struct {
	Body struct {
		BoardID   string    `json:"board_id"`
		BoardName string    `json:"board_name"`
		Email     string    `json:"email"`
		Role      string    `json:"role"`
		ExpiresAt time.Time `json:"expires_at"`
	}
}

type acceptInviteInput struct {
	Token string `path:"token"`
	Body  struct {
		DisplayName string `json:"display_name,omitempty" maxLength:"80"`
		Password    string `json:"password" minLength:"1" maxLength:"200"`
	}
}

type inviteSuggestionInput struct {
	BoardID string `path:"boardID" format:"uuid"`
	Query   string `query:"q"`
}

type userSuggestionDTO struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
}

type inviteSuggestionOutput struct {
	Body struct {
		Items []userSuggestionDTO `json:"items"`
	}
}

func (d Deps) inviteURL(token string) string {
	base := ""
	if d.PublicURL != nil {
		base = d.PublicURL.String()
	}
	return base + "/invite/" + token
}

func registerInviteRoutes(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID:   "board-invites-create",
		Method:        http.MethodPost,
		Path:          "/v1/boards/{boardID}/invites",
		Summary:       "Create a board invite link",
		Description:   "Owner only. The accept URL is returned once.",
		Tags:          []string{"Invites"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusConflict, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *inviteCreateInput) (*inviteCreatedOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}
		created, err := deps.Invites.Create(ctx, identity, boardID, in.Body.Email)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &inviteCreatedOutput{Body: inviteCreatedDTO{
			Invite: newInviteDTO(created.Invite), AcceptURL: deps.inviteURL(created.Token),
		}}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "board-invites-list",
		Method:      http.MethodGet,
		Path:        "/v1/boards/{boardID}/invites",
		Summary:     "List board invites",
		Description: "Owner only.",
		Tags:        []string{"Invites"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *boardPathInput) (*inviteListOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}
		invites, err := deps.Invites.List(ctx, identity, boardID)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		out := &inviteListOutput{}
		out.Body.Items = make([]inviteDTO, 0, len(invites))
		for _, invite := range invites {
			out.Body.Items = append(out.Body.Items, newInviteDTO(invite))
		}
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "board-invites-revoke",
		Method:        http.MethodDelete,
		Path:          "/v1/boards/{boardID}/invites/{inviteID}",
		Summary:       "Revoke a board invite",
		Description:   "Owner only.",
		Tags:          []string{"Invites"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *invitePathInput) (*emptyOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}
		inviteID, err := parseUUID(in.InviteID)
		if err != nil {
			return nil, err
		}
		if err := deps.Invites.Revoke(ctx, identity, boardID, inviteID); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &emptyOutput{}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "board-invites-regenerate",
		Method:        http.MethodPost,
		Path:          "/v1/boards/{boardID}/invites/{inviteID}/regenerate",
		Summary:       "Regenerate a board invite link",
		Description:   "Owner only. Revokes the old invite and returns a fresh link once.",
		Tags:          []string{"Invites"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *invitePathInput) (*inviteCreatedOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}
		inviteID, err := parseUUID(in.InviteID)
		if err != nil {
			return nil, err
		}
		created, err := deps.Invites.Regenerate(ctx, identity, boardID, inviteID)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &inviteCreatedOutput{Body: inviteCreatedDTO{
			Invite: newInviteDTO(created.Invite), AcceptURL: deps.inviteURL(created.Token),
		}}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "input-suggestions",
		Method:      http.MethodGet,
		Path:        "/v1/boards/{boardID}/invite-suggestions",
		Summary:     "Suggest accounts to invite",
		Description: "Owner only. Returns a small list of non-member accounts matching email or name.",
		Tags:        []string{"Invites"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *inviteSuggestionInput) (*inviteSuggestionOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}
		users, err := deps.Boards.SearchUsersForInvite(ctx, identity, boardID, in.Query)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		out := &inviteSuggestionOutput{}
		out.Body.Items = make([]userSuggestionDTO, 0, len(users))
		for _, user := range users {
			out.Body.Items = append(out.Body.Items, userSuggestionDTO{
				ID: user.ID.String(), Email: user.Email, DisplayName: user.DisplayName,
			})
		}
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "invites-preview",
		Method:      http.MethodGet,
		Path:        "/v1/invites/{token}",
		Summary:     "Preview an invitation",
		Tags:        []string{"Invites"},
		Errors:      []int{http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *inviteTokenInput) (*invitePreviewOutput, error) {
		preview, err := deps.Invites.Preview(ctx, in.Token)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		out := &invitePreviewOutput{}
		out.Body.BoardID = preview.BoardID.String()
		out.Body.BoardName = preview.BoardName
		out.Body.Email = preview.Email
		out.Body.Role = string(preview.Role)
		out.Body.ExpiresAt = preview.ExpiresAt.UTC()
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "invites-accept",
		Method:        http.MethodPost,
		Path:          "/v1/invites/{token}/accept",
		Summary:       "Accept an invitation",
		Description:   "Existing accounts confirm their password; new accounts provide a name and password and are signed in.",
		Tags:          []string{"Invites"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusUnauthorized, http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *acceptInviteInput) (*sessionOutput, error) {
		result, err := deps.Invites.Accept(ctx, in.Token, app.AcceptInviteCommand{
			DisplayName: in.Body.DisplayName, Password: in.Body.Password,
		})
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		out := &sessionOutput{
			SetCookie: []http.Cookie{sessionCookie(result.SessionToken, result.SessionExpiresAt, deps.CookieSecure)},
		}
		out.Body.User = newUserDTO(result.User)
		return out, nil
	})
}

var _ = uuid.Nil

package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/alienpingu/lacard/internal/app"
	"github.com/alienpingu/lacard/internal/domain"
)

type chatMessageDTO struct {
	ID              string    `json:"id"`
	BoardID         *string   `json:"board_id,omitempty"`
	SpaceID         *string   `json:"space_id,omitempty"`
	AuthorID        string    `json:"author_id"`
	AuthorName      string    `json:"author_name"`
	AuthorEmail     string    `json:"author_email"`
	AuthorAvatarURL string    `json:"author_avatar_url,omitempty"`
	Body            string    `json:"body"`
	CreatedAt       time.Time `json:"created_at"`
}

func newChatMessageDTO(message domain.ChatMessage) chatMessageDTO {
	dto := chatMessageDTO{
		ID:              message.ID.String(),
		AuthorID:        message.AuthorID.String(),
		AuthorName:      message.AuthorName,
		AuthorEmail:     message.AuthorEmail,
		AuthorAvatarURL: message.AuthorAvatarURL,
		Body:            message.Body,
		CreatedAt:       message.CreatedAt.UTC(),
	}
	if message.BoardID != nil {
		value := message.BoardID.String()
		dto.BoardID = &value
	}
	if message.SpaceID != nil {
		value := message.SpaceID.String()
		dto.SpaceID = &value
	}
	return dto
}

type chatPageDTO struct {
	Messages []chatMessageDTO `json:"messages"`
	HasMore  bool             `json:"has_more"`
	Unread   int              `json:"unread"`
}

func newChatPageDTO(page app.ChatPage) chatPageDTO {
	dto := chatPageDTO{
		Messages: make([]chatMessageDTO, 0, len(page.Messages)),
		HasMore:  page.HasMore,
		Unread:   page.Unread,
	}
	for _, message := range page.Messages {
		dto.Messages = append(dto.Messages, newChatMessageDTO(message))
	}
	return dto
}

type chatHistoryInput struct {
	BoardID string `path:"boardID" format:"uuid"`
	Before  string `query:"before" format:"uuid" doc:"Return messages older than this message ID"`
	Limit   int    `query:"limit" minimum:"0" maximum:"100"`
}

type chatPostInput struct {
	BoardID string `path:"boardID" format:"uuid"`
	Body    struct {
		Body string `json:"body" minLength:"1" maxLength:"4000"`
	}
}

type chatPageOutput struct {
	Body chatPageDTO
}

type chatMessageOutput struct {
	Body chatMessageDTO
}

type spaceChatHistoryInput struct {
	SpaceID string `path:"spaceID" format:"uuid"`
	Before  string `query:"before" format:"uuid" doc:"Return messages older than this message ID"`
	Limit   int    `query:"limit" minimum:"0" maximum:"100"`
}

type spaceChatPostInput struct {
	SpaceID string `path:"spaceID" format:"uuid"`
	Body    struct {
		Body string `json:"body" minLength:"1" maxLength:"4000"`
	}
}

func registerChatRoutes(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID: "boards-chat-list",
		Method:      http.MethodGet,
		Path:        "/v1/boards/{boardID}/chat",
		Summary:     "Read board chat",
		Description: "Returns the newest page in ascending order, plus the caller's unread count.",
		Tags:        []string{"Chat"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *chatHistoryInput) (*chatPageOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}
		before, err := parseQueryUUID(in.Before)
		if err != nil {
			return nil, err
		}
		page, err := deps.Chat.BoardHistory(ctx, identity, boardID, before, in.Limit)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &chatPageOutput{Body: newChatPageDTO(page)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "boards-chat-post",
		Method:        http.MethodPost,
		Path:          "/v1/boards/{boardID}/chat",
		Summary:       "Post to board chat",
		Tags:          []string{"Chat"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *chatPostInput) (*chatMessageOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}
		message, err := deps.Chat.PostBoard(ctx, identity, boardID, in.Body.Body)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &chatMessageOutput{Body: newChatMessageDTO(message)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "boards-chat-read",
		Method:        http.MethodPost,
		Path:          "/v1/boards/{boardID}/chat/read",
		Summary:       "Mark board chat read",
		Tags:          []string{"Chat"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *boardPathInput) (*emptyOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}
		if err := deps.Chat.MarkBoardRead(ctx, identity, boardID); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &emptyOutput{}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "spaces-chat-list",
		Method:      http.MethodGet,
		Path:        "/v1/spaces/{spaceID}/chat",
		Summary:     "Read space chat",
		Description: "Returns the newest page in ascending order, plus the caller's unread count.",
		Tags:        []string{"Chat"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *spaceChatHistoryInput) (*chatPageOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		spaceID, err := parseUUID(in.SpaceID)
		if err != nil {
			return nil, err
		}
		before, err := parseQueryUUID(in.Before)
		if err != nil {
			return nil, err
		}
		page, err := deps.Chat.SpaceHistory(ctx, identity, spaceID, before, in.Limit)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &chatPageOutput{Body: newChatPageDTO(page)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "spaces-chat-post",
		Method:        http.MethodPost,
		Path:          "/v1/spaces/{spaceID}/chat",
		Summary:       "Post to space chat",
		Tags:          []string{"Chat"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *spaceChatPostInput) (*chatMessageOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		spaceID, err := parseUUID(in.SpaceID)
		if err != nil {
			return nil, err
		}
		message, err := deps.Chat.PostSpace(ctx, identity, spaceID, in.Body.Body)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &chatMessageOutput{Body: newChatMessageDTO(message)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "spaces-chat-read",
		Method:        http.MethodPost,
		Path:          "/v1/spaces/{spaceID}/chat/read",
		Summary:       "Mark space chat read",
		Tags:          []string{"Chat"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *spacePathInput) (*emptyOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		spaceID, err := parseUUID(in.SpaceID)
		if err != nil {
			return nil, err
		}
		if err := deps.Chat.MarkSpaceRead(ctx, identity, spaceID); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &emptyOutput{}, nil
	})
}

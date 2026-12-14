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
	ID             string    `json:"id"`
	BoardID        *string   `json:"board_id,omitempty"`
	ConversationID *string   `json:"conversation_id,omitempty"`
	AuthorID       string    `json:"author_id"`
	AuthorName     string    `json:"author_name"`
	AuthorEmail    string    `json:"author_email"`
	Body           string    `json:"body"`
	CreatedAt      time.Time `json:"created_at"`
}

func newChatMessageDTO(message domain.ChatMessage) chatMessageDTO {
	dto := chatMessageDTO{
		ID:          message.ID.String(),
		AuthorID:    message.AuthorID.String(),
		AuthorName:  message.AuthorName,
		AuthorEmail: message.AuthorEmail,
		Body:        message.Body,
		CreatedAt:   message.CreatedAt.UTC(),
	}
	if message.BoardID != nil {
		value := message.BoardID.String()
		dto.BoardID = &value
	}
	if message.ConversationID != nil {
		value := message.ConversationID.String()
		dto.ConversationID = &value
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

type dmConversationDTO struct {
	ID        string    `json:"id"`
	PeerID    string    `json:"peer_id"`
	PeerName  string    `json:"peer_name"`
	PeerEmail string    `json:"peer_email"`
	Unread    int       `json:"unread"`
	UpdatedAt time.Time `json:"updated_at"`
}

func newDMConversationDTO(conversation domain.DMConversation) dmConversationDTO {
	return dmConversationDTO{
		ID:        conversation.ID.String(),
		PeerID:    conversation.PeerID.String(),
		PeerName:  conversation.PeerName,
		PeerEmail: conversation.PeerEmail,
		Unread:    conversation.Unread,
		UpdatedAt: conversation.UpdatedAt.UTC(),
	}
}

type dmListOutput struct {
	Body struct {
		Items []dmConversationDTO `json:"items"`
	}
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

type openDMInput struct {
	Body struct {
		UserID string `json:"user_id,omitempty" format:"uuid"`
		Email  string `json:"email,omitempty" format:"email" doc:"Use instead of user_id to open a conversation by account email"`
	}
}

type dmConversationOutput struct {
	Body dmConversationDTO
}

type dmPathInput struct {
	ConversationID string `path:"conversationID" format:"uuid"`
}

type dmHistoryInput struct {
	ConversationID string `path:"conversationID" format:"uuid"`
	Before         string `query:"before" format:"uuid"`
	Limit          int    `query:"limit" minimum:"0" maximum:"100"`
}

type dmPostInput struct {
	ConversationID string `path:"conversationID" format:"uuid"`
	Body           struct {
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
		OperationID: "dm-list",
		Method:      http.MethodGet,
		Path:        "/v1/dm",
		Summary:     "List direct conversations",
		Tags:        []string{"Chat"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden},
	}, func(ctx context.Context, _ *emptyInput) (*dmListOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		conversations, err := deps.Chat.ListDMs(ctx, identity)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		out := &dmListOutput{}
		out.Body.Items = make([]dmConversationDTO, 0, len(conversations))
		for _, conversation := range conversations {
			out.Body.Items = append(out.Body.Items, newDMConversationDTO(conversation))
		}
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "dm-open",
		Method:        http.MethodPost,
		Path:          "/v1/dm",
		Summary:       "Open a direct conversation",
		Description:   "Returns the existing 1:1 conversation with the user, or creates it.",
		Tags:          []string{"Chat"},
		DefaultStatus: http.StatusOK,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *openDMInput) (*dmConversationOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		var conversation domain.DMConversation
		switch {
		case in.Body.UserID != "":
			peerID, err := parseUUID(in.Body.UserID)
			if err != nil {
				return nil, err
			}
			conversation, err = deps.Chat.OpenDM(ctx, identity, peerID)
			if err != nil {
				return nil, apiError(ctx, deps.Logger, err)
			}
		case in.Body.Email != "":
			conversation, err = deps.Chat.OpenDMByEmail(ctx, identity, in.Body.Email)
			if err != nil {
				return nil, apiError(ctx, deps.Logger, err)
			}
		default:
			return nil, huma.Error422UnprocessableEntity("provide user_id or email")
		}
		return &dmConversationOutput{Body: newDMConversationDTO(conversation)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "dm-messages",
		Method:      http.MethodGet,
		Path:        "/v1/dm/{conversationID}/messages",
		Summary:     "Read a direct conversation",
		Tags:        []string{"Chat"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *dmHistoryInput) (*chatPageOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		conversationID, err := parseUUID(in.ConversationID)
		if err != nil {
			return nil, err
		}
		before, err := parseQueryUUID(in.Before)
		if err != nil {
			return nil, err
		}
		page, err := deps.Chat.DMHistory(ctx, identity, conversationID, before, in.Limit)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &chatPageOutput{Body: newChatPageDTO(page)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "dm-post",
		Method:        http.MethodPost,
		Path:          "/v1/dm/{conversationID}/messages",
		Summary:       "Send a direct message",
		Tags:          []string{"Chat"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *dmPostInput) (*chatMessageOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		conversationID, err := parseUUID(in.ConversationID)
		if err != nil {
			return nil, err
		}
		message, err := deps.Chat.PostDM(ctx, identity, conversationID, in.Body.Body)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &chatMessageOutput{Body: newChatMessageDTO(message)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "dm-read",
		Method:        http.MethodPost,
		Path:          "/v1/dm/{conversationID}/read",
		Summary:       "Mark a direct conversation read",
		Tags:          []string{"Chat"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *dmPathInput) (*emptyOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		conversationID, err := parseUUID(in.ConversationID)
		if err != nil {
			return nil, err
		}
		if err := deps.Chat.MarkDMRead(ctx, identity, conversationID); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &emptyOutput{}, nil
	})
}

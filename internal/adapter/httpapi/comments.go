package httpapi

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

type commentsCardInput struct {
	CardID string `path:"cardID" format:"uuid"`
}

type commentPathInput struct {
	CommentID string `path:"commentID" format:"uuid"`
}

type commentListOutput struct {
	Body struct {
		Items []commentDTO `json:"items"`
	}
}

type commentOutput struct {
	Body commentDTO
}

type createCommentInput struct {
	CardID string `path:"cardID" format:"uuid"`
	Body   struct {
		Body string `json:"body" minLength:"1" maxLength:"10000"`
	}
}

type updateCommentInput struct {
	CommentID string `path:"commentID" format:"uuid"`
	Body      struct {
		Body string `json:"body" minLength:"1" maxLength:"10000"`
	}
}

func registerCommentRoutes(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID: "comments-list",
		Method:      http.MethodGet,
		Path:        "/v1/cards/{cardID}/comments",
		Summary:     "List card comments",
		Tags:        []string{"Comments"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *commentsCardInput) (*commentListOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		cardID, err := parseUUID(in.CardID)
		if err != nil {
			return nil, err
		}

		comments, err := deps.Content.ListComments(ctx, identity, cardID)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		out := &commentListOutput{}
		out.Body.Items = make([]commentDTO, 0, len(comments))
		for _, comment := range comments {
			out.Body.Items = append(out.Body.Items, newCommentDTO(comment))
		}
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "comments-create",
		Method:        http.MethodPost,
		Path:          "/v1/cards/{cardID}/comments",
		Summary:       "Add a card comment",
		Tags:          []string{"Comments"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *createCommentInput) (*commentOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		cardID, err := parseUUID(in.CardID)
		if err != nil {
			return nil, err
		}

		comment, err := deps.Content.AddComment(ctx, identity, cardID, in.Body.Body)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &commentOutput{Body: newCommentDTO(comment)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "comments-update",
		Method:      http.MethodPatch,
		Path:        "/v1/comments/{commentID}",
		Summary:     "Edit a card comment",
		Description: "The comment author and the board owner may edit a comment.",
		Tags:        []string{"Comments"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *updateCommentInput) (*commentOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		commentID, err := parseUUID(in.CommentID)
		if err != nil {
			return nil, err
		}

		comment, err := deps.Content.UpdateComment(ctx, identity, commentID, in.Body.Body)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &commentOutput{Body: newCommentDTO(comment)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "comments-delete",
		Method:        http.MethodDelete,
		Path:          "/v1/comments/{commentID}",
		Summary:       "Delete a card comment",
		Description:   "The comment author and the board owner may delete a comment.",
		Tags:          []string{"Comments"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *commentPathInput) (*emptyOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		commentID, err := parseUUID(in.CommentID)
		if err != nil {
			return nil, err
		}

		if err := deps.Content.DeleteComment(ctx, identity, commentID); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &emptyOutput{}, nil
	})
}

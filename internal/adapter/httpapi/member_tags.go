package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/alienpingu/lacard/internal/domain"
)

type createMemberTagInput struct {
	BoardID string `path:"boardID" format:"uuid"`
	Body    struct {
		Name  string `json:"name" minLength:"1" maxLength:"40"`
		Color string `json:"color" pattern:"^#[0-9a-fA-F]{6}$"`
	}
}

type updateMemberTagInput struct {
	TagID string `path:"tagID" format:"uuid"`
	Body  struct {
		Name  *string `json:"name,omitempty" minLength:"1" maxLength:"40"`
		Color *string `json:"color,omitempty" pattern:"^#[0-9a-fA-F]{6}$"`
	}
}

type memberTagPathInput struct {
	TagID string `path:"tagID" format:"uuid"`
}

type memberTagListOutput struct {
	Body struct {
		Items []memberTagOutputDTO `json:"items"`
	}
}

type memberTagOutputDTO struct {
	ID        string    `json:"id"`
	BoardID   string    `json:"board_id"`
	Name      string    `json:"name"`
	Color     string    `json:"color"`
	CreatedAt time.Time `json:"created_at"`
}

type memberTagOutput struct {
	Body memberTagOutputDTO
}

type assignMemberTagsInput struct {
	BoardID string `path:"boardID" format:"uuid"`
	UserID  string `path:"userID" format:"uuid"`
	Body    struct {
		TagIDs []string `json:"tag_ids"`
	}
}

func newMemberTagOutput(tag domain.MemberTag) memberTagOutputDTO {
	return memberTagOutputDTO{
		ID:        tag.ID.String(),
		BoardID:   tag.BoardID.String(),
		Name:      tag.Name,
		Color:     tag.Color,
		CreatedAt: tag.CreatedAt.UTC(),
	}
}

func registerMemberTagRoutes(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID: "member-tags-list",
		Method:      http.MethodGet,
		Path:        "/v1/boards/{boardID}/member-tags",
		Summary:     "List member labels",
		Tags:        []string{"Member tags"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *boardPathInput) (*memberTagListOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}
		tags, err := deps.MemberTags.List(ctx, identity, boardID)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		out := &memberTagListOutput{}
		out.Body.Items = make([]memberTagOutputDTO, 0, len(tags))
		for _, tag := range tags {
			out.Body.Items = append(out.Body.Items, newMemberTagOutput(tag))
		}
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "member-tags-create",
		Method:        http.MethodPost,
		Path:          "/v1/boards/{boardID}/member-tags",
		Summary:       "Create a member label",
		Description:   "Owner only. Member labels are board-scoped.",
		Tags:          []string{"Member tags"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusConflict, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *createMemberTagInput) (*memberTagOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}
		tag, err := deps.MemberTags.Create(ctx, identity, boardID, in.Body.Name, in.Body.Color)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &memberTagOutput{Body: newMemberTagOutput(tag)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "member-tags-update",
		Method:      http.MethodPatch,
		Path:        "/v1/member-tags/{tagID}",
		Summary:     "Rename or recolor a member label",
		Description: "Owner only.",
		Tags:        []string{"Member tags"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *updateMemberTagInput) (*memberTagOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		tagID, err := parseUUID(in.TagID)
		if err != nil {
			return nil, err
		}
		tag, err := deps.MemberTags.Update(ctx, identity, tagID, in.Body.Name, in.Body.Color)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &memberTagOutput{Body: newMemberTagOutput(tag)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "member-tags-delete",
		Method:        http.MethodDelete,
		Path:          "/v1/member-tags/{tagID}",
		Summary:       "Delete a member label",
		Description:   "Owner only. Deletion removes every assignment.",
		Tags:          []string{"Member tags"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *memberTagPathInput) (*emptyOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		tagID, err := parseUUID(in.TagID)
		if err != nil {
			return nil, err
		}
		if err := deps.MemberTags.Delete(ctx, identity, tagID); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &emptyOutput{}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "member-tags-assign",
		Method:        http.MethodPut,
		Path:          "/v1/boards/{boardID}/members/{userID}/member-tags",
		Summary:       "Replace a member's labels",
		Description:   "Owner only. Replaces the full label set for one member.",
		Tags:          []string{"Member tags"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *assignMemberTagsInput) (*emptyOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}
		userID, err := parseUUID(in.UserID)
		if err != nil {
			return nil, err
		}
		tagIDs, err := parseUUIDList(in.Body.TagIDs)
		if err != nil {
			return nil, err
		}
		if err := deps.MemberTags.Assign(ctx, identity, boardID, userID, tagIDs); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &emptyOutput{}, nil
	})
}

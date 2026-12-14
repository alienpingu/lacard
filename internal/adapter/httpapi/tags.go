package httpapi

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

type createTagInput struct {
	BoardID string `path:"boardID" format:"uuid"`
	Body    struct {
		Name  string `json:"name" minLength:"1" maxLength:"40"`
		Color string `json:"color" pattern:"^#[0-9a-fA-F]{6}$" doc:"Hex color, e.g. #36b37e"`
	}
}

type tagPathInput struct {
	TagID string `path:"tagID" format:"uuid"`
}

type tagOutput struct {
	Body tagDTO
}

type tagListOutput struct {
	Body struct {
		Items []tagDTO `json:"items"`
	}
}

type updateTagInput struct {
	TagID string `path:"tagID" format:"uuid"`
	Body  struct {
		Name  *string `json:"name,omitempty" minLength:"1" maxLength:"40"`
		Color *string `json:"color,omitempty" pattern:"^#[0-9a-fA-F]{6}$"`
	}
}

type setCardTagsInput struct {
	CardID string `path:"cardID" format:"uuid"`
	Body   struct {
		TagIDs []string `json:"tag_ids"`
	}
}

func registerTagRoutes(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID: "tags-list",
		Method:      http.MethodGet,
		Path:        "/v1/boards/{boardID}/tags",
		Summary:     "List tags",
		Tags:        []string{"Tags"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden},
	}, func(ctx context.Context, in *boardPathInput) (*tagListOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}

		tags, err := deps.Content.ListTags(ctx, identity, boardID)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		out := &tagListOutput{}
		out.Body.Items = make([]tagDTO, 0, len(tags))
		for _, tag := range tags {
			out.Body.Items = append(out.Body.Items, newTagDTO(tag))
		}
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "tags-create",
		Method:        http.MethodPost,
		Path:          "/v1/boards/{boardID}/tags",
		Summary:       "Create a tag",
		Tags:          []string{"Tags"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusConflict, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *createTagInput) (*tagOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}

		tag, err := deps.Content.CreateTag(ctx, identity, boardID, in.Body.Name, in.Body.Color)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &tagOutput{Body: newTagDTO(tag)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "tags-update",
		Method:      http.MethodPatch,
		Path:        "/v1/tags/{tagID}",
		Summary:     "Update a tag",
		Tags:        []string{"Tags"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *updateTagInput) (*tagOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		tagID, err := parseUUID(in.TagID)
		if err != nil {
			return nil, err
		}

		tag, err := deps.Content.UpdateTag(ctx, identity, tagID, in.Body.Name, in.Body.Color)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &tagOutput{Body: newTagDTO(tag)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "tags-delete",
		Method:        http.MethodDelete,
		Path:          "/v1/tags/{tagID}",
		Summary:       "Delete a tag",
		Description:   "Removes the tag from every card.",
		Tags:          []string{"Tags"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *tagPathInput) (*emptyOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		tagID, err := parseUUID(in.TagID)
		if err != nil {
			return nil, err
		}
		if err := deps.Content.DeleteTag(ctx, identity, tagID); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &emptyOutput{}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "cards-set-tags",
		Method:        http.MethodPut,
		Path:          "/v1/cards/{cardID}/tags",
		Summary:       "Replace card tags",
		Tags:          []string{"Tags"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *setCardTagsInput) (*emptyOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		cardID, err := parseUUID(in.CardID)
		if err != nil {
			return nil, err
		}
		tagIDs, err := parseUUIDList(in.Body.TagIDs)
		if err != nil {
			return nil, err
		}
		if err := deps.Content.SetCardTags(ctx, identity, cardID, tagIDs); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &emptyOutput{}, nil
	})
}

package httpapi

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/alienpingu/lacard/internal/app"
	"github.com/alienpingu/lacard/internal/domain"
)

type createBoardInput struct {
	Body struct {
		Name    string `json:"name" minLength:"1" maxLength:"100" doc:"Board name"`
		SpaceID string `json:"space_id,omitempty" format:"uuid" doc:"Optional destination space (space owner or admin)"`
	}
}

type boardPathInput struct {
	BoardID string `path:"boardID" format:"uuid"`
}

type copyBoardInput struct {
	BoardID string `path:"boardID" format:"uuid"`
	Body    struct {
		Name          *string `json:"name,omitempty" minLength:"1" maxLength:"100" doc:"Optional name; defaults to the source name plus copy"`
		TargetSpaceID *string `json:"target_space_id,omitempty" format:"uuid" doc:"Destination space (owner or admin); omitted copies outside any space"`
	}
}

type boardOutput struct {
	Body boardDTO
}

type boardListOutput struct {
	Body struct {
		Items []boardDTO `json:"items"`
	}
}

type updateBoardInput struct {
	BoardID string `path:"boardID" format:"uuid"`
	Body    struct {
		Name     *string `json:"name,omitempty" minLength:"1" maxLength:"100"`
		MeetURL  *string `json:"meet_url,omitempty" maxLength:"500" doc:"Empty string clears the call link"`
		IssueURL *string `json:"issue_url,omitempty" maxLength:"500" doc:"Empty string clears the issue link"`
	}
}

type reorderBoardsInput struct {
	Body struct {
		BoardIDs []string `json:"board_ids" minItems:"1" maxItems:"500" doc:"Board ids in display order"`
	}
}

type addMemberInput struct {
	BoardID string `path:"boardID" format:"uuid"`
	Body    struct {
		Email string `json:"email" format:"email" maxLength:"320" doc:"Email of an existing account"`
		Role  string `json:"role,omitempty" doc:"Only member is supported in v1"`
	}
}

type memberOutput struct {
	Body memberDTO
}

type removeMemberInput struct {
	BoardID string `path:"boardID" format:"uuid"`
	UserID  string `path:"userID" format:"uuid"`
}

func registerBoardRoutes(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID:   "boards-create",
		Method:        http.MethodPost,
		Path:          "/v1/boards",
		Summary:       "Create a board",
		Description:   "The creator becomes the board owner.",
		Tags:          []string{"Boards"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *createBoardInput) (*boardOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}

		spaceID, err := parseOptionalUUID(&in.Body.SpaceID)
		if err != nil {
			return nil, err
		}
		board, err := deps.Boards.CreateWithSpace(ctx, identity, in.Body.Name, spaceID)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &boardOutput{Body: newBoardDTO(board, domain.RoleOwner)}, nil
	})

	if deps.Content != nil {
		huma.Register(api, huma.Operation{
			OperationID:   "boards-copy",
			Method:        http.MethodPost,
			Path:          "/v1/boards/{boardID}/copy",
			Summary:       "Copy a board",
			Description:   "Copies columns, cards, sub-cards, checklists, tags, and templates into a destination space or outside any space. Comments, chat, invites, members, the call link and the issue link are not copied.",
			Tags:          []string{"Boards"},
			DefaultStatus: http.StatusCreated,
			Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
		}, func(ctx context.Context, in *copyBoardInput) (*boardOutput, error) {
			identity, err := requireIdentity(ctx)
			if err != nil {
				return nil, apiError(ctx, deps.Logger, err)
			}
			boardID, err := parseUUID(in.BoardID)
			if err != nil {
				return nil, err
			}
			targetSpaceID, err := parseOptionalUUID(in.Body.TargetSpaceID)
			if err != nil {
				return nil, err
			}
			board, err := deps.Content.CopyBoard(ctx, identity, boardID, app.CopyBoardCommand{
				Name:          in.Body.Name,
				TargetSpaceID: targetSpaceID,
			})
			if err != nil {
				return nil, apiError(ctx, deps.Logger, err)
			}
			return &boardOutput{Body: newBoardDTO(board, domain.RoleOwner)}, nil
		})
	}

	huma.Register(api, huma.Operation{
		OperationID: "boards-list",
		Method:      http.MethodGet,
		Path:        "/v1/boards",
		Summary:     "List boards",
		Description: "Returns boards the caller belongs to, with the caller's role.",
		Tags:        []string{"Boards"},
		Errors:      []int{http.StatusUnauthorized},
	}, func(ctx context.Context, _ *emptyInput) (*boardListOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}

		accesses, err := deps.Boards.List(ctx, identity)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}

		items := make([]boardDTO, 0, len(accesses))
		for _, access := range accesses {
			items = append(items, newBoardDTO(access.Board, access.Role))
		}
		out := &boardListOutput{}
		out.Body.Items = items
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "boards-reorder",
		Method:        http.MethodPut,
		Path:          "/v1/boards/order",
		Summary:       "Reorder boards",
		Description:   "Stores the caller's sidebar order. The order is per user.",
		Tags:          []string{"Boards"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *reorderBoardsInput) (*emptyOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardIDs, err := parseUUIDList(in.Body.BoardIDs)
		if err != nil {
			return nil, err
		}
		if err := deps.Boards.Reorder(ctx, identity, boardIDs); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &emptyOutput{}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "boards-get",
		Method:      http.MethodGet,
		Path:        "/v1/boards/{boardID}",
		Summary:     "Get a board",
		Description: "Returns the board and its members. Any member may read it.",
		Tags:        []string{"Boards"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *boardPathInput) (*boardOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}

		view, err := deps.Boards.Get(ctx, identity, boardID)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &boardOutput{Body: newBoardViewDTO(view)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "boards-update",
		Method:      http.MethodPatch,
		Path:        "/v1/boards/{boardID}",
		Summary:     "Update a board",
		Description: "Rename a board or update its call or issue link. Owner only.",
		Tags:        []string{"Boards"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *updateBoardInput) (*boardOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}

		if in.Body.Name == nil && in.Body.MeetURL == nil && in.Body.IssueURL == nil {
			return nil, huma.Error422UnprocessableEntity("provide name, meet_url, or issue_url")
		}
		var board domain.Board
		if in.Body.Name != nil {
			board, err = deps.Boards.Rename(ctx, identity, boardID, *in.Body.Name)
			if err != nil {
				return nil, apiError(ctx, deps.Logger, err)
			}
		}
		if in.Body.MeetURL != nil {
			board, err = deps.Boards.SetMeetURL(ctx, identity, boardID, *in.Body.MeetURL)
			if err != nil {
				return nil, apiError(ctx, deps.Logger, err)
			}
		}
		if in.Body.IssueURL != nil {
			board, err = deps.Boards.SetIssueURL(ctx, identity, boardID, *in.Body.IssueURL)
			if err != nil {
				return nil, apiError(ctx, deps.Logger, err)
			}
		}
		return &boardOutput{Body: newBoardDTO(board, domain.RoleOwner)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "boards-delete",
		Method:        http.MethodDelete,
		Path:          "/v1/boards/{boardID}",
		Summary:       "Delete a board",
		Description:   "Owner only. Cascades to columns, cards, checklists, tags, and members.",
		Tags:          []string{"Boards"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *boardPathInput) (*emptyOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}
		if err := deps.Boards.Delete(ctx, identity, boardID); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &emptyOutput{}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "boards-add-member",
		Method:        http.MethodPost,
		Path:          "/v1/boards/{boardID}/members",
		Summary:       "Add a member",
		Description:   "Owner only. Adds an existing account by email.",
		Tags:          []string{"Boards"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *addMemberInput) (*memberOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}

		member, err := deps.Boards.AddMember(
			ctx, identity, boardID, in.Body.Email, domain.Role(in.Body.Role),
		)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &memberOutput{Body: newMemberDTO(member)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "boards-remove-member",
		Method:        http.MethodDelete,
		Path:          "/v1/boards/{boardID}/members/{userID}",
		Summary:       "Remove a member",
		Description:   "Owner only. Owners cannot remove themselves.",
		Tags:          []string{"Boards"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *removeMemberInput) (*emptyOutput, error) {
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
		if err := deps.Boards.RemoveMember(ctx, identity, boardID, userID); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &emptyOutput{}, nil
	})
}

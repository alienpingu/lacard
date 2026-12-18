package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/alienpingu/lacard/internal/app"
	"github.com/alienpingu/lacard/internal/domain"
)

type spaceDTO struct {
	ID        string           `json:"id"`
	Name      string           `json:"name"`
	Role      string           `json:"role"`
	CreatedBy string           `json:"created_by"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
	Members   []spaceMemberDTO `json:"members,omitempty"`
	Boards    []boardDTO       `json:"boards,omitempty"`
}

type spaceMemberDTO struct {
	UserID      string    `json:"user_id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
	AvatarURL   string    `json:"avatar_url,omitempty"`
	Role        string    `json:"role"`
	JoinedAt    time.Time `json:"joined_at"`
}

func newSpaceMemberDTO(member domain.SpaceMember) spaceMemberDTO {
	return spaceMemberDTO{
		UserID: member.UserID.String(), Email: member.Email, DisplayName: member.DisplayName,
		AvatarURL: member.AvatarURL, Role: string(member.Role), JoinedAt: member.JoinedAt.UTC(),
	}
}

func newSpaceDTO(view app.SpaceView) spaceDTO {
	dto := spaceDTO{
		ID: view.Space.ID.String(), Name: view.Space.Name, Role: string(view.Role),
		CreatedBy: view.Space.CreatedBy.String(), CreatedAt: view.Space.CreatedAt.UTC(),
		UpdatedAt: view.Space.UpdatedAt.UTC(),
	}
	if view.Members != nil {
		dto.Members = make([]spaceMemberDTO, 0, len(view.Members))
		for _, member := range view.Members {
			dto.Members = append(dto.Members, newSpaceMemberDTO(member))
		}
	}
	if view.Boards != nil {
		boardRole := domain.RoleMember
		if view.Role.CanManage() {
			boardRole = domain.RoleOwner
		}
		dto.Boards = make([]boardDTO, 0, len(view.Boards))
		for _, board := range view.Boards {
			dto.Boards = append(dto.Boards, newBoardDTO(board, boardRole))
		}
	}
	return dto
}

type spaceCreateInput struct {
	Body struct {
		Name string `json:"name" minLength:"1" maxLength:"100"`
	}
}

type spacePathInput struct {
	SpaceID string `path:"spaceID" format:"uuid"`
}

type spaceUpdateInput struct {
	SpaceID string `path:"spaceID" format:"uuid"`
	Body    struct {
		Name string `json:"name" minLength:"1" maxLength:"100"`
	}
}

type spaceOutput struct {
	Body spaceDTO
}

type spaceListOutput struct {
	Body struct {
		Items []spaceDTO `json:"items"`
	}
}

type spaceMemberInput struct {
	SpaceID string `path:"spaceID" format:"uuid"`
	Body    struct {
		Email string `json:"email" format:"email" maxLength:"320"`
	}
}

type spaceMemberOutput struct {
	Body spaceMemberDTO
}

type spaceMemberRoleInput struct {
	SpaceID string `path:"spaceID" format:"uuid"`
	UserID  string `path:"userID" format:"uuid"`
	Body    struct {
		Role string `json:"role" enum:"admin,member"`
	}
}

type spaceMemberPathInput struct {
	SpaceID string `path:"spaceID" format:"uuid"`
	UserID  string `path:"userID" format:"uuid"`
}

type spaceBoardInput struct {
	SpaceID string `path:"spaceID" format:"uuid"`
	Body    struct {
		BoardID string `json:"board_id" format:"uuid"`
	}
}

type spaceBoardPathInput struct {
	SpaceID string `path:"spaceID" format:"uuid"`
	BoardID string `path:"boardID" format:"uuid"`
}

type spaceReorderInput struct {
	SpaceID string `path:"spaceID" format:"uuid"`
	Body    struct {
		BoardIDs []string `json:"board_ids" minItems:"1" maxItems:"500"`
	}
}

func registerSpaceRoutes(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID:   "spaces-create",
		Method:        http.MethodPost,
		Path:          "/v1/spaces",
		Summary:       "Create a space",
		Description:   "Creates a shared-membership group of boards. The creator becomes space owner.",
		Tags:          []string{"Spaces"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *spaceCreateInput) (*spaceOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		view, err := deps.Spaces.Create(ctx, identity, in.Body.Name)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &spaceOutput{Body: newSpaceDTO(view)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "spaces-list",
		Method:      http.MethodGet,
		Path:        "/v1/spaces",
		Summary:     "List spaces",
		Description: "Returns spaces the caller belongs to.",
		Tags:        []string{"Spaces"},
		Errors:      []int{http.StatusUnauthorized},
	}, func(ctx context.Context, _ *emptyInput) (*spaceListOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		spaces, err := deps.Spaces.List(ctx, identity)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		out := &spaceListOutput{}
		out.Body.Items = make([]spaceDTO, 0, len(spaces))
		for _, access := range spaces {
			out.Body.Items = append(out.Body.Items, newSpaceDTO(app.SpaceView{Space: access.Space, Role: access.Role}))
		}
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "spaces-get",
		Method:      http.MethodGet,
		Path:        "/v1/spaces/{spaceID}",
		Summary:     "Get a space with members and boards",
		Tags:        []string{"Spaces"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *spacePathInput) (*spaceOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		spaceID, err := parseUUID(in.SpaceID)
		if err != nil {
			return nil, err
		}
		view, err := deps.Spaces.Get(ctx, identity, spaceID)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &spaceOutput{Body: newSpaceDTO(view)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "spaces-update",
		Method:      http.MethodPatch,
		Path:        "/v1/spaces/{spaceID}",
		Summary:     "Rename a space",
		Description: "Owner only.",
		Tags:        []string{"Spaces"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *spaceUpdateInput) (*spaceOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		spaceID, err := parseUUID(in.SpaceID)
		if err != nil {
			return nil, err
		}
		if _, err := deps.Spaces.Rename(ctx, identity, spaceID, in.Body.Name); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		view, err := deps.Spaces.Get(ctx, identity, spaceID)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &spaceOutput{Body: newSpaceDTO(view)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "spaces-delete",
		Method:        http.MethodDelete,
		Path:          "/v1/spaces/{spaceID}",
		Summary:       "Delete a space",
		Description:   "Owner only. Boards are detached and keep their direct memberships.",
		Tags:          []string{"Spaces"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *spacePathInput) (*emptyOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		spaceID, err := parseUUID(in.SpaceID)
		if err != nil {
			return nil, err
		}
		if err := deps.Spaces.Delete(ctx, identity, spaceID); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &emptyOutput{}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "spaces-add-member",
		Method:        http.MethodPost,
		Path:          "/v1/spaces/{spaceID}/members",
		Summary:       "Add a space member",
		Description:   "Owner only. The user gets access to every board in the space.",
		Tags:          []string{"Spaces"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *spaceMemberInput) (*spaceMemberOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		spaceID, err := parseUUID(in.SpaceID)
		if err != nil {
			return nil, err
		}
		member, err := deps.Spaces.AddMember(ctx, identity, spaceID, in.Body.Email)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &spaceMemberOutput{Body: newSpaceMemberDTO(member)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "spaces-update-member-role",
		Method:      http.MethodPatch,
		Path:        "/v1/spaces/{spaceID}/members/{userID}",
		Summary:     "Change a space member role",
		Description: "Owner only. Promotes or demotes a non-owner member between admin and member.",
		Tags:        []string{"Spaces"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *spaceMemberRoleInput) (*spaceMemberOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		spaceID, err := parseUUID(in.SpaceID)
		if err != nil {
			return nil, err
		}
		userID, err := parseUUID(in.UserID)
		if err != nil {
			return nil, err
		}
		member, err := deps.Spaces.UpdateMemberRole(ctx, identity, spaceID, userID, domain.Role(in.Body.Role))
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &spaceMemberOutput{Body: newSpaceMemberDTO(member)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "spaces-remove-member",
		Method:        http.MethodDelete,
		Path:          "/v1/spaces/{spaceID}/members/{userID}",
		Summary:       "Remove a space member",
		Description:   "Owner only.",
		Tags:          []string{"Spaces"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *spaceMemberPathInput) (*emptyOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		spaceID, err := parseUUID(in.SpaceID)
		if err != nil {
			return nil, err
		}
		userID, err := parseUUID(in.UserID)
		if err != nil {
			return nil, err
		}
		if err := deps.Spaces.RemoveMember(ctx, identity, spaceID, userID); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &emptyOutput{}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "spaces-add-board",
		Method:        http.MethodPost,
		Path:          "/v1/spaces/{spaceID}/boards",
		Summary:       "Add a board to a space",
		Description:   "Space owner/admin and board owner only.",
		Tags:          []string{"Spaces"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *spaceBoardInput) (*emptyOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		spaceID, err := parseUUID(in.SpaceID)
		if err != nil {
			return nil, err
		}
		boardID, err := parseUUID(in.Body.BoardID)
		if err != nil {
			return nil, err
		}
		if err := deps.Spaces.AddBoard(ctx, identity, spaceID, boardID); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &emptyOutput{}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "spaces-remove-board",
		Method:        http.MethodDelete,
		Path:          "/v1/spaces/{spaceID}/boards/{boardID}",
		Summary:       "Remove a board from a space",
		Tags:          []string{"Spaces"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *spaceBoardPathInput) (*emptyOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		spaceID, err := parseUUID(in.SpaceID)
		if err != nil {
			return nil, err
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}
		if err := deps.Spaces.RemoveBoard(ctx, identity, spaceID, boardID); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &emptyOutput{}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "spaces-reorder-boards",
		Method:        http.MethodPut,
		Path:          "/v1/spaces/{spaceID}/boards/order",
		Summary:       "Reorder boards in a space",
		Description:   "Space owner or admin only.",
		Tags:          []string{"Spaces"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *spaceReorderInput) (*emptyOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		spaceID, err := parseUUID(in.SpaceID)
		if err != nil {
			return nil, err
		}
		boardIDs, err := parseUUIDList(in.Body.BoardIDs)
		if err != nil {
			return nil, err
		}
		if err := deps.Spaces.ReorderBoards(ctx, identity, spaceID, boardIDs); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &emptyOutput{}, nil
	})
}

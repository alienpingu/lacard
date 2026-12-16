package httpapi

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/alienpingu/lacard/internal/app"
)

type adminUserListInput struct {
	Query string `query:"q"`
}

type adminUserListOutput struct {
	Body struct {
		Items []userDTO `json:"items"`
	}
}

type adminCreateUserInput struct {
	Body struct {
		Email       string `json:"email" format:"email" maxLength:"320"`
		Password    string `json:"password" minLength:"12" maxLength:"200"`
		DisplayName string `json:"display_name" minLength:"1" maxLength:"80"`
		IsAdmin     bool   `json:"is_admin,omitempty"`
	}
}

type adminUpdateUserInput struct {
	UserID string `path:"userID" format:"uuid"`
	Body   struct {
		DisplayName *string `json:"display_name,omitempty" minLength:"1" maxLength:"80"`
		IsAdmin     *bool   `json:"is_admin,omitempty"`
		Disabled    *bool   `json:"disabled,omitempty"`
		Password    *string `json:"password,omitempty" minLength:"12" maxLength:"200"`
	}
}

type adminUserOutput struct {
	Body userDTO
}

func registerAdminRoutes(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID: "admin-users-list",
		Method:      http.MethodGet,
		Path:        "/v1/admin/users",
		Summary:     "List or search users",
		Description: "Admin only.",
		Tags:        []string{"Admin"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden},
	}, func(ctx context.Context, in *adminUserListInput) (*adminUserListOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		users, err := deps.Auth.ListUsers(ctx, identity, in.Query)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		out := &adminUserListOutput{}
		out.Body.Items = make([]userDTO, 0, len(users))
		for _, user := range users {
			out.Body.Items = append(out.Body.Items, newUserDTO(user))
		}
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "admin-users-create",
		Method:        http.MethodPost,
		Path:          "/v1/admin/users",
		Summary:       "Create a user",
		Description:   "Admin only.",
		Tags:          []string{"Admin"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusConflict, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *adminCreateUserInput) (*adminUserOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		user, err := deps.Auth.CreateUser(ctx, identity, app.AdminCreateUserCommand{
			Email: in.Body.Email, Password: in.Body.Password,
			DisplayName: in.Body.DisplayName, IsAdmin: in.Body.IsAdmin,
		})
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &adminUserOutput{Body: newUserDTO(user)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "admin-users-update",
		Method:      http.MethodPatch,
		Path:        "/v1/admin/users/{userID}",
		Summary:     "Update, disable, or promote a user",
		Description: "Admin only. The last active admin cannot be disabled or demoted.",
		Tags:        []string{"Admin"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *adminUpdateUserInput) (*adminUserOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		userID, err := parseUUID(in.UserID)
		if err != nil {
			return nil, err
		}
		user, err := deps.Auth.UpdateUser(ctx, identity, userID, app.AdminUpdateUserCommand{
			DisplayName: in.Body.DisplayName, IsAdmin: in.Body.IsAdmin,
			Disabled: in.Body.Disabled, Password: in.Body.Password,
		})
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &adminUserOutput{Body: newUserDTO(user)}, nil
	})
}

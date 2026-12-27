package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/alienpingu/lacard/internal/domain"
)

type customFieldDTO struct {
	ID         string    `json:"id"`
	BoardID    string    `json:"board_id"`
	Label      string    `json:"label"`
	FieldType  string    `json:"field_type"`
	Expression string    `json:"expression,omitempty"`
	Required   bool      `json:"required"`
	Position   int64     `json:"position"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func newCustomFieldDTO(field domain.BoardCustomField) customFieldDTO {
	return customFieldDTO{
		ID: field.ID.String(), BoardID: field.BoardID.String(), Label: field.Label,
		FieldType: string(field.Type), Expression: field.Expression, Required: field.Required, Position: field.Position,
		CreatedAt: field.CreatedAt.UTC(), UpdatedAt: field.UpdatedAt.UTC(),
	}
}

type createCustomFieldInput struct {
	BoardID string `path:"boardID" format:"uuid"`
	Body    struct {
		Label      string `json:"label" minLength:"1" maxLength:"100"`
		FieldType  string `json:"field_type" enum:"text,number,formula"`
		Expression string `json:"expression,omitempty" maxLength:"500"`
		Required   bool   `json:"required,omitempty"`
	}
}

type customFieldOutput struct {
	Body customFieldDTO
}

type customFieldPathInput struct {
	FieldID string `path:"fieldID" format:"uuid"`
}

type updateCustomFieldInput struct {
	FieldID string `path:"fieldID" format:"uuid"`
	Body    struct {
		Label      *string `json:"label,omitempty" minLength:"1" maxLength:"100"`
		FieldType  *string `json:"field_type,omitempty" enum:"text,number,formula"`
		Expression *string `json:"expression,omitempty" maxLength:"500"`
		Required   *bool   `json:"required,omitempty"`
	}
}

type setCustomFieldValueInput struct {
	CardID  string `path:"cardID" format:"uuid"`
	FieldID string `path:"fieldID" format:"uuid"`
	Body    struct {
		Value string `json:"value" maxLength:"2000"`
	}
}

type customFieldValueOutput struct {
	Body struct {
		CardID  string `json:"card_id"`
		FieldID string `json:"field_id"`
		Value   string `json:"value"`
	}
}

func registerCustomFieldRoutes(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID:   "custom-fields-create",
		Method:        http.MethodPost,
		Path:          "/v1/boards/{boardID}/custom-fields",
		Summary:       "Create a board custom field",
		Description:   "Creates a board-level custom field definition shared by every card on the board.",
		Tags:          []string{"Custom fields"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusConflict, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *createCustomFieldInput) (*customFieldOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}
		field, err := deps.Content.CreateCustomField(ctx, identity, boardID, in.Body.Label, in.Body.FieldType, in.Body.Required, in.Body.Expression)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &customFieldOutput{Body: newCustomFieldDTO(field)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "custom-fields-update",
		Method:      http.MethodPatch,
		Path:        "/v1/custom-fields/{fieldID}",
		Summary:     "Update a custom field",
		Tags:        []string{"Custom fields"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *updateCustomFieldInput) (*customFieldOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		fieldID, err := parseUUID(in.FieldID)
		if err != nil {
			return nil, err
		}
		field, err := deps.Content.UpdateCustomField(ctx, identity, fieldID, in.Body.Label, in.Body.FieldType, in.Body.Required, in.Body.Expression)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &customFieldOutput{Body: newCustomFieldDTO(field)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "custom-fields-delete",
		Method:        http.MethodDelete,
		Path:          "/v1/custom-fields/{fieldID}",
		Summary:       "Delete a custom field",
		Description:   "Deletes the definition and all card values for it.",
		Tags:          []string{"Custom fields"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *customFieldPathInput) (*emptyOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		fieldID, err := parseUUID(in.FieldID)
		if err != nil {
			return nil, err
		}
		if err := deps.Content.DeleteCustomField(ctx, identity, fieldID); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &emptyOutput{}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "card-custom-field-set",
		Method:      http.MethodPut,
		Path:        "/v1/cards/{cardID}/custom-fields/{fieldID}",
		Summary:     "Set a card custom field value",
		Description: "Sets or clears one value on a card. Empty value clears it.",
		Tags:        []string{"Custom fields"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *setCustomFieldValueInput) (*customFieldValueOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		cardID, err := parseUUID(in.CardID)
		if err != nil {
			return nil, err
		}
		fieldID, err := parseUUID(in.FieldID)
		if err != nil {
			return nil, err
		}
		value, err := deps.Content.SetCardCustomFieldValue(ctx, identity, cardID, fieldID, in.Body.Value)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		out := &customFieldValueOutput{}
		out.Body.CardID = cardID.String()
		out.Body.FieldID = fieldID.String()
		out.Body.Value = value
		return out, nil
	})
}

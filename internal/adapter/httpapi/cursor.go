package httpapi

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

type cursorInput struct {
	BoardID string `path:"boardID" format:"uuid"`
	Body    struct {
		X float64 `json:"x" minimum:"0" maximum:"1" doc:"Normalized x inside the board container"`
		Y float64 `json:"y" minimum:"0" maximum:"1" doc:"Normalized y inside the board container"`
	}
}

func registerCursorRoutes(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID:   "cursor-publish",
		Method:        http.MethodPost,
		Path:          "/v1/boards/{boardID}/cursor",
		Summary:       "Broadcast a live cursor position",
		Description:   "Validates board membership and publishes an ephemeral cursor event. Nothing is stored, and private mode suppresses delivery.",
		Tags:          []string{"Facilitation"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *cursorInput) (*emptyOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}
		if err := deps.Cursors.Publish(ctx, identity, boardID, in.Body.X, in.Body.Y); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &emptyOutput{}, nil
	})
}

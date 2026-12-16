package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/alienpingu/lacard/internal/app"
	"github.com/alienpingu/lacard/internal/domain"
	"github.com/danielgtaylor/huma/v2"
)

type facilitationTimerDTO struct {
	Running          bool       `json:"running"`
	DurationSeconds  int        `json:"duration_seconds"`
	EndsAt           *time.Time `json:"ends_at,omitempty"`
	RemainingSeconds int        `json:"remaining_seconds"`
}

type facilitationSpotlightDTO struct {
	CardID   *string `json:"card_id,omitempty"`
	ColumnID *string `json:"column_id,omitempty"`
}

type facilitationDTO struct {
	BoardID   string                    `json:"board_id"`
	Timer     facilitationTimerDTO      `json:"timer"`
	Locked    bool                      `json:"locked"`
	Private   bool                      `json:"private"`
	Spotlight *facilitationSpotlightDTO `json:"spotlight,omitempty"`
	UpdatedAt time.Time                 `json:"updated_at"`
}

type facilitationInput struct {
	BoardID string `path:"boardID" format:"uuid"`
	Body    struct {
		Action          string  `json:"action" enum:"timer.start,timer.pause,timer.reset,lock,unlock,private.on,private.off,spotlight.set,spotlight.clear,session.end"`
		DurationSeconds int     `json:"duration_seconds,omitempty" minimum:"0"`
		CardID          *string `json:"card_id,omitempty" format:"uuid"`
		ColumnID        *string `json:"column_id,omitempty" format:"uuid"`
	}
}

type facilitationOutput struct {
	Body facilitationDTO
}

func registerFacilitationRoutes(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID: "facilitation-get",
		Method:      http.MethodGet,
		Path:        "/v1/boards/{boardID}/facilitation",
		Summary:     "Get the live facilitation state",
		Description: "Any board member may read the timer, lock, private mode, and spotlight state.",
		Tags:        []string{"Facilitation"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *boardPathInput) (*facilitationOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}
		state, err := deps.Facilitation.Get(ctx, identity, boardID)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &facilitationOutput{Body: newFacilitationDTO(state)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "facilitation-control",
		Method:      http.MethodPost,
		Path:        "/v1/boards/{boardID}/facilitation",
		Summary:     "Control a facilitation tool",
		Description: "Owner only. Tools broadcast their new state over the board channel.",
		Tags:        []string{"Facilitation"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusConflict, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *facilitationInput) (*facilitationOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}
		cardID, err := parseOptionalUUID(in.Body.CardID)
		if err != nil {
			return nil, err
		}
		columnID, err := parseOptionalUUID(in.Body.ColumnID)
		if err != nil {
			return nil, err
		}
		state, err := deps.Facilitation.Control(ctx, identity, boardID, app.FacilitationCommand{
			Action:          in.Body.Action,
			DurationSeconds: in.Body.DurationSeconds,
			CardID:          cardID,
			ColumnID:        columnID,
		})
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &facilitationOutput{Body: newFacilitationDTO(state)}, nil
	})
}

func newFacilitationDTO(state domain.FacilitationState) facilitationDTO {
	now := time.Now()
	dto := facilitationDTO{
		BoardID: state.BoardID.String(),
		Timer: facilitationTimerDTO{
			Running:          state.Timer.Running,
			DurationSeconds:  state.Timer.DurationSeconds,
			RemainingSeconds: state.Timer.RemainingSeconds(now),
		},
		Locked:    state.Locked,
		Private:   state.Private,
		UpdatedAt: state.UpdatedAt.UTC(),
	}
	if state.Timer.EndsAt != nil {
		endsAt := state.Timer.EndsAt.UTC()
		dto.Timer.EndsAt = &endsAt
	}
	if state.Spotlight != nil {
		spotlight := &facilitationSpotlightDTO{}
		if state.Spotlight.CardID != nil {
			value := state.Spotlight.CardID.String()
			spotlight.CardID = &value
		}
		if state.Spotlight.ColumnID != nil {
			value := state.Spotlight.ColumnID.String()
			spotlight.ColumnID = &value
		}
		dto.Spotlight = spotlight
	}
	return dto
}

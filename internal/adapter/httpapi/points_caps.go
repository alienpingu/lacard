package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/alienpingu/lacard/internal/app"
	"github.com/alienpingu/lacard/internal/domain"
)

type boardPointsSettingsInput struct {
	BoardID string `path:"boardID" format:"uuid"`
	Body    struct {
		PointsCap     *float64 `json:"points_cap,omitempty"`
		PointsCapMode string   `json:"points_cap_mode,omitempty" enum:"warn,block"`
		ResetEvery    *int     `json:"points_reset_every,omitempty"`
		ResetUnit     string   `json:"points_reset_unit,omitempty" enum:"day,week,month"`
	}
}

type boardPointsSettingsDTO struct {
	BoardID         string     `json:"board_id"`
	PointsCap       *float64   `json:"points_cap,omitempty"`
	PointsCapMode   string     `json:"points_cap_mode"`
	ResetEvery      *int       `json:"points_reset_every,omitempty"`
	ResetUnit       string     `json:"points_reset_unit,omitempty"`
	ResetAt         *time.Time `json:"points_reset_at,omitempty"`
	PeriodStartedAt *time.Time `json:"points_period_started_at,omitempty"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type boardPointsSettingsOutput struct {
	Body boardPointsSettingsDTO
}

type columnPointsCapInput struct {
	ColumnID string `path:"columnID" format:"uuid"`
	Body     struct {
		PointsCap *float64 `json:"points_cap,omitempty"`
	}
}

type columnPointsCapOutput struct {
	Body struct {
		ColumnID  string   `json:"column_id"`
		PointsCap *float64 `json:"points_cap"`
	}
}

func newBoardPointsSettingsDTO(settings domain.BoardPointsSettings) boardPointsSettingsDTO {
	dto := boardPointsSettingsDTO{
		BoardID:       settings.BoardID.String(),
		PointsCap:     settings.PointsCap,
		PointsCapMode: settings.PointsCapMode,
		ResetEvery:    settings.ResetEvery,
		ResetUnit:     settings.ResetUnit,
		UpdatedAt:     settings.UpdatedAt.UTC(),
	}
	if settings.ResetAt != nil {
		value := settings.ResetAt.UTC()
		dto.ResetAt = &value
	}
	if settings.PeriodStartedAt != nil {
		value := settings.PeriodStartedAt.UTC()
		dto.PeriodStartedAt = &value
	}
	return dto
}

func registerPointsCapRoutes(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID: "boards-points-cap-set",
		Method:      http.MethodPatch,
		Path:        "/v1/boards/{boardID}/points-cap",
		Summary:     "Set board point caps and reset schedule",
		Description: "Owner only. Sets the board total point cap, warn/block mode, and optional reset interval (null/omitted disables).",
		Tags:        []string{"Boards"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *boardPointsSettingsInput) (*boardPointsSettingsOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}
		settings, err := deps.Content.SetBoardPointsSettings(ctx, identity, boardID, app.BoardPointsSettingsCommand{
			PointsCap:     in.Body.PointsCap,
			PointsCapMode: in.Body.PointsCapMode,
			ResetEvery:    in.Body.ResetEvery,
			ResetUnit:     in.Body.ResetUnit,
		})
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &boardPointsSettingsOutput{Body: newBoardPointsSettingsDTO(settings)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "columns-points-cap-set",
		Method:      http.MethodPatch,
		Path:        "/v1/columns/{columnID}/points-cap",
		Summary:     "Set a column point cap",
		Description: "Owner only. Sets or clears one column's active points cap.",
		Tags:        []string{"Columns"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *columnPointsCapInput) (*columnPointsCapOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		columnID, err := parseUUID(in.ColumnID)
		if err != nil {
			return nil, err
		}
		cap, err := deps.Content.SetColumnPointsCap(ctx, identity, columnID, in.Body.PointsCap)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		out := &columnPointsCapOutput{}
		out.Body.ColumnID = columnID.String()
		out.Body.PointsCap = cap
		return out, nil
	})
}

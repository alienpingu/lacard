package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/alienpingu/lacard/internal/app"
	"github.com/alienpingu/lacard/internal/domain"
)

type exportBoardInput struct {
	BoardID string `path:"boardID" format:"uuid"`
	Format  string `query:"format" doc:"json or csv (defaults to json)"`
}

type importBoardInput struct {
	BoardID string `path:"boardID" format:"uuid"`
	Body    struct {
		Format string `json:"format" enum:"json,csv"`
		Data   string `json:"data" maxLength:"2000000"`
	}
}

type importBoardOutput struct {
	Body struct {
		Columns      int `json:"columns"`
		Tags         int `json:"tags"`
		CustomFields int `json:"custom_fields"`
		Cards        int `json:"cards"`
	}
}

func registerBoardDataRoutes(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID: "boards-export",
		Method:      http.MethodGet,
		Path:        "/v1/boards/{boardID}/export",
		Summary:     "Export board data",
		Description: "Exports active columns, cards, sub-cards, tags, custom fields, checklists, estimates and dates as JSON or CSV.",
		Tags:        []string{"Boards"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *exportBoardInput) (*huma.StreamResponse, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}
		format := strings.ToLower(strings.TrimSpace(in.Format))
		if format == "" {
			format = "json"
		}
		if format != "json" && format != "csv" {
			return nil, apiError(ctx, deps.Logger, domain.Invalid("format", "must be json or csv"))
		}
		export, err := deps.Content.ExportBoard(ctx, identity, boardID)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		var payload []byte
		var contentType string
		if format == "csv" {
			payload, err = app.ExportBoardCSV(export)
			contentType = "text/csv; charset=utf-8"
		} else {
			payload, err = json.MarshalIndent(export, "", "  ")
			contentType = "application/json; charset=utf-8"
		}
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		filename := exportFilename(export.Board.Name, format)
		return &huma.StreamResponse{
			Body: func(hctx huma.Context) {
				hctx.SetHeader("Content-Type", contentType)
				hctx.SetHeader("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
				_, _ = hctx.BodyWriter().Write(payload)
			},
		}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "boards-import",
		Method:      http.MethodPost,
		Path:        "/v1/boards/{boardID}/import",
		Summary:     "Import board data",
		Description: "Imports JSON or CSV board data into the board. Missing columns, tags and custom fields are created; invalid files are rejected atomically.",
		Tags:        []string{"Boards"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity, http.StatusRequestEntityTooLarge},
	}, func(ctx context.Context, in *importBoardInput) (*importBoardOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}
		format := strings.ToLower(strings.TrimSpace(in.Body.Format))
		if format != "json" && format != "csv" {
			return nil, apiError(ctx, deps.Logger, domain.Invalid("format", "must be json or csv"))
		}
		if len(in.Body.Data) == 0 {
			return nil, apiError(ctx, deps.Logger, domain.Invalid("data", "file is empty"))
		}
		if len(in.Body.Data) > app.MaxBoardImportBytes {
			return nil, apiError(ctx, deps.Logger, domain.Invalid("data", fmt.Sprintf("file must be at most %d bytes", app.MaxBoardImportBytes)))
		}
		var export app.BoardExport
		if format == "csv" {
			export, err = app.ParseBoardCSV([]byte(in.Body.Data))
		} else {
			export, err = app.ParseBoardJSON([]byte(in.Body.Data))
		}
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		result, err := deps.Content.ImportBoard(ctx, identity, boardID, export)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		out := &importBoardOutput{}
		out.Body.Columns = result.Columns
		out.Body.Tags = result.Tags
		out.Body.CustomFields = result.CustomFields
		out.Body.Cards = result.Cards
		return out, nil
	})
}

func exportFilename(boardName, format string) string {
	var builder strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(boardName)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			builder.WriteRune(r)
			lastDash = false
		} else if !lastDash && builder.Len() > 0 {
			builder.WriteByte('-')
			lastDash = true
		}
	}
	slug := strings.Trim(builder.String(), "-")
	if slug == "" {
		slug = "board"
	}
	if len(slug) > 60 {
		slug = strings.Trim(slug[:60], "-")
	}
	return url.PathEscape(fmt.Sprintf("lacard-%s.%s", slug, format))
}

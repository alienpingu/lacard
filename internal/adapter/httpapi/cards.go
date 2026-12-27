package httpapi

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/app"
)

type createCardInput struct {
	BoardID string `path:"boardID" format:"uuid"`
	Body    struct {
		ColumnID        *string    `json:"column_id,omitempty" format:"uuid" doc:"Required for a top-level card"`
		ParentID        *string    `json:"parent_id,omitempty" format:"uuid" doc:"Required for a sub-card"`
		Title           string     `json:"title" minLength:"1" maxLength:"200"`
		Description     string     `json:"description,omitempty" maxLength:"20000"`
		StartAt         *time.Time `json:"start_at,omitempty"`
		DueAt           *time.Time `json:"due_at,omitempty"`
		Estimate        *float64   `json:"estimate,omitempty" minimum:"0" maximum:"1000000" doc:"Estimate in points"`
		BlockedByCardID *string    `json:"blocked_by_card_id,omitempty" format:"uuid"`
		AssigneeID      *string    `json:"assignee_id,omitempty" format:"uuid"`
		TagIDs          []string   `json:"tag_ids,omitempty"`
	}
}

type cardPathInput struct {
	CardID string `path:"cardID" format:"uuid"`
}

type cardOutput struct {
	Body cardDTO
}

type cardListOutput struct {
	Body struct {
		Items []cardDTO `json:"items"`
	}
}

type updateCardInput struct {
	CardID string `path:"cardID" format:"uuid"`
	Body   struct {
		Title           *string    `json:"title,omitempty" minLength:"1" maxLength:"200"`
		Description     *string    `json:"description,omitempty" maxLength:"20000"`
		StartAt         *time.Time `json:"start_at,omitempty"`
		ClearStartAt    bool       `json:"clear_start_at,omitempty"`
		DueAt           *time.Time `json:"due_at,omitempty"`
		ClearDueAt      bool       `json:"clear_due_at,omitempty"`
		Estimate        *float64   `json:"estimate,omitempty" minimum:"0" maximum:"1000000" doc:"Estimate in points"`
		ClearEstimate   bool       `json:"clear_estimate,omitempty"`
		BlockedByCardID *string    `json:"blocked_by_card_id,omitempty" format:"uuid"`
		ClearBlockedBy  bool       `json:"clear_blocked_by,omitempty"`
		AssigneeID      *string    `json:"assignee_id,omitempty" format:"uuid"`
		ClearAssignee   bool       `json:"clear_assignee,omitempty"`
		Done            *bool      `json:"done,omitempty"`
	}
}

type cloneCardInput struct {
	CardID string `path:"cardID" format:"uuid"`
	Body   struct {
		TargetBoardID   *string `json:"target_board_id,omitempty" format:"uuid"`
		TargetColumnID  *string `json:"target_column_id,omitempty" format:"uuid"`
		TargetParentID  *string `json:"target_parent_id,omitempty" format:"uuid"`
		IncludeChildren *bool   `json:"include_children,omitempty" doc:"Defaults to true"`
	}
}

type moveCardInput struct {
	CardID string `path:"cardID" format:"uuid"`
	Body   struct {
		ColumnID *string `json:"column_id,omitempty" format:"uuid"`
		ParentID *string `json:"parent_id,omitempty" format:"uuid"`
		BeforeID *string `json:"before_id,omitempty" format:"uuid"`
		AfterID  *string `json:"after_id,omitempty" format:"uuid"`
	}
}

type searchCardsInput struct {
	BoardID    string `path:"boardID" format:"uuid"`
	ColumnID   string `query:"column_id"`
	ParentID   string `query:"parent_id"`
	AssigneeID string `query:"assignee_id"`
	TagID      string `query:"tag_id"`
	Query      string `query:"q"`
	Done       string `query:"done" doc:"true or false"`
	Due        string `query:"due" doc:"overdue, today, week or none"`
	TZ         string `query:"tz" doc:"IANA timezone for due=today"`
	Limit      int    `query:"limit" minimum:"0" maximum:"500"`
	Offset     int    `query:"offset" minimum:"0"`
}

type meCardsInput struct {
	Query  string `query:"q"`
	Done   string `query:"done"`
	Due    string `query:"due"`
	TZ     string `query:"tz"`
	Limit  int    `query:"limit" minimum:"0" maximum:"500"`
	Offset int    `query:"offset" minimum:"0"`
}

type snapshotInput struct {
	BoardID  string `path:"boardID" format:"uuid"`
	MaxCards int    `query:"max_cards" minimum:"0" maximum:"5000"`
}

type snapshotOutput struct {
	Body snapshotDTO
}

func registerCardRoutes(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID:   "cards-create",
		Method:        http.MethodPost,
		Path:          "/v1/boards/{boardID}/cards",
		Summary:       "Create a card or sub-card",
		Description:   "Provide exactly one of column_id (top-level card) or parent_id (sub-card). Sub-cards inherit the parent's column. blocked_by_card_id must reference a card on the same board.",
		Tags:          []string{"Cards"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *createCardInput) (*cardOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}
		columnID, err := parseOptionalUUID(in.Body.ColumnID)
		if err != nil {
			return nil, err
		}
		parentID, err := parseOptionalUUID(in.Body.ParentID)
		if err != nil {
			return nil, err
		}
		assigneeID, err := parseOptionalUUID(in.Body.AssigneeID)
		if err != nil {
			return nil, err
		}
		blockedByCardID, err := parseOptionalUUID(in.Body.BlockedByCardID)
		if err != nil {
			return nil, err
		}
		tagIDs, err := parseUUIDList(in.Body.TagIDs)
		if err != nil {
			return nil, err
		}

		view, err := deps.Content.CreateCard(ctx, identity, boardID, app.CreateCardCommand{
			ColumnID:        columnID,
			ParentID:        parentID,
			Title:           in.Body.Title,
			Description:     in.Body.Description,
			StartAt:         in.Body.StartAt,
			DueAt:           in.Body.DueAt,
			Estimate:        in.Body.Estimate,
			BlockedByCardID: blockedByCardID,
			AssigneeID:      assigneeID,
			TagIDs:          tagIDs,
		})
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &cardOutput{Body: newCardViewDTO(&view)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "cards-get",
		Method:      http.MethodGet,
		Path:        "/v1/cards/{cardID}",
		Summary:     "Get a card",
		Description: "Returns the card, its direct children, checklist, comments, and tags.",
		Tags:        []string{"Cards"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *cardPathInput) (*cardOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		cardID, err := parseUUID(in.CardID)
		if err != nil {
			return nil, err
		}

		view, err := deps.Content.GetCard(ctx, identity, cardID)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &cardOutput{Body: newCardViewDTO(&view)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "cards-update",
		Method:      http.MethodPatch,
		Path:        "/v1/cards/{cardID}",
		Summary:     "Update a card",
		Description: "Partial update. Use clear_start_at / clear_due_at / clear_estimate / clear_blocked_by / clear_assignee to remove values.",
		Tags:        []string{"Cards"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *updateCardInput) (*cardOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		cardID, err := parseUUID(in.CardID)
		if err != nil {
			return nil, err
		}
		assigneeID, err := parseOptionalUUID(in.Body.AssigneeID)
		if err != nil {
			return nil, err
		}
		blockedByCardID, err := parseOptionalUUID(in.Body.BlockedByCardID)
		if err != nil {
			return nil, err
		}

		card, err := deps.Content.UpdateCard(ctx, identity, cardID, app.UpdateCardCommand{
			Title:           in.Body.Title,
			Description:     in.Body.Description,
			StartAt:         in.Body.StartAt,
			ClearStartAt:    in.Body.ClearStartAt,
			DueAt:           in.Body.DueAt,
			ClearDueAt:      in.Body.ClearDueAt,
			Estimate:        in.Body.Estimate,
			ClearEstimate:   in.Body.ClearEstimate,
			BlockedByCardID: blockedByCardID,
			ClearBlockedBy:  in.Body.ClearBlockedBy,
			AssigneeID:      assigneeID,
			ClearAssignee:   in.Body.ClearAssignee,
			Done:            in.Body.Done,
		})
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &cardOutput{Body: newCardDTO(card)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "cards-clone",
		Method:        http.MethodPost,
		Path:          "/v1/cards/{cardID}/clone",
		Summary:       "Duplicate a card and its sub-cards",
		Description:   "Copies the subtree, checklists, and tags. Use target_board_id with target_column_id/target_parent_id to copy across boards.",
		Tags:          []string{"Cards"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *cloneCardInput) (*cardOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		cardID, err := parseUUID(in.CardID)
		if err != nil {
			return nil, err
		}
		targetBoardID, err := parseOptionalUUID(in.Body.TargetBoardID)
		if err != nil {
			return nil, err
		}
		targetColumnID, err := parseOptionalUUID(in.Body.TargetColumnID)
		if err != nil {
			return nil, err
		}
		targetParentID, err := parseOptionalUUID(in.Body.TargetParentID)
		if err != nil {
			return nil, err
		}
		view, err := deps.Content.CloneCard(ctx, identity, cardID, app.CloneCardCommand{
			TargetBoardID:   targetBoardID,
			TargetColumnID:  targetColumnID,
			TargetParentID:  targetParentID,
			IncludeChildren: in.Body.IncludeChildren,
		})
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &cardOutput{Body: newCardViewDTO(&view)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "cards-move",
		Method:      http.MethodPost,
		Path:        "/v1/cards/{cardID}/move",
		Summary:     "Move a card",
		Description: "Move a card between columns or parents and reorder it among siblings. Use column_id to move to a column (promoting sub-cards), parent_id to nest under another card, or only before_id/after_id to reorder in place. With no before/after, the card is appended.",
		Tags:        []string{"Cards"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *moveCardInput) (*cardOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		cardID, err := parseUUID(in.CardID)
		if err != nil {
			return nil, err
		}
		columnID, err := parseOptionalUUID(in.Body.ColumnID)
		if err != nil {
			return nil, err
		}
		parentID, err := parseOptionalUUID(in.Body.ParentID)
		if err != nil {
			return nil, err
		}
		beforeID, err := parseOptionalUUID(in.Body.BeforeID)
		if err != nil {
			return nil, err
		}
		afterID, err := parseOptionalUUID(in.Body.AfterID)
		if err != nil {
			return nil, err
		}

		card, err := deps.Content.MoveCard(ctx, identity, cardID, app.MoveCardCommand{
			ColumnID: columnID,
			ParentID: parentID,
			BeforeID: beforeID,
			AfterID:  afterID,
		})
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &cardOutput{Body: newCardDTO(card)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "cards-archive",
		Method:      http.MethodPost,
		Path:        "/v1/cards/{cardID}/archive",
		Summary:     "Archive a card",
		Description: "Archives the card and its sub-cards. Archived cards are hidden from normal board views and search.",
		Tags:        []string{"Cards"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *cardPathInput) (*cardOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		cardID, err := parseUUID(in.CardID)
		if err != nil {
			return nil, err
		}
		card, err := deps.Content.ArchiveCard(ctx, identity, cardID)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &cardOutput{Body: newCardDTO(card)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "cards-unarchive",
		Method:      http.MethodPost,
		Path:        "/v1/cards/{cardID}/unarchive",
		Summary:     "Restore an archived card",
		Description: "Restores an archived card and its sub-cards to normal board views.",
		Tags:        []string{"Cards"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *cardPathInput) (*cardOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		cardID, err := parseUUID(in.CardID)
		if err != nil {
			return nil, err
		}
		card, err := deps.Content.UnarchiveCard(ctx, identity, cardID)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &cardOutput{Body: newCardDTO(card)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "cards-delete",
		Method:        http.MethodDelete,
		Path:          "/v1/cards/{cardID}",
		Summary:       "Delete a card",
		Description:   "Deletes the card, its sub-cards, checklist items, comments, and tag links.",
		Tags:          []string{"Cards"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *cardPathInput) (*emptyOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		cardID, err := parseUUID(in.CardID)
		if err != nil {
			return nil, err
		}
		if err := deps.Content.DeleteCard(ctx, identity, cardID); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &emptyOutput{}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "cards-search",
		Method:      http.MethodGet,
		Path:        "/v1/boards/{boardID}/cards",
		Summary:     "Search cards",
		Tags:        []string{"Cards"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *searchCardsInput) (*cardListOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}
		filter, err := cardFilter(
			&boardID, in.ColumnID, in.ParentID, in.AssigneeID, in.TagID,
			in.Query, in.Done, in.Due, in.TZ, in.Limit, in.Offset,
		)
		if err != nil {
			return nil, err
		}

		cards, err := deps.Content.SearchCards(ctx, identity, filter)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		out := &cardListOutput{}
		out.Body.Items = make([]cardDTO, 0, len(cards))
		for _, card := range cards {
			out.Body.Items = append(out.Body.Items, newCardDTO(card))
		}
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "cards-mine",
		Method:      http.MethodGet,
		Path:        "/v1/me/cards",
		Summary:     "Cards assigned to me",
		Tags:        []string{"Cards"},
		Errors:      []int{http.StatusUnauthorized, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *meCardsInput) (*cardListOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		filter, err := cardFilter(
			nil, "", "", "", "",
			in.Query, in.Done, in.Due, in.TZ, in.Limit, in.Offset,
		)
		if err != nil {
			return nil, err
		}
		assignee := identity.UserID
		filter.AssigneeID = &assignee

		cards, err := deps.Content.SearchCards(ctx, identity, filter)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		out := &cardListOutput{}
		out.Body.Items = make([]cardDTO, 0, len(cards))
		for _, card := range cards {
			out.Body.Items = append(out.Body.Items, newCardDTO(card))
		}
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "boards-snapshot",
		Method:      http.MethodGet,
		Path:        "/v1/boards/{boardID}/snapshot",
		Summary:     "Get a board snapshot",
		Description: "Returns the board, members, columns, card tree, checklists, and tags in one response.",
		Tags:        []string{"Boards"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *snapshotInput) (*snapshotOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}

		snapshot, err := deps.Content.Snapshot(ctx, identity, boardID, in.MaxCards)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &snapshotOutput{Body: newSnapshotDTO(snapshot)}, nil
	})
}

func cardFilter(
	boardID *uuid.UUID,
	columnID, parentID, assigneeID, tagID, query string,
	done string,
	due, tz string,
	limit, offset int,
) (app.CardFilter, error) {
	var doneFilter *bool
	switch done {
	case "":
	case "true":
		value := true
		doneFilter = &value
	case "false":
		value := false
		doneFilter = &value
	default:
		return app.CardFilter{}, huma.Error422UnprocessableEntity("done must be true or false")
	}

	column, err := parseQueryUUID(columnID)
	if err != nil {
		return app.CardFilter{}, err
	}
	parent, err := parseQueryUUID(parentID)
	if err != nil {
		return app.CardFilter{}, err
	}
	assignee, err := parseQueryUUID(assigneeID)
	if err != nil {
		return app.CardFilter{}, err
	}
	tag, err := parseQueryUUID(tagID)
	if err != nil {
		return app.CardFilter{}, err
	}

	return app.CardFilter{
		BoardID:    boardID,
		ColumnID:   column,
		ParentID:   parent,
		AssigneeID: assignee,
		TagID:      tag,
		Query:      strings.TrimSpace(query),
		Done:       doneFilter,
		Due:        strings.TrimSpace(due),
		TZ:         strings.TrimSpace(tz),
		Limit:      limit,
		Offset:     offset,
	}, nil
}

type setCardAssigneesInput struct {
	CardID string `path:"cardID" format:"uuid"`
	Body   struct {
		UserIDs []string `json:"user_ids"`
	}
}

func registerCardAssigneeRoute(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID: "cards-assignees-set",
		Method:      http.MethodPut,
		Path:        "/v1/cards/{cardID}/assignees",
		Summary:     "Set card assignees",
		Description: "Replaces the card's assignees with the provided board members. An empty list clears assignees.",
		Tags:        []string{"Cards"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *setCardAssigneesInput) (*cardOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		cardID, err := parseUUID(in.CardID)
		if err != nil {
			return nil, err
		}
		userIDs, err := parseUUIDList(in.Body.UserIDs)
		if err != nil {
			return nil, err
		}
		view, err := deps.Content.SetCardAssignees(ctx, identity, cardID, userIDs)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &cardOutput{Body: newCardViewDTO(&view)}, nil
	})
}

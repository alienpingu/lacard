package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/alienpingu/lacard/internal/app"
	"github.com/alienpingu/lacard/internal/domain"
)

// cardColumns returns the shared card projection. The alias must match the
// cards table alias in the surrounding query.
func cardColumns(alias string) string {
	return fmt.Sprintf(`
	%[1]s.id, %[1]s.board_id, %[1]s.column_id, %[1]s.parent_id, %[1]s.title, %[1]s.description,
	%[1]s.position, %[1]s.start_at, %[1]s.due_at, %[1]s.estimate, %[1]s.blocked_by_card_id,
	%[1]s.done, %[1]s.assignee_id, %[1]s.created_by, %[1]s.archived_at, %[1]s.created_at, %[1]s.updated_at,
	(%[1]s.blocked_by_card_id IS NOT NULL AND NOT %[1]s.done AND EXISTS (
		SELECT 1 FROM cards blocker
		WHERE blocker.id = %[1]s.blocked_by_card_id AND blocker.done = false AND blocker.archived_at IS NULL
	)) AS blocked
`, alias)
}

func scanCard(row pgx.Row) (domain.Card, error) {
	var card domain.Card
	err := row.Scan(
		&card.ID, &card.BoardID, &card.ColumnID, &card.ParentID, &card.Title, &card.Description,
		&card.Position, &card.StartAt, &card.DueAt, &card.Estimate, &card.BlockedByCardID,
		&card.Done, &card.AssigneeID, &card.CreatedBy, &card.ArchivedAt, &card.CreatedAt, &card.UpdatedAt,
		&card.Blocked,
	)
	if err != nil {
		return domain.Card{}, err
	}
	return card, nil
}

func scanCardRow(rows pgx.Rows) (domain.Card, error) {
	var card domain.Card
	err := rows.Scan(
		&card.ID, &card.BoardID, &card.ColumnID, &card.ParentID, &card.Title, &card.Description,
		&card.Position, &card.StartAt, &card.DueAt, &card.Estimate, &card.BlockedByCardID,
		&card.Done, &card.AssigneeID, &card.CreatedBy, &card.ArchivedAt, &card.CreatedAt, &card.UpdatedAt,
		&card.Blocked,
	)
	if err != nil {
		return domain.Card{}, err
	}
	return card, nil
}

// CreateCard inserts a card.
func (s *Store) CreateCard(ctx context.Context, card domain.Card) error {
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO cards (id, board_id, column_id, parent_id, title, description, position,
		                   start_at, due_at, estimate, blocked_by_card_id, done, assignee_id,
		                   created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
	`, card.ID, card.BoardID, card.ColumnID, card.ParentID, card.Title, card.Description,
		card.Position, card.StartAt, card.DueAt, card.Estimate, card.BlockedByCardID,
		card.Done, card.AssigneeID, card.CreatedBy, card.CreatedAt, card.UpdatedAt)
	return writeError(err)
}

// CardByID loads one card.
func (s *Store) CardByID(ctx context.Context, id uuid.UUID) (domain.Card, error) {
	card, err := scanCard(s.q(ctx).QueryRow(ctx, `
		SELECT `+cardColumns("cards")+` FROM cards WHERE id = $1
	`, id))
	if err != nil {
		return domain.Card{}, readError(err)
	}
	return card, nil
}

// LockCard loads a card with a row lock.
func (s *Store) LockCard(ctx context.Context, id uuid.UUID) (domain.Card, error) {
	card, err := scanCard(s.q(ctx).QueryRow(ctx, `
		SELECT `+cardColumns("cards")+` FROM cards WHERE id = $1 FOR UPDATE
	`, id))
	if err != nil {
		return domain.Card{}, readError(err)
	}
	return card, nil
}

// CardsByBoard loads a board's cards. A limit of 0 means no limit.
func (s *Store) CardsByBoard(ctx context.Context, boardID uuid.UUID, limit int) ([]domain.Card, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT `+cardColumns("cards")+`
		FROM cards
		WHERE board_id = $1 AND archived_at IS NULL
		ORDER BY position, id
		LIMIT NULLIF($2, 0)
	`, boardID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cards []domain.Card
	for rows.Next() {
		card, err := scanCardRow(rows)
		if err != nil {
			return nil, err
		}
		cards = append(cards, card)
	}
	return cards, rows.Err()
}

// ArchivedCardsByBoard loads a board's archived cards.
func (s *Store) ArchivedCardsByBoard(ctx context.Context, boardID uuid.UUID) ([]domain.Card, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT `+cardColumns("cards")+`
		FROM cards
		WHERE board_id = $1 AND archived_at IS NOT NULL
		ORDER BY archived_at DESC, position, id
	`, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cards []domain.Card
	for rows.Next() {
		card, err := scanCardRow(rows)
		if err != nil {
			return nil, err
		}
		cards = append(cards, card)
	}
	return cards, rows.Err()
}

// ArchiveCard archives a card and its descendant subtree.
func (s *Store) ArchiveCard(ctx context.Context, id uuid.UUID, at time.Time) error {
	_, err := s.q(ctx).Exec(ctx, `
		WITH RECURSIVE subtree AS (
			SELECT id FROM cards WHERE id = $1
			UNION ALL
			SELECT c.id FROM cards c JOIN subtree s ON c.parent_id = s.id
		)
		UPDATE cards
		SET archived_at = $2, updated_at = $2
		WHERE id IN (SELECT id FROM subtree)
	`, id, at)
	return writeError(err)
}

// UnarchiveCard restores a card and its descendant subtree.
func (s *Store) UnarchiveCard(ctx context.Context, id uuid.UUID, at time.Time) error {
	_, err := s.q(ctx).Exec(ctx, `
		WITH RECURSIVE subtree AS (
			SELECT id FROM cards WHERE id = $1
			UNION ALL
			SELECT c.id FROM cards c JOIN subtree s ON c.parent_id = s.id
		)
		UPDATE cards
		SET archived_at = NULL, updated_at = $2
		WHERE id IN (SELECT id FROM subtree)
	`, id, at)
	return writeError(err)
}

// CountCards counts active cards in a board.

func (s *Store) CountCards(ctx context.Context, boardID uuid.UUID) (int, error) {
	var count int
	err := s.q(ctx).QueryRow(ctx, `SELECT count(*) FROM cards WHERE board_id = $1 AND archived_at IS NULL`, boardID).Scan(&count)
	return count, err
}

// ChildCards returns a card's direct children in order.
func (s *Store) ChildCards(ctx context.Context, parentID uuid.UUID) ([]domain.Card, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT `+cardColumns("cards")+`
		FROM cards
		WHERE parent_id = $1 AND archived_at IS NULL
		ORDER BY position, id
	`, parentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cards []domain.Card
	for rows.Next() {
		card, err := scanCardRow(rows)
		if err != nil {
			return nil, err
		}
		cards = append(cards, card)
	}
	return cards, rows.Err()
}

// SearchCards returns cards from boards the user belongs to.
func (s *Store) SearchCards(ctx context.Context, userID uuid.UUID, filter app.CardFilter) ([]domain.Card, error) {
	var query *string
	if filter.Query != "" {
		query = &filter.Query
	}

	overdueAt := filter.OverdueAt
	if overdueAt.IsZero() {
		overdueAt = time.Now().UTC()
	}

	rows, err := s.q(ctx).Query(ctx, `
		SELECT `+cardColumns("c")+`
		FROM cards c
		WHERE (
		    EXISTS (SELECT 1 FROM board_members bm WHERE bm.board_id = c.board_id AND bm.user_id = $1)
		    OR EXISTS (
		        SELECT 1 FROM boards b JOIN space_members sm ON sm.space_id = b.space_id
		        WHERE b.id = c.board_id AND sm.user_id = $1
		    )
		  )
		  AND c.archived_at IS NULL
		  AND ($2::uuid IS NULL OR c.board_id = $2)
		  AND ($3::uuid IS NULL OR c.column_id = $3)
		  AND ($4::uuid IS NULL OR c.parent_id = $4)
		  AND ($5::uuid IS NULL OR c.assignee_id = $5 OR EXISTS (
		      SELECT 1 FROM card_assignees ca WHERE ca.card_id = c.id AND ca.user_id = $5
		  ))
		  AND ($6::uuid IS NULL OR EXISTS (
		      SELECT 1 FROM card_tags ct WHERE ct.card_id = c.id AND ct.tag_id = $6
		  ))
		  AND ($7::text IS NULL OR c.title ILIKE '%' || $7 || '%' OR c.description ILIKE '%' || $7 || '%')
		  AND ($8::boolean IS NULL OR c.done = $8)
		  AND (NOT $9::boolean OR (c.due_at IS NOT NULL AND c.due_at < $10 AND c.done = false))
		  AND (NOT $11::boolean OR c.due_at IS NULL)
		  AND ($12::timestamptz IS NULL OR c.due_at >= $12)
		  AND ($13::timestamptz IS NULL OR c.due_at < $13)
		ORDER BY c.parent_id NULLS FIRST, c.position, c.id
		LIMIT $14 OFFSET $15
	`, userID, filter.BoardID, filter.ColumnID, filter.ParentID, filter.AssigneeID, filter.TagID,
		query, filter.Done, filter.Overdue, overdueAt, filter.NoDue,
		filter.DueFrom, filter.DueTo, filter.Limit, filter.Offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cards []domain.Card
	for rows.Next() {
		card, err := scanCardRow(rows)
		if err != nil {
			return nil, err
		}
		cards = append(cards, card)
	}
	return cards, rows.Err()
}

// UpdateCard updates editable fields and returns the stored row.
func (s *Store) UpdateCard(ctx context.Context, card domain.Card) (domain.Card, error) {
	updated, err := scanCard(s.q(ctx).QueryRow(ctx, `
		UPDATE cards
		SET title = $2, description = $3, start_at = $4, due_at = $5, estimate = $6,
		    blocked_by_card_id = $7, done = $8, assignee_id = $9, updated_at = $10
		WHERE id = $1
		RETURNING `+cardColumns("cards")+`
	`, card.ID, card.Title, card.Description, card.StartAt, card.DueAt, card.Estimate,
		card.BlockedByCardID, card.Done, card.AssigneeID, card.UpdatedAt))
	if err != nil {
		return domain.Card{}, readError(err)
	}
	return updated, nil
}

// MoveCard updates a card's container and position.
func (s *Store) MoveCard(ctx context.Context, id uuid.UUID, columnID, parentID *uuid.UUID, position int64, updatedAt time.Time) error {
	tag, err := s.q(ctx).Exec(ctx, `
		UPDATE cards
		SET column_id = $2, parent_id = $3, position = $4, updated_at = $5
		WHERE id = $1
	`, id, columnID, parentID, position, updatedAt)
	if err != nil {
		return writeError(err)
	}
	return requireAffected(tag)
}

// DeleteCard removes a card and its subtree via cascades.
func (s *Store) DeleteCard(ctx context.Context, id uuid.UUID) error {
	tag, err := s.q(ctx).Exec(ctx, `DELETE FROM cards WHERE id = $1`, id)
	if err != nil {
		return writeError(err)
	}
	return requireAffected(tag)
}

// CardPositions returns siblings in one container ordered by position.
func (s *Store) CardPositions(ctx context.Context, columnID, parentID *uuid.UUID, excludeID uuid.UUID) ([]app.Positioned, error) {
	var (
		rows pgx.Rows
		err  error
	)
	switch {
	case columnID != nil:
		rows, err = s.q(ctx).Query(ctx, `
			SELECT id, position FROM cards
			WHERE column_id = $1 AND id <> $2 AND archived_at IS NULL
			ORDER BY position, id
		`, *columnID, excludeID)
	case parentID != nil:
		rows, err = s.q(ctx).Query(ctx, `
			SELECT id, position FROM cards
			WHERE parent_id = $1 AND id <> $2 AND archived_at IS NULL
			ORDER BY position, id
		`, *parentID, excludeID)
	default:
		return nil, fmt.Errorf("card positions: a column or parent is required")
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var siblings []app.Positioned
	for rows.Next() {
		var sibling app.Positioned
		if err := rows.Scan(&sibling.ID, &sibling.Position); err != nil {
			return nil, err
		}
		siblings = append(siblings, sibling)
	}
	return siblings, rows.Err()
}

// UpdateCardPositions applies a rebalance batch.
func (s *Store) UpdateCardPositions(ctx context.Context, updates []app.PositionUpdate, updatedAt time.Time) error {
	for _, update := range updates {
		if _, err := s.q(ctx).Exec(ctx, `
			UPDATE cards SET position = $2, updated_at = $3 WHERE id = $1
		`, update.ID, update.Position, updatedAt); err != nil {
			return writeError(err)
		}
	}
	return nil
}

// MaxCardPosition returns the last position in a container, or 0.
func (s *Store) MaxCardPosition(ctx context.Context, columnID, parentID *uuid.UUID) (int64, error) {
	var position int64
	var err error
	switch {
	case columnID != nil:
		err = s.q(ctx).QueryRow(ctx, `
			SELECT COALESCE(MAX(position), 0) FROM cards WHERE column_id = $1 AND archived_at IS NULL
		`, *columnID).Scan(&position)
	case parentID != nil:
		err = s.q(ctx).QueryRow(ctx, `
			SELECT COALESCE(MAX(position), 0) FROM cards WHERE parent_id = $1 AND archived_at IS NULL
		`, *parentID).Scan(&position)
	default:
		return 0, fmt.Errorf("max card position: a column or parent is required")
	}
	return position, err
}

// CardDepth returns 1 for a top-level card, 2 for its child, and so on.
func (s *Store) CardDepth(ctx context.Context, id uuid.UUID) (int, error) {
	var depth int
	err := s.q(ctx).QueryRow(ctx, `
		WITH RECURSIVE chain AS (
			SELECT id, parent_id, 1 AS depth FROM cards WHERE id = $1
			UNION ALL
			SELECT c.id, c.parent_id, chain.depth + 1
			FROM cards c
			JOIN chain ON c.id = chain.parent_id
		)
		SELECT depth FROM chain ORDER BY depth DESC LIMIT 1
	`, id).Scan(&depth)
	if err != nil {
		return 0, readError(err)
	}
	return depth, nil
}

// CardDescendantSummary returns the summed estimate and count of all cards
// below a card in the tree.
func (s *Store) CardDescendantSummary(ctx context.Context, id uuid.UUID) (float64, int, error) {
	var (
		estimate float64
		count    int
	)
	err := s.q(ctx).QueryRow(ctx, `
		WITH RECURSIVE subtree AS (
			SELECT id, estimate FROM cards WHERE parent_id = $1 AND archived_at IS NULL
			UNION ALL
			SELECT c.id, c.estimate
			FROM cards c
			JOIN subtree s ON c.parent_id = s.id
			WHERE c.archived_at IS NULL
		)
		SELECT COALESCE(sum(estimate), 0)::double precision, count(*) FROM subtree
	`, id).Scan(&estimate, &count)
	if err != nil {
		return 0, 0, err
	}
	return estimate, count, nil
}

// BlockingChainContains reports whether targetID appears in the chain of cards
// that startID is blocked by. It is used to reject blocking cycles.
func (s *Store) BlockingChainContains(ctx context.Context, startID, targetID uuid.UUID) (bool, error) {
	var found bool
	err := s.q(ctx).QueryRow(ctx, `
		WITH RECURSIVE chain AS (
			SELECT id, blocked_by_card_id, 1 AS depth FROM cards WHERE id = $1
			UNION ALL
			SELECT c.id, c.blocked_by_card_id, chain.depth + 1
			FROM cards c
			JOIN chain ON c.id = chain.blocked_by_card_id
			WHERE chain.depth < 1000
		)
		SELECT EXISTS (SELECT 1 FROM chain WHERE id = $2)
	`, startID, targetID).Scan(&found)
	return found, err
}

// CardsBlockedBy returns cards that point at blockerID as their blocker.
func (s *Store) CardsBlockedBy(ctx context.Context, blockerID uuid.UUID) ([]domain.Card, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT `+cardColumns("cards")+`
		FROM cards
		WHERE blocked_by_card_id = $1 AND archived_at IS NULL
		ORDER BY position, id
	`, blockerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cards []domain.Card
	for rows.Next() {
		card, err := scanCardRow(rows)
		if err != nil {
			return nil, err
		}
		cards = append(cards, card)
	}
	return cards, rows.Err()
}

// CardAssigneeIDs returns the ordered assignees for one card.
func (s *Store) CardAssigneeIDs(ctx context.Context, cardID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT user_id FROM card_assignees WHERE card_id = $1 ORDER BY created_at, user_id
	`, cardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// CardAssigneeIDsByBoard maps each card id to its ordered assignees.
func (s *Store) CardAssigneeIDsByBoard(ctx context.Context, boardID uuid.UUID) (map[uuid.UUID][]uuid.UUID, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT ca.card_id, ca.user_id
		FROM card_assignees ca
		JOIN cards c ON c.id = ca.card_id
		WHERE c.board_id = $1
		ORDER BY ca.card_id, ca.created_at, ca.user_id
	`, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make(map[uuid.UUID][]uuid.UUID)
	for rows.Next() {
		var cardID, userID uuid.UUID
		if err := rows.Scan(&cardID, &userID); err != nil {
			return nil, err
		}
		result[cardID] = append(result[cardID], userID)
	}
	return result, rows.Err()
}

// ReplaceCardAssignees replaces all assignees for a card.
func (s *Store) ReplaceCardAssignees(ctx context.Context, cardID uuid.UUID, userIDs []uuid.UUID, at time.Time) error {
	if _, err := s.q(ctx).Exec(ctx, `DELETE FROM card_assignees WHERE card_id = $1`, cardID); err != nil {
		return writeError(err)
	}
	for _, userID := range userIDs {
		if _, err := s.q(ctx).Exec(ctx, `
			INSERT INTO card_assignees (card_id, user_id, created_at) VALUES ($1, $2, $3)
			ON CONFLICT (card_id, user_id) DO NOTHING
		`, cardID, userID, at); err != nil {
			return writeError(err)
		}
	}
	return nil
}

package app

import (
	"context"
	"sort"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

type cloneStore struct {
	BoardRepository
	ColumnRepository
	CardRepository
	ChecklistRepository
	CommentRepository
	TagRepository
	CardTagRepository
	boardID  uuid.UUID
	role     domain.Role
	columns  map[uuid.UUID]domain.Column
	cards    map[uuid.UUID]domain.Card
	check    map[uuid.UUID][]domain.ChecklistItem
	tags     map[uuid.UUID][]uuid.UUID
	boardTag []domain.Tag
}

func (s *cloneStore) BoardByID(context.Context, uuid.UUID) (domain.Board, error) {
	return domain.Board{ID: s.boardID}, nil
}

func (s *cloneStore) Role(context.Context, uuid.UUID, uuid.UUID) (domain.Role, error) {
	return s.role, nil
}

func (s *cloneStore) BumpVersion(context.Context, uuid.UUID, time.Time) error { return nil }

func (s *cloneStore) ColumnByID(_ context.Context, id uuid.UUID) (domain.Column, error) {
	column, ok := s.columns[id]
	if !ok {
		return domain.Column{}, domain.ErrNotFound
	}
	return column, nil
}

func (s *cloneStore) LockColumn(context.Context, uuid.UUID) (domain.Column, error) {
	return domain.Column{BoardID: s.boardID}, nil
}

func (s *cloneStore) CardByID(_ context.Context, id uuid.UUID) (domain.Card, error) {
	card, ok := s.cards[id]
	if !ok {
		return domain.Card{}, domain.ErrNotFound
	}
	return card, nil
}

func (s *cloneStore) LockCard(context.Context, uuid.UUID) (domain.Card, error) {
	return domain.Card{}, nil
}

func (s *cloneStore) ChildCards(_ context.Context, parentID uuid.UUID) ([]domain.Card, error) {
	var cards []domain.Card
	for _, card := range s.cards {
		if card.ParentID != nil && *card.ParentID == parentID {
			cards = append(cards, card)
		}
	}
	sort.Slice(cards, func(i, j int) bool { return cards[i].Position < cards[j].Position })
	return cards, nil
}

func (s *cloneStore) CardPositions(_ context.Context, columnID, parentID *uuid.UUID, exclude uuid.UUID) ([]Positioned, error) {
	var result []Positioned
	for _, card := range s.cards {
		if card.ID == exclude {
			continue
		}
		if columnID != nil && (card.ColumnID == nil || *card.ColumnID != *columnID) {
			continue
		}
		if parentID != nil && (card.ParentID == nil || *card.ParentID != *parentID) {
			continue
		}
		result = append(result, Positioned{ID: card.ID, Position: card.Position})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Position < result[j].Position })
	return result, nil
}

func (s *cloneStore) MaxCardPosition(_ context.Context, columnID, parentID *uuid.UUID) (int64, error) {
	var max int64
	for _, card := range s.cards {
		if columnID != nil && card.ColumnID != nil && *card.ColumnID == *columnID && card.Position > max {
			max = card.Position
		}
		if parentID != nil && card.ParentID != nil && *card.ParentID == *parentID && card.Position > max {
			max = card.Position
		}
	}
	return max, nil
}

func (s *cloneStore) CreateCard(_ context.Context, card domain.Card) error {
	s.cards[card.ID] = card
	return nil
}

func (s *cloneStore) UpdateCard(_ context.Context, card domain.Card) (domain.Card, error) {
	s.cards[card.ID] = card
	return card, nil
}

func (s *cloneStore) UpdateCardPositions(_ context.Context, updates []PositionUpdate, _ time.Time) error {
	for _, update := range updates {
		card := s.cards[update.ID]
		card.Position = update.Position
		s.cards[card.ID] = card
	}
	return nil
}

func (s *cloneStore) CardDepth(_ context.Context, id uuid.UUID) (int, error) {
	depth := 0
	current := id
	for {
		card, ok := s.cards[current]
		if !ok {
			return 0, domain.ErrNotFound
		}
		depth++
		if card.ParentID == nil {
			return depth, nil
		}
		current = *card.ParentID
	}
}

func (s *cloneStore) CardsBlockedBy(context.Context, uuid.UUID) ([]domain.Card, error) {
	return nil, nil
}

func (s *cloneStore) CardDescendantSummary(_ context.Context, id uuid.UUID) (float64, int, error) {
	count := 0
	var estimate float64
	for _, card := range s.cards {
		if card.ParentID != nil && *card.ParentID == id {
			count++
			if card.Estimate != nil {
				estimate += *card.Estimate
			}
		}
	}
	return estimate, count, nil
}

func (s *cloneStore) ChecklistByCard(_ context.Context, cardID uuid.UUID) ([]domain.ChecklistItem, error) {
	return s.check[cardID], nil
}

func (s *cloneStore) CreateChecklistItem(_ context.Context, item domain.ChecklistItem) error {
	s.check[item.CardID] = append(s.check[item.CardID], item)
	return nil
}

func (s *cloneStore) CommentsByCard(context.Context, uuid.UUID) ([]domain.Comment, error) {
	return nil, nil
}

func (s *cloneStore) CardTagIDs(_ context.Context, cardID uuid.UUID) ([]uuid.UUID, error) {
	return s.tags[cardID], nil
}

func (s *cloneStore) ReplaceCardTags(_ context.Context, _, cardID uuid.UUID, tagIDs []uuid.UUID) error {
	s.tags[cardID] = tagIDs
	return nil
}

func (s *cloneStore) TagsByBoard(context.Context, uuid.UUID) ([]domain.Tag, error) {
	return s.boardTag, nil
}

type cloneTx struct{}

func (cloneTx) WithinTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }

type cloneIDs struct{}

func (cloneIDs) New() (uuid.UUID, error) { return uuid.New(), nil }

type cloneClock time.Time

func (c cloneClock) Now() time.Time { return time.Time(c) }

func newCloneFixture(t *testing.T) (*ContentService, *cloneStore, uuid.UUID, uuid.UUID) {
	t.Helper()
	boardID := uuid.New()
	ownerID := uuid.New()
	column1 := domain.Column{ID: uuid.New(), BoardID: boardID, Title: "Todo"}
	column2 := domain.Column{ID: uuid.New(), BoardID: boardID, Title: "Done"}
	tag := domain.Tag{ID: uuid.New(), BoardID: boardID, Name: "bug", Color: "#ff5630"}
	parent := domain.Card{ID: uuid.New(), BoardID: boardID, ColumnID: &column1.ID, Title: "Parent", Position: 1024, CreatedBy: ownerID}
	child := domain.Card{ID: uuid.New(), BoardID: boardID, ParentID: &parent.ID, Title: "Child", Position: 1024, CreatedBy: ownerID, Estimate: ptrFloat(2)}
	store := &cloneStore{
		boardID: boardID,
		role:    domain.RoleOwner,
		columns: map[uuid.UUID]domain.Column{column1.ID: column1, column2.ID: column2},
		cards:   map[uuid.UUID]domain.Card{parent.ID: parent, child.ID: child},
		check:   map[uuid.UUID][]domain.ChecklistItem{child.ID: {{ID: uuid.New(), CardID: child.ID, Text: "step", Position: 1024}}},
		tags:    map[uuid.UUID][]uuid.UUID{child.ID: {tag.ID}},
	}
	service, err := NewContentService(ContentServiceConfig{
		Boards: store, Columns: store, Cards: store, Checklists: store, Comments: store,
		Tags: store, CardTags: store, Tx: cloneTx{}, IDs: cloneIDs{},
		Clock:     cloneClock(time.Unix(1_800_000_000, 0)),
		Templates: cloneTemplates{},
	})
	if err != nil {
		t.Fatalf("new content service: %v", err)
	}
	return service, store, parent.ID, column2.ID
}

func ptrFloat(value float64) *float64 { return &value }

func TestCloneCardSubtree(t *testing.T) {
	service, store, parentID, column2ID := newCloneFixture(t)
	actor := Identity{UserID: uuid.New(), Kind: domain.AuthKindSession}
	include := true
	view, err := service.CloneCard(context.Background(), actor, parentID, CloneCardCommand{
		TargetColumnID:  &column2ID,
		IncludeChildren: &include,
	})
	if err != nil {
		t.Fatalf("clone: %v", err)
	}
	if view.Card.Title != "Parent (copia)" {
		t.Fatalf("title = %q", view.Card.Title)
	}
	if view.Card.ID == parentID || view.Card.ColumnID == nil || *view.Card.ColumnID != column2ID {
		t.Fatalf("root = %#v", view.Card)
	}
	if len(view.Children) != 1 || view.Children[0].Card.Title != "Child" {
		t.Fatalf("children = %#v", view.Children)
	}
	if len(store.cards) != 4 {
		t.Fatalf("cards = %d, want 4", len(store.cards))
	}
	var clonedChild domain.Card
	for _, card := range store.cards {
		if card.ParentID != nil && *card.ParentID == view.Card.ID {
			clonedChild = card
		}
	}
	if len(store.check[clonedChild.ID]) != 1 {
		t.Fatalf("checklist not copied: %#v", store.check[clonedChild.ID])
	}
	if len(store.tags[clonedChild.ID]) != 1 {
		t.Fatalf("tags not copied: %#v", store.tags[clonedChild.ID])
	}
}

func TestCloneCardWithoutChildren(t *testing.T) {
	service, store, parentID, _ := newCloneFixture(t)
	actor := Identity{UserID: uuid.New(), Kind: domain.AuthKindSession}
	include := false
	view, err := service.CloneCard(context.Background(), actor, parentID, CloneCardCommand{IncludeChildren: &include})
	if err != nil {
		t.Fatalf("clone: %v", err)
	}
	if len(view.Children) != 0 || len(store.cards) != 3 {
		t.Fatalf("cards = %d children = %d", len(store.cards), len(view.Children))
	}
}

func TestCloneCardRemapsInternalBlocker(t *testing.T) {
	service, store, parentID, _ := newCloneFixture(t)
	ownerID := uuid.New()
	child := store.cards[parentID]
	_ = child
	// Block the child on the parent.
	parent := store.cards[parentID]
	for id, card := range store.cards {
		if card.ParentID != nil && *card.ParentID == parentID {
			card.BlockedByCardID = &parentID
			card.CreatedBy = ownerID
			store.cards[id] = card
		}
	}
	actor := Identity{UserID: ownerID, Kind: domain.AuthKindSession}
	view, err := service.CloneCard(context.Background(), actor, parentID, CloneCardCommand{})
	if err != nil {
		t.Fatalf("clone: %v", err)
	}
	if len(view.Children) != 1 || view.Children[0].Card.BlockedByCardID == nil {
		t.Fatalf("blocker not remapped: %#v", view.Children)
	}
	if *view.Children[0].Card.BlockedByCardID != view.Card.ID {
		t.Fatalf("blocked_by = %s, want cloned parent %s", *view.Children[0].Card.BlockedByCardID, view.Card.ID)
	}
	_ = parent
}

func (s *cloneStore) CardAssigneeIDs(context.Context, uuid.UUID) ([]uuid.UUID, error) {
	return nil, nil
}

func (s *cloneStore) CardAssigneeIDsByBoard(context.Context, uuid.UUID) (map[uuid.UUID][]uuid.UUID, error) {
	return nil, nil
}

func (s *cloneStore) ReplaceCardAssignees(context.Context, uuid.UUID, []uuid.UUID, time.Time) error {
	return nil
}

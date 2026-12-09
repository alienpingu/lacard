package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

type tagBoards struct {
	BoardRepository
	boardID uuid.UUID
	roles   map[uuid.UUID]domain.Role
}

func (b tagBoards) BoardByID(context.Context, uuid.UUID) (domain.Board, error) {
	return domain.Board{ID: b.boardID}, nil
}

func (tagBoards) BumpVersion(context.Context, uuid.UUID, time.Time) error { return nil }

func (b tagBoards) Role(_ context.Context, _ uuid.UUID, userID uuid.UUID) (domain.Role, error) {
	role, ok := b.roles[userID]
	if !ok {
		return "", domain.ErrNotFound
	}
	return role, nil
}

type tagRepo struct {
	MemberTagRepository
	tags        map[uuid.UUID]domain.MemberTag
	assignments map[uuid.UUID][]uuid.UUID
}

func (r *tagRepo) MemberTagsByBoard(context.Context, uuid.UUID) ([]domain.MemberTag, error) {
	result := make([]domain.MemberTag, 0, len(r.tags))
	for _, tag := range r.tags {
		result = append(result, tag)
	}
	return result, nil
}

func (r *tagRepo) MemberTagByID(_ context.Context, id uuid.UUID) (domain.MemberTag, error) {
	tag, ok := r.tags[id]
	if !ok {
		return domain.MemberTag{}, domain.ErrNotFound
	}
	return tag, nil
}

func (r *tagRepo) CreateMemberTag(_ context.Context, tag domain.MemberTag) error {
	if r.tags == nil {
		r.tags = make(map[uuid.UUID]domain.MemberTag)
	}
	r.tags[tag.ID] = tag
	return nil
}

func (r *tagRepo) UpdateMemberTag(_ context.Context, id uuid.UUID, name, color string) (domain.MemberTag, error) {
	tag := r.tags[id]
	tag.Name = name
	tag.Color = color
	r.tags[id] = tag
	return tag, nil
}

func (r *tagRepo) DeleteMemberTag(_ context.Context, id uuid.UUID) error {
	delete(r.tags, id)
	delete(r.assignments, id)
	return nil
}

func (r *tagRepo) ReplaceMemberTags(_ context.Context, _ uuid.UUID, userID uuid.UUID, tagIDs []uuid.UUID) error {
	if r.assignments == nil {
		r.assignments = make(map[uuid.UUID][]uuid.UUID)
	}
	r.assignments[userID] = tagIDs
	return nil
}

type tagTx struct{}

func (tagTx) WithinTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }

type tagClock time.Time

func (c tagClock) Now() time.Time { return time.Time(c) }

func TestMemberTagsOwnerOnlyAndAssignment(t *testing.T) {
	boardID := uuid.New()
	ownerID := uuid.New()
	memberID := uuid.New()
	repo := &tagRepo{}
	service, err := NewMemberTagService(MemberTagServiceConfig{
		Boards: tagBoards{boardID: boardID, roles: map[uuid.UUID]domain.Role{
			ownerID: domain.RoleOwner, memberID: domain.RoleMember,
		}},
		Tags:  repo,
		Tx:    tagTx{},
		IDs:   uuidGenerator{},
		Clock: tagClock(time.Unix(1_800_000_000, 0)),
	})
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	ctx := context.Background()
	owner := Identity{UserID: ownerID, Kind: domain.AuthKindSession}
	member := Identity{UserID: memberID, Kind: domain.AuthKindSession}

	if _, err := service.Create(ctx, member, boardID, "designer", "#36b37e"); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("member create error = %v", err)
	}
	tag, err := service.Create(ctx, owner, boardID, "designer", "#36b37e")
	if err != nil {
		t.Fatalf("owner create: %v", err)
	}
	if err := service.Assign(ctx, owner, boardID, memberID, []uuid.UUID{tag.ID}); err != nil {
		t.Fatalf("assign: %v", err)
	}
	if got := repo.assignments[memberID]; len(got) != 1 || got[0] != tag.ID {
		t.Fatalf("assignments = %#v", got)
	}
	if err := service.Assign(ctx, owner, boardID, memberID, []uuid.UUID{uuid.New()}); err == nil {
		t.Fatal("unknown tag accepted")
	}
}

func TestExtractMentions(t *testing.T) {
	alice := uuid.New()
	bob := uuid.New()
	text := "hi " + domain.FormatMention("Alice", alice) + " and " + domain.FormatMention("Bob", bob) + " and " + domain.FormatMention("Alice", alice)
	ids := domain.ExtractMentions(text)
	if len(ids) != 2 || ids[0] != alice || ids[1] != bob {
		t.Fatalf("mentions = %v", ids)
	}
	if got := domain.RenderMentions(text); got != "hi @Alice and @Bob and @Alice" {
		t.Fatalf("render = %q", got)
	}
}

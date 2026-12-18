package app

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

type pointsCapRepo struct {
	settings domain.BoardPointsSettings
	saved    []domain.BoardPointsSettings
}

func (r *pointsCapRepo) BoardPointsSettings(context.Context, uuid.UUID) (domain.BoardPointsSettings, error) {
	return r.settings, nil
}
func (r *pointsCapRepo) SaveBoardPointsSettings(_ context.Context, settings domain.BoardPointsSettings) error {
	r.settings = settings
	r.saved = append(r.saved, settings)
	return nil
}
func (r *pointsCapRepo) ColumnPointsCaps(context.Context, uuid.UUID) (map[uuid.UUID]float64, error) {
	return map[uuid.UUID]float64{}, nil
}
func (r *pointsCapRepo) SetColumnPointsCap(context.Context, uuid.UUID, uuid.UUID, *float64, time.Time) error {
	return nil
}

type capClock time.Time

func (c capClock) Now() time.Time { return time.Time(c) }

func TestPointsSettingsRolloverAndUsage(t *testing.T) {
	boardID := uuid.New()
	resetAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	every := 14
	repo := &pointsCapRepo{settings: domain.BoardPointsSettings{
		BoardID:       boardID,
		PointsCapMode: domain.PointsCapModeWarn,
		ResetEvery:    &every,
		ResetUnit:     domain.PointsResetUnitWeek,
		ResetAt:       &resetAt,
	}}
	now := time.Date(2026, 2, 1, 12, 0, 0, 0, time.UTC)
	service := &ContentService{pointsCaps: repo, clock: capClock(now)}
	settings, err := service.pointsSettings(context.Background(), boardID, now)
	if err != nil {
		t.Fatalf("points settings: %v", err)
	}
	if settings.PeriodStartedAt == nil || settings.ResetAt == nil {
		t.Fatalf("reset settings = %+v", settings)
	}
	if !settings.PeriodStartedAt.Before(now) || !settings.ResetAt.After(now) {
		t.Fatalf("period=%v reset=%v now=%v", settings.PeriodStartedAt, settings.ResetAt, now)
	}
	if len(repo.saved) != 1 {
		t.Fatalf("saved = %d", len(repo.saved))
	}

	// Usage counts active non-done cards in non-Done columns, excluding cards
	// created before the current period start.
	oldTime := settings.PeriodStartedAt.Add(-time.Hour)
	newTime := settings.PeriodStartedAt.Add(time.Hour)
	todo := domain.Column{ID: uuid.New(), BoardID: boardID, Title: "Todo"}
	done := domain.Column{ID: uuid.New(), BoardID: boardID, Title: "Done"}
	parentID := uuid.New()
	cards := []domain.Card{
		{ID: parentID, BoardID: boardID, ColumnID: &todo.ID, Estimate: ptr(3.0), CreatedAt: newTime},
		{ID: uuid.New(), BoardID: boardID, ParentID: &parentID, Estimate: ptr(2.0), CreatedAt: newTime},
		{ID: uuid.New(), BoardID: boardID, ColumnID: &todo.ID, Estimate: ptr(4.0), CreatedAt: newTime, Done: true},
		{ID: uuid.New(), BoardID: boardID, ColumnID: &done.ID, Estimate: ptr(5.0), CreatedAt: newTime},
		{ID: uuid.New(), BoardID: boardID, ColumnID: &todo.ID, Estimate: ptr(8.0), CreatedAt: oldTime},
	}
	usage := computeCapUsage([]domain.Column{todo, done}, cards, settings)
	if usage.Board != 5 || usage.Columns[todo.ID] != 5 || usage.Columns[done.ID] != 0 {
		t.Fatalf("usage = %+v", usage)
	}
}

func ptr[T any](value T) *T { return &value }

package httpapi

import (
	"context"
	"errors"
	"testing"

	"github.com/danielgtaylor/huma/v2"
)

func statusOf(t *testing.T, err error) int {
	t.Helper()
	var status huma.StatusError
	if !errors.As(err, &status) {
		t.Fatalf("apiError returned %T, want huma.StatusError", err)
	}
	return status.GetStatus()
}

func TestAPIErrorMapsTransientFailures(t *testing.T) {
	ctx := context.Background()

	if got := statusOf(t, apiError(ctx, nil, context.DeadlineExceeded)); got != 504 {
		t.Fatalf("deadline exceeded: got %d, want 504", got)
	}
	if got := statusOf(t, apiError(ctx, nil, context.Canceled)); got != 499 {
		t.Fatalf("canceled: got %d, want 499", got)
	}
	if got := statusOf(t, apiError(ctx, nil, errors.New("boom"))); got != 500 {
		t.Fatalf("unknown error: got %d, want 500", got)
	}
}

// Package centrifugo publishes realtime events to a Centrifugo server.
package centrifugo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/alienpingu/lacard/internal/app"
)

// Publisher implements app.Publisher using Centrifugo's HTTP API.
type Publisher struct {
	apiURL string
	apiKey string
	client *http.Client
	log    *slog.Logger
}

// NewPublisher creates a best-effort publisher. A failed publish is logged and
// returned; callers intentionally ignore the error because REST can resync.
func NewPublisher(baseURL, apiKey string, log *slog.Logger) *Publisher {
	return &Publisher{
		apiURL: strings.TrimRight(baseURL, "/") + "/api",
		apiKey: apiKey,
		client: &http.Client{Timeout: 2 * time.Second},
		log:    log,
	}
}

// PublishBoard publishes an event to board:<id>.
func (p *Publisher) PublishBoard(ctx context.Context, event app.BoardEvent) error {
	channel := "board:" + event.BoardID.String()
	if err := p.publish(ctx, channel, event); err != nil {
		if p.log != nil {
			p.log.Warn("centrifugo publish failed",
				"channel", channel,
				"type", event.Type,
				"board_version", event.BoardVersion,
				"error", err,
			)
		}
		return err
	}
	return nil
}

// PublishUser publishes an event to user:<id>.
func (p *Publisher) PublishUser(ctx context.Context, event app.UserEvent) error {
	channel := "user:" + event.UserID.String()
	if err := p.publish(ctx, channel, event); err != nil {
		if p.log != nil {
			p.log.Warn("centrifugo publish failed",
				"channel", channel,
				"type", event.Type,
				"error", err,
			)
		}
		return err
	}
	return nil
}

func (p *Publisher) publish(ctx context.Context, channel string, data any) error {
	payload, err := json.Marshal(map[string]any{
		"method": "publish",
		"params": map[string]any{
			"channel": channel,
			"data":    data,
		},
	})
	if err != nil {
		return fmt.Errorf("marshal publish payload: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, p.apiURL, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create publish request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-API-Key", p.apiKey)

	response, err := p.client.Do(request)
	if err != nil {
		return fmt.Errorf("publish request: %w", err)
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
		return fmt.Errorf("publish rejected: %s: %s", response.Status, strings.TrimSpace(string(body)))
	}
	_, _ = io.Copy(io.Discard, response.Body)
	return nil
}

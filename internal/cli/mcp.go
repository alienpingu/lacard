package cli

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"

	"github.com/alienpingu/lacard/internal/adapter/mcp"
)

func newMCPCmd(opts *globalOptions) *cobra.Command {
	var httpAddr string

	cmd := &cobra.Command{
		Use:   "mcp",
		Short: "Run the MCP server over stdio or streamable HTTP",
		Long: "Expose LaCard as a Model Context Protocol server.\n" +
			"Stdio uses the stored CLI credential. HTTP requires an\n" +
			"`Authorization: Bearer <personal access token>` header on every session.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()

			if httpAddr == "" {
				client, err := opts.requireClient()
				if err != nil {
					return err
				}
				return mcp.New(client).Run(ctx, &mcpsdk.StdioTransport{})
			}
			return runMCPHTTP(ctx, cmd, opts, httpAddr)
		},
	}

	cmd.Flags().StringVar(&httpAddr, "http", "", "Serve streamable HTTP on this address, e.g. 127.0.0.1:8090")
	return cmd
}

func runMCPHTTP(ctx context.Context, cmd *cobra.Command, opts *globalOptions, addr string) error {
	log := slog.New(slog.NewTextHandler(cmd.ErrOrStderr(), &slog.HandlerOptions{Level: slog.LevelInfo}))

	handler := newMCPHTTPHandler(opts, log)

	server := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("mcp http server listening", "addr", addr)
		errCh <- server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		log.Info("mcp http server shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			return nil
		}
		return nil
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

func newMCPHTTPHandler(opts *globalOptions, log *slog.Logger) http.Handler {
	return mcpsdk.NewStreamableHTTPHandler(func(r *http.Request) *mcpsdk.Server {
		token := bearerToken(r)
		if token == "" {
			return nil
		}
		client, _, _, err := opts.clientWithToken(token, false)
		if err != nil {
			log.Warn("mcp session rejected", "error", err)
			return nil
		}
		return mcp.New(client)
	}, &mcpsdk.StreamableHTTPOptions{Logger: log})
}

func bearerToken(r *http.Request) string {
	const prefix = "Bearer "
	header := r.Header.Get("Authorization")
	if len(header) > len(prefix) && strings.EqualFold(header[:len(prefix)], prefix) {
		return strings.TrimSpace(header[len(prefix):])
	}
	return ""
}

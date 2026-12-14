package cli

import (
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/alienpingu/lacard/internal/adapter/centrifugo"
	"github.com/alienpingu/lacard/internal/adapter/httpapi"
	"github.com/alienpingu/lacard/internal/adapter/memory"
	oauthadapter "github.com/alienpingu/lacard/internal/adapter/oauth"
	"github.com/alienpingu/lacard/internal/adapter/postgres"
	"github.com/alienpingu/lacard/internal/app"
	"github.com/alienpingu/lacard/internal/platform/buildinfo"
	"github.com/alienpingu/lacard/internal/platform/clock"
	"github.com/alienpingu/lacard/internal/platform/config"
	"github.com/alienpingu/lacard/internal/platform/httpserver"
	"github.com/alienpingu/lacard/internal/platform/id"
	"github.com/alienpingu/lacard/internal/platform/logging"
	"github.com/alienpingu/lacard/internal/platform/password"
	"github.com/alienpingu/lacard/internal/platform/token"
)

func newServeCmd() *cobra.Command {
	var autoMigrate bool

	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Run the HTTP API server",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}

			log, err := logging.New(cfg.LogLevel, cfg.LogFormat)
			if err != nil {
				return err
			}
			slog.SetDefault(log)

			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()

			db, err := postgres.Open(ctx, cfg.DatabaseURL)
			if err != nil {
				return err
			}
			defer db.Close()

			if autoMigrate || cfg.AutoMigrate {
				log.Info("applying database migrations")
				if err := postgres.Migrate(cfg.DatabaseURL, "up"); err != nil {
					return fmt.Errorf("apply migrations: %w", err)
				}
			}

			hasher, err := password.New(password.DefaultParams())
			if err != nil {
				return fmt.Errorf("configure password hasher: %w", err)
			}

			store := postgres.NewStore(db.Pool())
			facilitationStore := memory.NewFacilitationStore()

			var publisher app.Publisher
			if cfg.CentrifugoAPIKey != "" {
				publisher = centrifugo.NewPublisher(cfg.CentrifugoURL, cfg.CentrifugoAPIKey, log)
			} else {
				log.Warn("realtime publishing disabled: Centrifugo API key is not configured")
			}

			var realtimeService *app.RealtimeService
			if cfg.CentrifugoTokenHMACSecret != "" && cfg.CentrifugoSubscriptionSecret != "" {
				realtimeService, err = app.NewRealtimeService(app.RealtimeServiceConfig{
					Boards:             store,
					Clock:              clock.System{},
					ConnectionSecret:   cfg.CentrifugoTokenHMACSecret,
					SubscriptionSecret: cfg.CentrifugoSubscriptionSecret,
					Audience:           "lacard",
				})
				if err != nil {
					return err
				}
			} else {
				log.Warn("realtime tokens disabled: Centrifugo token secrets are not configured")
			}

			providers := make(map[string]app.OAuthProvider)
			if cfg.OAuthGoogleClientID != "" {
				providers["google"] = oauthadapter.NewGoogle(
					cfg.OAuthGoogleClientID, cfg.OAuthGoogleClientSecret,
					cfg.PublicURL+"/api/v1/auth/oauth/google/callback",
				)
			}
			if cfg.OAuthGitHubClientID != "" {
				providers["github"] = oauthadapter.NewGitHub(
					cfg.OAuthGitHubClientID, cfg.OAuthGitHubClientSecret,
					cfg.PublicURL+"/api/v1/auth/oauth/github/callback",
				)
			}

			authService, err := app.NewAuthService(app.AuthServiceConfig{
				Users:             store,
				Sessions:          store,
				Tokens:            store,
				Tx:                store,
				Hasher:            hasher,
				TokensGen:         token.Generator{},
				IDs:               id.Generator{},
				Clock:             clock.System{},
				SessionTTL:        cfg.SessionTTL,
				TokenTTL:          cfg.TokenTTL,
				AllowRegistration: cfg.AllowRegistration,
			})
			if err != nil {
				return err
			}

			pushService, err := app.NewPushService(app.PushServiceConfig{
				Subscriptions: store,
				IDs:           id.Generator{},
				Clock:         clock.System{},
				PublicKey:     cfg.VAPIDPublicKey,
				PrivateKey:    cfg.VAPIDPrivateKey,
				Subject:       cfg.VAPIDSubject,
			})
			if err != nil {
				return err
			}

			notificationService, err := app.NewNotificationService(app.NotificationServiceConfig{
				Notifications: store,
				IDs:           id.Generator{},
				Clock:         clock.System{},
				Publisher:     publisher,
				Push:          pushService,
			})
			if err != nil {
				return err
			}

			var oauthService *app.OAuthService
			if len(providers) > 0 {
				oauthService, err = app.NewOAuthService(app.OAuthServiceConfig{
					Providers:         providers,
					Accounts:          store,
					Users:             store,
					Sessions:          store,
					Tx:                store,
					Hasher:            hasher,
					TokensGen:         token.Generator{},
					IDs:               id.Generator{},
					Clock:             clock.System{},
					SessionTTL:        cfg.SessionTTL,
					StateSecret:       cfg.OAuthStateSecret,
					AllowRegistration: cfg.AllowRegistration,
				})
				if err != nil {
					return err
				}
			}

			boardService, err := app.NewBoardService(app.BoardServiceConfig{
				Boards:        store,
				Users:         store,
				Tx:            store,
				IDs:           id.Generator{},
				Clock:         clock.System{},
				Publisher:     publisher,
				Facilitation:  facilitationStore,
				Notifications: notificationService,
			})
			if err != nil {
				return err
			}

			facilitationService, err := app.NewFacilitationService(app.FacilitationServiceConfig{
				Boards:    store,
				Columns:   store,
				Cards:     store,
				Store:     facilitationStore,
				Publisher: publisher,
				Clock:     clock.System{},
			})
			if err != nil {
				return err
			}

			cursorService, err := app.NewCursorService(app.CursorServiceConfig{
				Boards:    store,
				Clock:     clock.System{},
				Publisher: publisher,
				Privacy:   facilitationService,
			})
			if err != nil {
				return err
			}

			chatService, err := app.NewChatService(app.ChatServiceConfig{
				Boards:    store,
				Users:     store,
				Chats:     store,
				IDs:       id.Generator{},
				Clock:     clock.System{},
				Publisher: publisher,
			})
			if err != nil {
				return err
			}

			memberTagService, err := app.NewMemberTagService(app.MemberTagServiceConfig{
				Boards:    store,
				Tags:      store,
				Tx:        store,
				IDs:       id.Generator{},
				Clock:     clock.System{},
				Publisher: publisher,
			})
			if err != nil {
				return err
			}

			contentService, err := app.NewContentService(app.ContentServiceConfig{
				Boards:        store,
				Columns:       store,
				Cards:         store,
				Checklists:    store,
				Comments:      store,
				Tags:          store,
				CardTags:      store,
				Tx:            store,
				IDs:           id.Generator{},
				Clock:         clock.System{},
				Publisher:     publisher,
				Gate:          facilitationService,
				MemberTags:    store,
				Mentions:      notificationService,
				Notifications: notificationService,
				Templates:     store,
			})
			if err != nil {
				return err
			}

			publicURL, err := url.Parse(cfg.PublicURL)
			if err != nil {
				return fmt.Errorf("parse public url: %w", err)
			}

			handler := httpapi.NewRouter(httpapi.Deps{
				Logger:        log,
				DB:            db,
				Auth:          authService,
				Boards:        boardService,
				Content:       contentService,
				Realtime:      realtimeService,
				Facilitation:  facilitationService,
				Cursors:       cursorService,
				Chat:          chatService,
				MemberTags:    memberTagService,
				Notifications: notificationService,
				Push:          pushService,
				OAuth:         oauthService,
				PublicURL:     publicURL,
				CookieSecure:  cfg.CookieSecure,
			})
			server := httpserver.New(cfg.HTTPAddr, handler, log, cfg.ShutdownTimeout)

			log.Info("lacard starting",
				"version", buildinfo.Version,
				"commit", buildinfo.Commit,
				"public_url", cfg.PublicURL,
			)
			return server.Run(ctx)
		},
	}

	cmd.Flags().BoolVar(&autoMigrate, "auto-migrate", false, "apply pending database migrations before serving")

	return cmd
}

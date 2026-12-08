package cli

import (
	"github.com/spf13/cobra"

	"github.com/alienpingu/lacard/internal/adapter/postgres"
	"github.com/alienpingu/lacard/internal/platform/config"
)

func newMigrateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "migrate",
		Short: "Manage database migrations",
	}

	cmd.AddCommand(
		&cobra.Command{
			Use:   "up",
			Short: "Apply all pending migrations",
			RunE:  runMigrate("up"),
		},
		&cobra.Command{
			Use:   "down",
			Short: "Roll back the most recent migration",
			RunE:  runMigrate("down"),
		},
		&cobra.Command{
			Use:   "status",
			Short: "Show migration status",
			RunE:  runMigrate("status"),
		},
	)

	return cmd
}

func runMigrate(action string) func(*cobra.Command, []string) error {
	return func(_ *cobra.Command, _ []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		return postgres.Migrate(cfg.DatabaseURL, action)
	}
}

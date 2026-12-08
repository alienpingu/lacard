package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"
)

func newAuthCmd(opts *globalOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Log in, log out, and inspect the current credential",
	}
	cmd.AddCommand(
		newAuthLoginCmd(opts),
		newAuthLogoutCmd(opts),
		newAuthStatusCmd(opts),
	)
	return cmd
}

func newAuthLoginCmd(opts *globalOptions) *cobra.Command {
	var (
		email         string
		name          string
		expiresInDays int
		passwordStdin bool
	)

	cmd := &cobra.Command{
		Use:   "login",
		Short: "Exchange email and password for a personal access token",
		Long: "Verifies the account and stores a personal access token in the config file.\n" +
			"The token is created only once and kept with 0600 permissions.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if email == "" {
				value, err := promptLine(cmd, "Email: ")
				if err != nil {
					return err
				}
				email = value
			}
			if strings.TrimSpace(email) == "" {
				return fmt.Errorf("email is required")
			}

			var password string
			var err error
			if passwordStdin {
				password, err = readLine(cmd)
			} else {
				password, err = promptPassword(cmd)
			}
			if err != nil {
				return err
			}
			if password == "" {
				return fmt.Errorf("password is required")
			}

			client, path, _, err := opts.client(false)
			if err != nil {
				return err
			}

			var expiry *int
			if cmd.Flags().Changed("expires-in-days") {
				expiry = &expiresInDays
			}
			if name == "" {
				hostname, _ := os.Hostname()
				name = "CLI on " + hostname
			}

			result, err := client.Login(cmd.Context(), email, password, name, expiry)
			if err != nil {
				return err
			}
			if err := saveConfig(path, storedConfig{URL: client.BaseURL(), Token: result.Token}); err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(),
					"Could not save the token (%v). Store it manually:\n%s\n", err, result.Token)
				return err
			}

			if opts.json {
				return jsonOutput(cmd, result)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Logged in as %s <%s>.\n", result.User.DisplayName, result.User.Email)
			fmt.Fprintf(cmd.OutOrStdout(), "Token %s... saved to %s\n", result.TokenInfo.Prefix, path)
			return nil
		},
	}

	cmd.Flags().StringVar(&email, "email", "", "Account email (prompted when omitted)")
	cmd.Flags().StringVar(&name, "token-name", "", "Label for the token (default: CLI on this host)")
	cmd.Flags().IntVar(&expiresInDays, "expires-in-days", 90, "Token lifetime in days; 0 means no expiry")
	cmd.Flags().BoolVar(&passwordStdin, "password-stdin", false, "Read the password from stdin")
	return cmd
}

func newAuthLogoutCmd(opts *globalOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Remove the stored personal access token",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			path, err := opts.configFile()
			if err != nil {
				return err
			}
			cfg, err := loadConfig(path)
			if err != nil {
				return err
			}
			if cfg.Token == "" {
				fmt.Fprintln(cmd.OutOrStdout(), "Already logged out.")
				return nil
			}
			cfg.Token = ""
			if err := saveConfig(path, cfg); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Removed the stored token from %s.\n", path)
			return nil
		},
	}
}

func newAuthStatusCmd(opts *globalOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show the account behind the stored token",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := opts.requireClient()
			if err != nil {
				return err
			}
			me, err := client.Me(cmd.Context())
			if err != nil {
				return err
			}
			if opts.json {
				return jsonOutput(cmd, me)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Server:  %s\n", client.BaseURL())
			fmt.Fprintf(cmd.OutOrStdout(), "Account: %s <%s>\n", me.User.DisplayName, me.User.Email)
			fmt.Fprintf(cmd.OutOrStdout(), "Credential: %s", me.Auth.Kind)
			if len(me.Auth.Scopes) > 0 {
				fmt.Fprintf(cmd.OutOrStdout(), " (%s)", strings.Join(me.Auth.Scopes, ", "))
			}
			fmt.Fprintln(cmd.OutOrStdout())
			return nil
		},
	}
}

func promptLine(cmd *cobra.Command, label string) (string, error) {
	fmt.Fprint(cmd.ErrOrStderr(), label)
	return readLine(cmd)
}

func readLine(cmd *cobra.Command) (string, error) {
	reader := bufio.NewReader(cmd.InOrStdin())
	line, err := reader.ReadString('\n')
	if err != nil && line == "" {
		return "", fmt.Errorf("read input: %w", err)
	}
	return strings.TrimRight(line, "\r\n"), nil
}

func promptPassword(cmd *cobra.Command) (string, error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return readLine(cmd)
	}
	fmt.Fprint(cmd.ErrOrStderr(), "Password: ")
	value, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(cmd.ErrOrStderr())
	if err != nil {
		return "", fmt.Errorf("read password: %w", err)
	}
	return string(value), nil
}

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"syscall"

	"codedock/cli/client"
	"codedock/cli/config"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var (
	loginServerURL string
	loginToken     string
	loginTokenFile string
	loginEmail     string
	loginPassword  string
	loginLocal     bool
)

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Authenticate with your Codedock server",
	Long:  `Authenticate your CLI with a self-hosted Codedock server instance using email/password, Personal Access Token, or local operator credentials.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		existing, err := config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		targetProfile := firstNonEmpty(flagProfile, os.Getenv("CODEDOCK_PROFILE"), existing.ActiveProfileName())

		serverURL := config.ResolveServerURL(firstNonEmpty(loginServerURL, flagServer))
		if serverURL == "" {
			if p, ok := existing.GetProfile(targetProfile); ok && p.ServerURL != "" {
				serverURL = p.ServerURL
			}
		}

		reader := bufio.NewReader(os.Stdin)

		if serverURL == "" {
			fmt.Fprint(os.Stderr, "Codedock Server URL (e.g. https://api.yourdomain.com): ")
			input, _ := reader.ReadString('\n')
			serverURL = strings.TrimSpace(input)
		}
		serverURL = strings.TrimSuffix(serverURL, "/")

		if serverURL == "" {
			return fmt.Errorf("server URL is required")
		}

		token := firstNonEmpty(loginToken, flagToken, os.Getenv("CODEDOCK_TOKEN"))
		if token == "" && loginTokenFile != "" {
			data, err := os.ReadFile(loginTokenFile)
			if err != nil {
				return fmt.Errorf("failed to read token file: %w", err)
			}
			token = strings.TrimSpace(string(data))
		}

		apiClient := client.NewClient(serverURL, "")

		if loginLocal {
			internalToken := os.Getenv("CODEDOCK_INTERNAL_TOKEN")
			if internalToken == "" {
				fmt.Fprint(os.Stderr, "Internal Operator Token: ")
				byteToken, err := term.ReadPassword(int(syscall.Stdin))
				fmt.Fprintln(os.Stderr)
				if err != nil {
					return fmt.Errorf("failed to read internal token: %w", err)
				}
				internalToken = strings.TrimSpace(string(byteToken))
			}
			if !flagJSON {
				fmt.Println("Exchanging local operator credential for CLI session...")
			}
			authResp, err := apiClient.ExchangeLocalCLISession(internalToken)
			if err != nil {
				return fmt.Errorf("local session exchange failed: %w", err)
			}
			if err := saveProfileLogin(existing, targetProfile, serverURL, authResp.Token, authResp.User.Email); err != nil {
				return err
			}
			return printLoginSuccess(targetProfile, serverURL, authResp.User.Email)
		}

		if token != "" {
			if !flagJSON {
				fmt.Println("Verifying token...")
			}
			user, err := apiClient.VerifyToken(token)
			if err != nil {
				return fmt.Errorf("token verification failed: %w", err)
			}
			if err := saveProfileLogin(existing, targetProfile, serverURL, token, user.Email); err != nil {
				return err
			}
			return printLoginSuccess(targetProfile, serverURL, user.Email)
		}

		email := strings.TrimSpace(loginEmail)
		password := loginPassword

		if email == "" {
			fmt.Fprint(os.Stderr, "Email (or leave blank to paste a token): ")
			input, _ := reader.ReadString('\n')
			email = strings.TrimSpace(input)
		}

		if email == "" {
			fmt.Fprint(os.Stderr, "Personal Access Token / API Token: ")
			byteToken, err := term.ReadPassword(int(syscall.Stdin))
			fmt.Fprintln(os.Stderr)
			if err != nil {
				return fmt.Errorf("failed to read token: %w", err)
			}
			pastedToken := strings.TrimSpace(string(byteToken))
			if pastedToken == "" {
				return fmt.Errorf("email or token is required")
			}
			if !flagJSON {
				fmt.Println("Verifying token...")
			}
			user, err := apiClient.VerifyToken(pastedToken)
			if err != nil {
				return fmt.Errorf("token verification failed: %w", err)
			}
			if err := saveProfileLogin(existing, targetProfile, serverURL, pastedToken, user.Email); err != nil {
				return err
			}
			return printLoginSuccess(targetProfile, serverURL, user.Email)
		}

		if password == "" {
			fmt.Fprint(os.Stderr, "Password: ")
			bytePassword, err := term.ReadPassword(int(syscall.Stdin))
			fmt.Fprintln(os.Stderr)
			if err != nil {
				return fmt.Errorf("error reading password: %w", err)
			}
			password = string(bytePassword)
		}

		if !flagJSON {
			fmt.Println("Authenticating...")
		}

		authResp, err := apiClient.Login(email, password)
		if err != nil && strings.Contains(err.Error(), "2FA code required") {
			fmt.Fprint(os.Stderr, "Enter 2FA Code: ")
			byteTotp, readErr := term.ReadPassword(int(syscall.Stdin))
			fmt.Fprintln(os.Stderr)
			if readErr != nil {
				return fmt.Errorf("failed to read 2FA code: %w", readErr)
			}
			authResp, err = apiClient.LoginWithTOTP(email, password, strings.TrimSpace(string(byteTotp)))
		}
		if err != nil {
			return fmt.Errorf("authentication failed: %w", err)
		}

		if err := saveProfileLogin(existing, targetProfile, serverURL, authResp.Token, authResp.User.Email); err != nil {
			return err
		}
		return printLoginSuccess(targetProfile, serverURL, authResp.User.Email)
	},
}

func saveProfileLogin(cfg *config.Config, profileName, serverURL, token, email string) error {
	cfg.SetProfile(profileName, config.Profile{
		ServerURL: serverURL,
		Token:     token,
		Email:     email,
	})
	if err := cfg.UseProfile(profileName); err != nil {
		return fmt.Errorf("failed to activate profile %q: %w", profileName, err)
	}
	if err := config.Save(cfg); err != nil {
		return fmt.Errorf("failed to save configuration: %w", err)
	}
	return nil
}

func printLoginSuccess(profileName, serverURL, email string) error {
	if flagJSON {
		return outputJSON(map[string]string{
			"profile":   profileName,
			"serverUrl": serverURL,
			"email":     email,
		})
	}
	fmt.Printf("Successfully logged in as %s (profile: %s)\n", email, profileName)
	return nil
}

func init() {
	loginCmd.Flags().StringVarP(&loginServerURL, "server", "s", "", "Codedock server API URL")
	loginCmd.Flags().StringVarP(&loginToken, "token", "t", "", "Personal access token or bearer token")
	loginCmd.Flags().StringVar(&loginTokenFile, "token-file", "", "File containing a personal access token")
	loginCmd.Flags().StringVarP(&loginEmail, "email", "e", "", "Account email address")
	loginCmd.Flags().StringVarP(&loginPassword, "password", "p", "", "Account password")
	loginCmd.Flags().BoolVar(&loginLocal, "local", false, "Bootstrap CLI session using local installation operator token")
	rootCmd.AddCommand(loginCmd)
}

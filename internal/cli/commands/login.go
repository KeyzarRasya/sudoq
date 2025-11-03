package commands

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"syscall"

	"sudoq/internal/cli"
	"sudoq/pkg/models"

	"github.com/spf13/cobra"
	"golang.org/x/term"
)

func NewLoginCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "login",
		Short: "Authenticate with sudoq server",
		RunE:  runLogin,
	}
}

func runLogin(cmd *cobra.Command, args []string) error {
	config, err := cli.LoadConfig()
	if err != nil {
		return err
	}

	// Prompt for email
	fmt.Print("Email: ")
	var email string
	fmt.Scanln(&email)

	// Prompt for password (hidden)
	fmt.Print("Password: ")
	passwordBytes, err := term.ReadPassword(int(syscall.Stdin))
	if err != nil {
		return fmt.Errorf("failed to read password: %w", err)
	}
	fmt.Println()
	password := string(passwordBytes)

	// Prepare login request
	loginReq := models.LoginRequest{
		Email:    email,
		Password: password,
	}

	body, err := json.Marshal(loginReq)
	if err != nil {
		return err
	}

	// Make login request
	resp, err := http.Post(
		fmt.Sprintf("%s/api/login", config.ServerURL),
		"application/json",
		bytes.NewBuffer(body),
	)
	if err != nil {
		return fmt.Errorf("failed to connect to server: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("login failed: %s", string(bodyBytes))
	}

	var loginResp models.LoginResponse
	if err := json.NewDecoder(resp.Body).Decode(&loginResp); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	// Save token
	config.Token = loginResp.Token
	if err := cli.SaveConfig(config); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Printf("✓ Logged in as %s (%s)\n", loginResp.User.Name, loginResp.User.Role)
	return nil
}

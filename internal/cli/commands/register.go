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

func NewRegisterCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "register",
		Short: "Register a new user account (admin only)",
		RunE:  runRegister,
	}

	cmd.Flags().String("role", "developer", "User role (developer, manager, or admin)")

	return cmd
}

func runRegister(cmd *cobra.Command, args []string) error {
	// Check if user is authenticated as admin
	token, err := cli.RequireAuth()
	if err != nil {
		return fmt.Errorf("you must be logged in as an admin to register new users: %w", err)
	}

	config, err := cli.LoadConfig()
	if err != nil {
		return err
	}

	role, _ := cmd.Flags().GetString("role")

	// Validate role
	if role != "developer" && role != "manager" && role != "admin" {
		return fmt.Errorf("role must be 'developer', 'manager', or 'admin'")
	}

	// Prompt for name
	fmt.Print("Name: ")
	var name string
	fmt.Scanln(&name)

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

	// Confirm password
	fmt.Print("Confirm Password: ")
	confirmBytes, err := term.ReadPassword(int(syscall.Stdin))
	if err != nil {
		return fmt.Errorf("failed to read password: %w", err)
	}
	fmt.Println()
	confirm := string(confirmBytes)

	if password != confirm {
		return fmt.Errorf("passwords do not match")
	}

	// Prepare registration request
	registerReq := models.CreateUserRequest{
		Name:     name,
		Email:    email,
		Password: password,
		Role:     role,
	}

	body, err := json.Marshal(registerReq)
	if err != nil {
		return err
	}

	// Make registration request with admin token
	req, err := http.NewRequest("POST", fmt.Sprintf("%s/api/users", config.ServerURL), bytes.NewBuffer(body))
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to connect to server: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("registration failed: %s", string(bodyBytes))
	}

	var loginResp models.LoginResponse
	if err := json.NewDecoder(resp.Body).Decode(&loginResp); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	fmt.Printf("✓ User registered successfully!\n")
	fmt.Printf("  Name: %s\n", loginResp.User.Name)
	fmt.Printf("  Email: %s\n", loginResp.User.Email)
	fmt.Printf("  Role: %s\n", loginResp.User.Role)
	fmt.Printf("\nThe new user can now log in with their credentials.\n")

	return nil
}

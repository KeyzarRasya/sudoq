package commands

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"sudoq/internal/cli"
	"sudoq/pkg/models"

	"github.com/spf13/cobra"
)

func NewWhoAmICommand() *cobra.Command {
	return &cobra.Command{
		Use:   "whoami",
		Short: "Display current user information",
		RunE:  runWhoAmI,
	}
}

func runWhoAmI(cmd *cobra.Command, args []string) error {
	token, err := cli.RequireAuth()
	if err != nil {
		return err
	}

	serverURL, err := cli.GetServerURL()
	if err != nil {
		return err
	}

	// Make whoami request
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/api/whoami", serverURL), nil)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to connect to server: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("request failed: %s", string(bodyBytes))
	}

	var user models.User
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	fmt.Printf("┌─────────────────────────────────────────────────────────────┐\n")
	fmt.Printf("│ Current User                                                │\n")
	fmt.Printf("├─────────────────────────────────────────────────────────────┤\n")
	fmt.Printf("│ ID:    %-50d │\n", user.ID)
	fmt.Printf("│ Name:  %-50s │\n", user.Name)
	fmt.Printf("│ Email: %-50s │\n", user.Email)
	fmt.Printf("│ Role:  %-50s │\n", user.Role)
	fmt.Printf("└─────────────────────────────────────────────────────────────┘\n")

	return nil
}

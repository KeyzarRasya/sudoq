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

func NewStatusCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Check status of submitted scripts",
		RunE:  runStatus,
	}
}

func runStatus(cmd *cobra.Command, args []string) error {
	token, err := cli.RequireAuth()
	if err != nil {
		return err
	}

	serverURL, err := cli.GetServerURL()
	if err != nil {
		return err
	}

	// Make status request
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/api/status", serverURL), nil)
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
		return fmt.Errorf("status request failed: %s", string(bodyBytes))
	}

	var statusResp models.StatusResponse
	if err := json.NewDecoder(resp.Body).Decode(&statusResp); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	if len(statusResp.Scripts) == 0 {
		fmt.Println("No scripts found")
		return nil
	}

	fmt.Printf("Scripts (%d):\n\n", len(statusResp.Scripts))
	for _, script := range statusResp.Scripts {
		fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
		fmt.Printf("ID: %d\n", script.ID)
		fmt.Printf("  Title: %s\n", script.Title)
		if script.Description != "" {
			fmt.Printf("  Description: %s\n", script.Description)
		}
		if script.VPSName != "" {
			fmt.Printf("  VPS: %s\n", script.VPSName)
		} else {
			fmt.Printf("  VPS ID: %d\n", script.VPSID)
		}
		if script.Submitter != "" {
			fmt.Printf("  Submitted by: %s\n", script.Submitter)
		}
		fmt.Printf("  Status: %s\n", script.Status)
		fmt.Printf("  Created: %s\n", script.CreatedAt.Format("2006-01-02 15:04:05"))

		if script.ExitCode != nil {
			fmt.Printf("  Exit Code: %d\n", *script.ExitCode)
		}

		if script.Logs != nil && *script.Logs != "" {
			fmt.Printf("  Logs:\n")
			fmt.Printf("  ┌────────────────────────────────────────────────────────────┐\n")
			for _, line := range splitLines(*script.Logs) {
				fmt.Printf("  │ %s\n", line)
			}
			fmt.Printf("  └────────────────────────────────────────────────────────────┘\n")
		}
	}
	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")

	return nil
}

func splitLines(s string) []string {
	lines := []string{}
	current := ""
	for _, r := range s {
		if r == '\n' {
			lines = append(lines, current)
			current = ""
		} else {
			current += string(r)
		}
	}
	if current != "" {
		lines = append(lines, current)
	}
	return lines
}

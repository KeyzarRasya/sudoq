package commands

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"sudoq/internal/cli"
	"sudoq/pkg/models"

	"github.com/spf13/cobra"
)

func NewSubmitCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "submit <script-path>",
		Short: "Submit a bash script for execution",
		Args:  cobra.ExactArgs(1),
		RunE:  runSubmit,
	}

	cmd.Flags().String("vps", "", "VPS name where script should be executed (required)")
	cmd.Flags().String("title", "", "Script title (required)")
	cmd.Flags().String("description", "", "Script description")
	cmd.MarkFlagRequired("vps")
	cmd.MarkFlagRequired("title")

	return cmd
}

func runSubmit(cmd *cobra.Command, args []string) error {
	scriptPath := args[0]
	vpsName, _ := cmd.Flags().GetString("vps")
	title, _ := cmd.Flags().GetString("title")
	description, _ := cmd.Flags().GetString("description")

	token, err := cli.RequireAuth()
	if err != nil {
		return err
	}

	serverURL, err := cli.GetServerURL()
	if err != nil {
		return err
	}

	// Read script file
	content, err := os.ReadFile(scriptPath)
	if err != nil {
		return fmt.Errorf("failed to read script: %w", err)
	}

	// Prepare submit request
	submitReq := models.SubmitScriptRequest{
		VPSName:     vpsName,
		Title:       title,
		Description: description,
		Content:     string(content),
	}

	body, err := json.Marshal(submitReq)
	if err != nil {
		return err
	}

	// Make submit request
	req, err := http.NewRequest("POST", fmt.Sprintf("%s/api/submit", serverURL), bytes.NewBuffer(body))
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
		return fmt.Errorf("submit failed: %s", string(bodyBytes))
	}

	var script models.Script
	if err := json.NewDecoder(resp.Body).Decode(&script); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	fmt.Printf("✓ Script submitted successfully\n")
	fmt.Printf("  ID: %d\n", script.ID)
	fmt.Printf("  Title: %s\n", script.Title)
	fmt.Printf("  VPS: %s\n", vpsName)
	fmt.Printf("  Status: %s\n", script.Status)
	fmt.Printf("\nUse 'sudoq status' to check the script status\n")

	return nil
}

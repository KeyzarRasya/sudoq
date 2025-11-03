package commands

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"sudoq/internal/cli"
	"sudoq/pkg/models"

	"github.com/spf13/cobra"
)

func NewRejectCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "reject <script-id>",
		Short: "Reject a pending script (managers only)",
		Args:  cobra.ExactArgs(1),
		RunE:  runReject,
	}
}

func runReject(cmd *cobra.Command, args []string) error {
	scriptID, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid script ID: %w", err)
	}

	token, err := cli.RequireAuth()
	if err != nil {
		return err
	}

	serverURL, err := cli.GetServerURL()
	if err != nil {
		return err
	}

	// Prepare reject request
	rejectReq := models.ApproveRejectRequest{
		ScriptID: scriptID,
	}

	body, err := json.Marshal(rejectReq)
	if err != nil {
		return err
	}

	// Make reject request
	req, err := http.NewRequest("POST", fmt.Sprintf("%s/api/reject", serverURL), bytes.NewBuffer(body))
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

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("reject failed: %s", string(bodyBytes))
	}

	fmt.Printf("✓ Script %d rejected\n", scriptID)
	return nil
}

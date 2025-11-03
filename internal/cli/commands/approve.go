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

func NewApproveCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "approve <script-id>",
		Short: "Approve a pending script (managers only)",
		Args:  cobra.ExactArgs(1),
		RunE:  runApprove,
	}
}

func runApprove(cmd *cobra.Command, args []string) error {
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

	// Prepare approve request
	approveReq := models.ApproveRejectRequest{
		ScriptID: scriptID,
	}

	body, err := json.Marshal(approveReq)
	if err != nil {
		return err
	}

	// Make approve request
	req, err := http.NewRequest("POST", fmt.Sprintf("%s/api/approve", serverURL), bytes.NewBuffer(body))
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
		return fmt.Errorf("approve failed: %s", string(bodyBytes))
	}

	fmt.Printf("✓ Script %d approved and queued for execution\n", scriptID)
	return nil
}

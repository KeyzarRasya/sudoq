package commands

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"sudoq/internal/cli"
	"sudoq/pkg/models"

	"github.com/spf13/cobra"
)

func NewVPSCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "vps",
		Short: "Manage VPS servers",
	}

	cmd.AddCommand(NewVPSCreateCommand())
	cmd.AddCommand(NewVPSListCommand())

	return cmd
}

func NewVPSCreateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <name>",
		Short: "Create a new VPS (admin only)",
		Args:  cobra.ExactArgs(1),
		RunE:  runVPSCreate,
	}

	cmd.Flags().Int("manager", 0, "Manager user ID to assign")

	return cmd
}

func runVPSCreate(cmd *cobra.Command, args []string) error {
	vpsName := args[0]
	managerID, _ := cmd.Flags().GetInt("manager")

	token, err := cli.RequireAuth()
	if err != nil {
		return err
	}

	serverURL, err := cli.GetServerURL()
	if err != nil {
		return err
	}

	// Prepare create request
	createReq := models.CreateVPSRequest{
		Name: vpsName,
	}

	if managerID > 0 {
		createReq.AssignedManager = &managerID
	}

	body, err := json.Marshal(createReq)
	if err != nil {
		return err
	}

	// Make create request
	req, err := http.NewRequest("POST", fmt.Sprintf("%s/api/vps", serverURL), bytes.NewBuffer(body))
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
		return fmt.Errorf("create failed: %s", string(bodyBytes))
	}

	var vpsResp models.CreateVPSResponse
	if err := json.NewDecoder(resp.Body).Decode(&vpsResp); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	fmt.Printf("✓ VPS created successfully\n")
	fmt.Printf("  ID: %d\n", vpsResp.VPS.ID)
	fmt.Printf("  Name: %s\n", vpsResp.VPS.Name)
	if vpsResp.VPS.AssignedManager != nil {
		fmt.Printf("  Manager ID: %d\n", *vpsResp.VPS.AssignedManager)
	}
	fmt.Printf("\n⚠ IMPORTANT: Save this agent token securely!\n")
	fmt.Printf("  Agent Token: %s\n", vpsResp.AgentToken)
	fmt.Printf("\nSet this token on the VPS:\n")
	fmt.Printf("  export SUDOQ_AGENT_TOKEN=\"%s\"\n", vpsResp.AgentToken)

	return nil
}

func NewVPSListCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List VPS servers (admin: all, manager: assigned)",
		RunE:  runVPSList,
	}
}

func runVPSList(cmd *cobra.Command, args []string) error {
	token, err := cli.RequireAuth()
	if err != nil {
		return err
	}

	serverURL, err := cli.GetServerURL()
	if err != nil {
		return err
	}

	// Make list request
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/api/vps", serverURL), nil)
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
		return fmt.Errorf("list failed: %s", string(bodyBytes))
	}

	var listResp models.ListVPSResponse
	if err := json.NewDecoder(resp.Body).Decode(&listResp); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	if len(listResp.VPSList) == 0 {
		fmt.Println("No VPS servers found")
		return nil
	}

	fmt.Printf("VPS Servers (%d):\n\n", len(listResp.VPSList))
	for _, vps := range listResp.VPSList {
		fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
		fmt.Printf("ID: %d\n", vps.ID)
		fmt.Printf("  Name: %s\n", vps.Name)
		fmt.Printf("  Status: %s\n", vps.Status)
		if vps.AssignedManager != nil {
			fmt.Printf("  Manager ID: %d\n", *vps.AssignedManager)
		} else {
			fmt.Printf("  Manager: Unassigned\n")
		}
		if vps.LastSeenAt != nil {
			fmt.Printf("  Last Seen: %s\n", vps.LastSeenAt.Format("2006-01-02 15:04:05"))
		} else {
			fmt.Printf("  Last Seen: Never\n")
		}
		fmt.Printf("  Agent Token: %s\n", vps.AgentToken)
		fmt.Printf("  Created: %s\n", vps.CreatedAt.Format("2006-01-02 15:04:05"))
	}
	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")

	return nil
}

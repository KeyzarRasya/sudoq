package commands

import (
	"fmt"

	"sudoq/internal/cli"

	"github.com/spf13/cobra"
)

func NewLogoutCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Log out from sudoq",
		RunE:  runLogout,
	}
}

func runLogout(cmd *cobra.Command, args []string) error {
	config, err := cli.LoadConfig()
	if err != nil {
		return err
	}

	if config.Token == "" {
		fmt.Println("Already logged out")
		return nil
	}

	// Clear token
	config.Token = ""
	if err := cli.SaveConfig(config); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Println("✓ Logged out successfully")
	return nil
}

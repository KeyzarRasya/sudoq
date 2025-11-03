package main

import (
	"fmt"
	"os"

	"sudoq/internal/cli/commands"

	"github.com/spf13/cobra"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "sudoq",
		Short: "sudoq - secure script execution platform",
		Long:  `A CLI tool for submitting and managing bash scripts for secure execution on remote VPS servers.`,
	}

	// Add commands
	rootCmd.AddCommand(commands.NewLoginCommand())
	rootCmd.AddCommand(commands.NewLogoutCommand())
	rootCmd.AddCommand(commands.NewWhoAmICommand())
	rootCmd.AddCommand(commands.NewRegisterCommand())
	rootCmd.AddCommand(commands.NewSubmitCommand())
	rootCmd.AddCommand(commands.NewStatusCommand())
	rootCmd.AddCommand(commands.NewApproveCommand())
	rootCmd.AddCommand(commands.NewRejectCommand())
	rootCmd.AddCommand(commands.NewVPSCommand())

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

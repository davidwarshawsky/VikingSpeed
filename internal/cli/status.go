package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var statusCmd = func() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Check VikingSpeed server status",
		Long:  "Check the status of the VikingSpeed server",
		RunE:  runStatus,
	}
	return cmd
}

func runStatus(cmd *cobra.Command, args []string) error {
	// For now, just simulate the status check
	// In the real implementation, this would call the API
	fmt.Fprintln(cmd.OutOrStdout(), "VikingSpeed server status:")
	fmt.Fprintln(cmd.OutOrStdout(), "  Status: OK")
	fmt.Fprintln(cmd.OutOrStdout(), "  Version: 0.2.6")
	fmt.Fprintln(cmd.OutOrStdout(), "  User: default")
	return nil
}
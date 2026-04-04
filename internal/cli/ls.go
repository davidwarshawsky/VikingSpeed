package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var lsCmd = func() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ls [uri]",
		Short: "List contents of a directory",
		Long:  "List the contents of a directory in the VikingSpeed filesystem",
		Args:  cobra.MaximumNArgs(1),
		RunE:  runLS,
	}
	
	// Add flags that match the Rust implementation
	cmd.Flags().BoolP("simple", "s", false, "Simple output format")
	cmd.Flags().BoolP("recursive", "r", false, "Recursive listing")
	cmd.Flags().StringP("output", "o", "", "Output format")
	cmd.Flags().Int32("abs-limit", -1, "Absolute limit for results")
	cmd.Flags().Bool("show-all-hidden", false, "Show all hidden files")
	cmd.Flags().Int32("node-limit", -1, "Node limit for results")
	
	return cmd
}

func runLS(cmd *cobra.Command, args []string) error {
	// Get flags
	recursive, _ := cmd.Flags().GetBool("recursive")
	
	// Get URI argument or use default
	uri := "viking://"
	if len(args) > 0 {
		uri = args[0]
	}
	
	// For now, simulate the ls output
	// In the real implementation, this would call the API
	fmt.Fprintf(cmd.OutOrStdout(), "Listing: %s\n", uri)
	fmt.Fprintf(cmd.OutOrStdout(), "  resources/\n")
	fmt.Fprintf(cmd.OutOrStdout(), "  user/\n")
	fmt.Fprintf(cmd.OutOrStdout(), "  agent/\n")
	
	if recursive {
		fmt.Fprintf(cmd.OutOrStdout(), "  resources/VikingSpeed/\n")
		fmt.Fprintf(cmd.OutOrStdout(), "  resources/VikingSpeed/docs/\n")
	}
	
	return nil
}
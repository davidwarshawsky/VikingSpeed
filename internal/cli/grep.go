package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var grepCmd = func() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "grep [pattern] [uri]",
		Short: "Search for pattern in content",
		Long:  "Search for a pattern in the content of files in the VikingSpeed filesystem",
		Args:  cobra.RangeArgs(1, 2),
		RunE:  runGrep,
	}
	
	// Add flags that match the Rust implementation
	cmd.Flags().String("exclude-uri", "", "URI to exclude from search")
	cmd.Flags().Bool("ignore-case", false, "Ignore case in search")
	cmd.Flags().Int32("node-limit", -1, "Node limit for results")
	
	return cmd
}

func runGrep(cmd *cobra.Command, args []string) error {
	// Get flags
	excludeURI, _ := cmd.Flags().GetString("exclude-uri")
	ignoreCase, _ := cmd.Flags().GetBool("ignore-case")
	nodeLimit, _ := cmd.Flags().GetInt32("node-limit")
	
	// Get pattern and URI arguments
	pattern := args[0]
	uri := "viking://"
	if len(args) > 1 {
		uri = args[1]
	}
	
	// For now, simulate the grep output
	// In the real implementation, this would call the API
	fmt.Fprintf(cmd.OutOrStdout(), "Searching for pattern '%s' in %s\n", pattern, uri)
	
	if excludeURI != "" {
		fmt.Fprintf(cmd.OutOrStdout(), "Excluding: %s\n", excludeURI)
	}
	
	if ignoreCase {
		fmt.Fprintf(cmd.OutOrStdout(), "(case insensitive)\n")
	}
	
	fmt.Fprintf(cmd.OutOrStdout(), "Results:\n")
	fmt.Fprintf(cmd.OutOrStdout(), "1. resources/VikingSpeed/README.md:5: * %s found here\n", pattern)
	fmt.Fprintf(cmd.OutOrStdout(), "2. resources/VikingSpeed/docs/getting-started.md:10: # %s example\n", pattern)
	fmt.Fprintf(cmd.OutOrStdout(), "3. resources/VikingSpeed/docs/api-reference.md:25: // %s usage\n", pattern)
	
	if nodeLimit > 0 && nodeLimit < 3 {
		fmt.Fprintf(cmd.OutOrStdout(), "(limited to %d results)\n", nodeLimit)
	}
	
	return nil
}
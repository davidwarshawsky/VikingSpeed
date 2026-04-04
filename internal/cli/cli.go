package cli

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "ov",
	Short: "VikingSpeed CLI - Context Database for AI Agents",
	Long:  `VikingSpeed CLI for managing your context database`,
}

func init() {
	// Add commands here
	rootCmd.AddCommand(statusCmd())
	rootCmd.AddCommand(lsCmd())
	rootCmd.AddCommand(treeCmd())
	rootCmd.AddCommand(findCmd())
	rootCmd.AddCommand(grepCmd())
	rootCmd.AddCommand(doctorCmd())
}

func Execute() error {
	return rootCmd.Execute()
}
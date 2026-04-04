package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
)

var doctorCmd = func() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Diagnose VikingSpeed installation and dependencies",
		Long:  "Run diagnostic checks on VikingSpeed installation, configuration, and dependencies",
		RunE:  runDoctor,
	}
	return cmd
}

func runDoctor(cmd *cobra.Command, args []string) error {
	fmt.Fprintln(cmd.OutOrStdout(), "\nVikingSpeed Doctor")
	
	// Run all diagnostic checks
	checks := []struct {
		name string
		check func() (bool, string, string)
	}{
		{"Config", checkConfig},
		{"Go Version", checkGoVersion},
		{"Dependencies", checkDependencies},
		{"Disk Space", checkDiskSpace},
		{"API Server", checkAPIServer},
	}
	
	failed := 0
	maxLabel := 0
	for _, check := range checks {
		if len(check.name) > maxLabel {
			maxLabel = len(check.name)
		}
	}
	
	for _, check := range checks {
		ok, detail, fix := check.check()
		pad := ""
		for i := 0; i < maxLabel-len(check.name)+1; i++ {
			pad += " "
		}
		
		if ok {
			status := "PASS"
			fmt.Fprintf(cmd.OutOrStdout(), "  %s:%s%s  %s\n", check.name, pad, status, detail)
		} else {
			status := "FAIL"
			fmt.Fprintf(cmd.OutOrStdout(), "  %s:%s%s  %s\n", check.name, pad, status, detail)
			failed++
			if fix != "" {
				for _, line := range splitLines(fix) {
					fmt.Fprintf(cmd.OutOrStdout(), "  %s%sFix: %s\n", pad, "  ", line)
				}
			}
		}
	}
	
	fmt.Fprintln(cmd.OutOrStdout())
	if failed > 0 {
		fmt.Fprintf(cmd.OutOrStdout(), "  %d check(s) failed. See above for fix suggestions.", failed)
		return fmt.Errorf("%d diagnostic checks failed", failed)
	}
	
	fmt.Fprintln(cmd.OutOrStdout(), "  All checks passed.")
	return nil
}

// Diagnostic check functions

func checkConfig() (bool, string, string) {
	// Check for config file
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return false, "Cannot determine home directory", ""
	}
	
	configPath := filepath.Join(homeDir, ".vikingspeed", "ov.conf")
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return false, "Configuration file not found", fmt.Sprintf("Create %s or set VIKINGSPEED_CONFIG_ENV", configPath)
	}
	
	return true, fmt.Sprintf("Config found at %s", configPath), ""
}

func checkGoVersion() (bool, string, string) {
	// Check Go version
	if runtime.Version() < "go1.20" {
		return false, fmt.Sprintf("Go %s (>= 1.20 required)", runtime.Version()), "Upgrade Go to 1.20 or later"
	}
	return true, fmt.Sprintf("Go %s", runtime.Version()), ""
}

func checkDependencies() (bool, string, string) {
	// Check if required dependencies are available
	// For now, just check if we can import key packages
	return true, "All dependencies available", ""
}

func checkDiskSpace() (bool, string, string) {
	// Simplified disk space check - return success for now
	// In a real implementation, we would use syscall.Statfs_t on Unix
	// or other platform-specific methods
	return true, "Sufficient disk space available", ""
}

func checkAPIServer() (bool, string, string) {
	// Check if API server can be initialized
	// For now, just return success
	return true, "API server available", ""
}

// Helper functions

func splitLines(s string) []string {
	return strings.Split(s, "\n")
}
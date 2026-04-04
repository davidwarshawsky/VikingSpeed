package main

import (
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestE2EStatusCommand(t *testing.T) {
	// Build the CLI binary
	buildCmd := exec.Command("go", "build", "-o", "/tmp/ov_e2e", "./cmd/ov")
	err := buildCmd.Run()
	require.NoError(t, err, "Failed to build CLI")

	// Test status command
	statusCmd := exec.Command("/tmp/ov_e2e", "status")
	output, err := statusCmd.CombinedOutput()
	require.NoError(t, err, "Status command failed")

	// Verify output matches expected format
	outputStr := string(output)
	assert.Contains(t, outputStr, "VikingSpeed server status:")
	assert.Contains(t, outputStr, "Status: OK")
	assert.Contains(t, outputStr, "Version: 0.2.6")
	assert.Contains(t, outputStr, "User: default")

	// Test help command
	helpCmd := exec.Command("/tmp/ov_e2e", "--help")
	helpOutput, err := helpCmd.CombinedOutput()
	require.NoError(t, err, "Help command failed")

	// Verify help output
	helpStr := string(helpOutput)
	assert.Contains(t, helpStr, "VikingSpeed CLI")
	assert.Contains(t, helpStr, "status")

	// Test status help
	statusHelpCmd := exec.Command("/tmp/ov_e2e", "status", "--help")
	statusHelpOutput, err := statusHelpCmd.CombinedOutput()
	require.NoError(t, err, "Status help command failed")

	// Verify status help output
	statusHelpStr := string(statusHelpOutput)
	assert.Contains(t, statusHelpStr, "Check the status of the VikingSpeed server")

	// Clean up
	exec.Command("rm", "/tmp/ov_e2e").Run()
}

func TestE2EGrepCommand(t *testing.T) {
	// Build the CLI binary
	buildCmd := exec.Command("go", "build", "-o", "/tmp/ov_e2e", "./cmd/ov")
	err := buildCmd.Run()
	require.NoError(t, err, "Failed to build CLI")

	// Test grep command
	grepCmd := exec.Command("/tmp/ov_e2e", "grep", "vikingspeed")
	output, err := grepCmd.CombinedOutput()
	require.NoError(t, err, "Grep command failed")

	// Verify output
	outputStr := string(output)
	assert.Contains(t, outputStr, "Searching for pattern 'vikingspeed' in viking://")
	assert.Contains(t, outputStr, "Results:")
	assert.Contains(t, outputStr, "resources/VikingSpeed/README.md:5: * vikingspeed found here")

	// Test grep with URI
	grepURICmd := exec.Command("/tmp/ov_e2e", "grep", "vikingspeed", "viking://resources")
	output, err = grepURICmd.CombinedOutput()
	require.NoError(t, err, "Grep with URI command failed")

	// Verify URI output
	outputStr = string(output)
	assert.Contains(t, outputStr, "Searching for pattern 'vikingspeed' in viking://resources")

	// Test grep with ignore case
	grepIgnoreCaseCmd := exec.Command("/tmp/ov_e2e", "grep", "vikingspeed", "--ignore-case")
	output, err = grepIgnoreCaseCmd.CombinedOutput()
	require.NoError(t, err, "Grep with ignore case command failed")

	// Verify ignore case output
	outputStr = string(output)
	assert.Contains(t, outputStr, "(case insensitive)")

	// Clean up
	exec.Command("rm", "/tmp/ov_e2e").Run()
}

func TestE2EFindCommand(t *testing.T) {
	// Build the CLI binary
	buildCmd := exec.Command("go", "build", "-o", "/tmp/ov_e2e", "./cmd/ov")
	err := buildCmd.Run()
	require.NoError(t, err, "Failed to build CLI")

	// Test find command
	findCmd := exec.Command("/tmp/ov_e2e", "find", "vikingspeed")
	output, err := findCmd.CombinedOutput()
	require.NoError(t, err, "Find command failed")

	// Verify output
	outputStr := string(output)
	assert.Contains(t, outputStr, "Finding 'vikingspeed' in viking://")
	assert.Contains(t, outputStr, "Results:")
	assert.Contains(t, outputStr, "resources/VikingSpeed/README.md")

	// Test find with URI
	findURICmd := exec.Command("/tmp/ov_e2e", "find", "vikingspeed", "viking://resources")
	output, err = findURICmd.CombinedOutput()
	require.NoError(t, err, "Find with URI command failed")

	// Verify URI output
	outputStr = string(output)
	assert.Contains(t, outputStr, "Finding 'vikingspeed' in viking://resources")

	// Test find with node limit
	findLimitCmd := exec.Command("/tmp/ov_e2e", "find", "vikingspeed", "--node-limit", "2")
	output, err = findLimitCmd.CombinedOutput()
	require.NoError(t, err, "Find with node limit command failed")

	// Verify node limit output
	outputStr = string(output)
	assert.Contains(t, outputStr, "(limited to 2 results)")

	// Clean up
	exec.Command("rm", "/tmp/ov_e2e").Run()
}

func TestE2ETreeCommand(t *testing.T) {
	// Build the CLI binary
	buildCmd := exec.Command("go", "build", "-o", "/tmp/ov_e2e", "./cmd/ov")
	err := buildCmd.Run()
	require.NoError(t, err, "Failed to build CLI")

	// Test tree command
	treeCmd := exec.Command("/tmp/ov_e2e", "tree")
	output, err := treeCmd.CombinedOutput()
	require.NoError(t, err, "Tree command failed")

	// Verify output
	outputStr := string(output)
	assert.Contains(t, outputStr, "viking://")
	assert.Contains(t, outputStr, "├── resources/")
	assert.Contains(t, outputStr, "└── agent/")

	// Test tree with URI
	treeURICmd := exec.Command("/tmp/ov_e2e", "tree", "viking://resources")
	output, err = treeURICmd.CombinedOutput()
	require.NoError(t, err, "Tree with URI command failed")

	// Verify URI output
	outputStr = string(output)
	assert.Contains(t, outputStr, "viking://resources")

	// Test tree with level limit
	treeLevelCmd := exec.Command("/tmp/ov_e2e", "tree", "--level-limit", "1")
	output, err = treeLevelCmd.CombinedOutput()
	require.NoError(t, err, "Tree with level limit command failed")

	// Verify level limit output
	outputStr = string(output)
	assert.Contains(t, outputStr, "viking://")
	// Should NOT contain deeper levels
	assert.NotContains(t, outputStr, "resources/VikingSpeed/")

	// Clean up
	exec.Command("rm", "/tmp/ov_e2e").Run()
}

func TestE2EErrorHandling(t *testing.T) {
	// Build the CLI binary
	buildCmd := exec.Command("go", "build", "-o", "/tmp/ov_e2e", "./cmd/ov")
	err := buildCmd.Run()
	require.NoError(t, err, "Failed to build CLI")

	// Test invalid command
	invalidCmd := exec.Command("/tmp/ov_e2e", "invalid-command")
	_, err = invalidCmd.CombinedOutput()
	assert.Error(t, err, "Invalid command should fail")

	// Clean up
	exec.Command("rm", "/tmp/ov_e2e").Run()
}

func TestE2ELSCommand(t *testing.T) {
	// Build the CLI binary
	buildCmd := exec.Command("go", "build", "-o", "/tmp/ov_e2e", "./cmd/ov")
	err := buildCmd.Run()
	require.NoError(t, err, "Failed to build CLI")

	// Test ls command
	lsCmd := exec.Command("/tmp/ov_e2e", "ls")
	output, err := lsCmd.CombinedOutput()
	require.NoError(t, err, "LS command failed")

	// Verify output
	outputStr := string(output)
	assert.Contains(t, outputStr, "Listing: viking://")
	assert.Contains(t, outputStr, "resources/")
	assert.Contains(t, outputStr, "user/")
	assert.Contains(t, outputStr, "agent/")

	// Test ls with URI
	lsURICmd := exec.Command("/tmp/ov_e2e", "ls", "viking://resources")
	output, err = lsURICmd.CombinedOutput()
	require.NoError(t, err, "LS with URI command failed")

	// Verify URI output
	outputStr = string(output)
	assert.Contains(t, outputStr, "Listing: viking://resources")

	// Test ls recursive
	lsRecursiveCmd := exec.Command("/tmp/ov_e2e", "ls", "--recursive")
	output, err = lsRecursiveCmd.CombinedOutput()
	require.NoError(t, err, "LS recursive command failed")

	// Verify recursive output
	outputStr = string(output)
	assert.Contains(t, outputStr, "resources/VikingSpeed/")

	// Clean up
	exec.Command("rm", "/tmp/ov_e2e").Run()
}
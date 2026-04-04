package cli

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTreeBasic(t *testing.T) {
	// Create buffers to capture output
	var outBuf, errBuf bytes.Buffer

	// Create the command
	cmd := treeCmd()
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{})

	// Run the command
	err := cmd.Execute()

	// Check error
	assert.NoError(t, err)

	// Combine output
	output := outBuf.String() + errBuf.String()
	assert.Contains(t, output, "viking://")
	assert.Contains(t, output, "├── resources/")
	assert.Contains(t, output, "├── user/")
	assert.Contains(t, output, "└── agent/")
	assert.Contains(t, output, "resources/VikingSpeed/")
	assert.Contains(t, output, "user/memories/")
}

func TestTreeWithURI(t *testing.T) {
	// Create buffers to capture output
	var outBuf, errBuf bytes.Buffer

	// Create the command
	cmd := treeCmd()
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{"viking://resources"})

	// Run the command
	err := cmd.Execute()

	// Check error
	assert.NoError(t, err)

	// Combine output
	output := outBuf.String() + errBuf.String()
	assert.Contains(t, output, "viking://resources")
}

func TestTreeWithLevelLimit(t *testing.T) {
	// Create buffers to capture output
	var outBuf, errBuf bytes.Buffer

	// Create the command
	cmd := treeCmd()
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{"--level-limit", "1"})

	// Run the command
	err := cmd.Execute()

	// Check error
	assert.NoError(t, err)

	// Combine output
	output := outBuf.String() + errBuf.String()
	assert.Contains(t, output, "viking://")
	assert.Contains(t, output, "├── resources/")
	// Should NOT contain deeper levels
	assert.NotContains(t, output, "resources/VikingSpeed/")
}

func TestTreeHelp(t *testing.T) {
	// Create buffers to capture output
	var outBuf, errBuf bytes.Buffer

	// Create the command
	cmd := treeCmd()
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{"--help"})

	// Run the command
	err := cmd.Execute()

	// Check error
	assert.NoError(t, err)

	// Combine output
	output := outBuf.String() + errBuf.String()
	assert.Contains(t, output, "Display a tree view")
	assert.Contains(t, output, "--level-limit")
	assert.Contains(t, output, "--output")
}
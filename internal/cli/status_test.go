package cli

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStatusCommand(t *testing.T) {
	// Create buffers to capture output
	var outBuf, errBuf bytes.Buffer

	// Create the command
	cmd := statusCmd()
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{})

	// Run the command
	err := cmd.Execute()

	// Check error
	assert.NoError(t, err)

	// Combine output (some CLI frameworks use stderr for output)
	output := outBuf.String() + errBuf.String()
	assert.Contains(t, output, "VikingSpeed server status:")
	assert.Contains(t, output, "Status: OK")
	assert.Contains(t, output, "Version: 0.2.6")
	assert.Contains(t, output, "User: default")
}

func TestStatusCommandHelp(t *testing.T) {
	// Create buffers to capture output
	var outBuf, errBuf bytes.Buffer

	// Create the command
	cmd := statusCmd()
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{"--help"})

	// Run the command
	err := cmd.Execute()

	// Check error
	assert.NoError(t, err)

	// Combine output (some CLI frameworks use stderr for output)
	output := outBuf.String() + errBuf.String()
	assert.Contains(t, output, "Check the status of the VikingSpeed server")
}
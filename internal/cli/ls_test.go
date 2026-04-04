package cli

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLSBasic(t *testing.T) {
	// Create buffers to capture output
	var outBuf, errBuf bytes.Buffer

	// Create the command
	cmd := lsCmd()
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{})

	// Run the command
	err := cmd.Execute()

	// Check error
	assert.NoError(t, err)

	// Combine output
	output := outBuf.String() + errBuf.String()
	assert.Contains(t, output, "Listing: viking://")
	assert.Contains(t, output, "resources/")
	assert.Contains(t, output, "user/")
	assert.Contains(t, output, "agent/")
}

func TestLSWithURI(t *testing.T) {
	// Create buffers to capture output
	var outBuf, errBuf bytes.Buffer

	// Create the command
	cmd := lsCmd()
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{"viking://resources"})

	// Run the command
	err := cmd.Execute()

	// Check error
	assert.NoError(t, err)

	// Combine output
	output := outBuf.String() + errBuf.String()
	assert.Contains(t, output, "Listing: viking://resources")
}

func TestLSRecursive(t *testing.T) {
	// Create buffers to capture output
	var outBuf, errBuf bytes.Buffer

	// Create the command
	cmd := lsCmd()
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{"--recursive"})

	// Run the command
	err := cmd.Execute()

	// Check error
	assert.NoError(t, err)

	// Combine output
	output := outBuf.String() + errBuf.String()
	assert.Contains(t, output, "resources/VikingSpeed/")
	assert.Contains(t, output, "resources/VikingSpeed/docs/")
}

func TestLSHelp(t *testing.T) {
	// Create buffers to capture output
	var outBuf, errBuf bytes.Buffer

	// Create the command
	cmd := lsCmd()
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{"--help"})

	// Run the command
	err := cmd.Execute()

	// Check error
	assert.NoError(t, err)

	// Combine output
	output := outBuf.String() + errBuf.String()
	assert.Contains(t, output, "List the contents of a directory")
	assert.Contains(t, output, "--simple")
	assert.Contains(t, output, "--recursive")
}
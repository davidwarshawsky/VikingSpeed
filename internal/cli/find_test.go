package cli

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFindBasic(t *testing.T) {
	// Create buffers to capture output
	var outBuf, errBuf bytes.Buffer

	// Create the command
	cmd := findCmd()
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{"vikingspeed"})

	// Run the command
	err := cmd.Execute()

	// Check error
	assert.NoError(t, err)

	// Combine output
	output := outBuf.String() + errBuf.String()
	assert.Contains(t, output, "Finding 'vikingspeed' in viking://")
	assert.Contains(t, output, "Results:")
	assert.Contains(t, output, "resources/VikingSpeed/README.md")
	assert.Contains(t, output, "score: 0.95")
}

func TestFindWithURI(t *testing.T) {
	// Create buffers to capture output
	var outBuf, errBuf bytes.Buffer

	// Create the command
	cmd := findCmd()
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{"vikingspeed", "viking://resources"})

	// Run the command
	err := cmd.Execute()

	// Check error
	assert.NoError(t, err)

	// Combine output
	output := outBuf.String() + errBuf.String()
	assert.Contains(t, output, "Finding 'vikingspeed' in viking://resources")
}

func TestFindWithNodeLimit(t *testing.T) {
	// Create buffers to capture output
	var outBuf, errBuf bytes.Buffer

	// Create the command
	cmd := findCmd()
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{"vikingspeed", "--node-limit", "2"})

	// Run the command
	err := cmd.Execute()

	// Check error
	assert.NoError(t, err)

	// Combine output
	output := outBuf.String() + errBuf.String()
	assert.Contains(t, output, "(limited to 2 results)")
}

func TestFindWithThreshold(t *testing.T) {
	// Create buffers to capture output
	var outBuf, errBuf bytes.Buffer

	// Create the command
	cmd := findCmd()
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{"vikingspeed", "--threshold", "0.9"})

	// Run the command
	err := cmd.Execute()

	// Check error
	assert.NoError(t, err)

	// Combine output
	output := outBuf.String() + errBuf.String()
	assert.Contains(t, output, "(filtered by threshold: 0.90)")
}

func TestFindHelp(t *testing.T) {
	// Create buffers to capture output
	var outBuf, errBuf bytes.Buffer

	// Create the command
	cmd := findCmd()
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{"--help"})

	// Run the command
	err := cmd.Execute()

	// Check error
	assert.NoError(t, err)

	// Combine output
	output := outBuf.String() + errBuf.String()
	assert.Contains(t, output, "Find content in the VikingSpeed filesystem")
	assert.Contains(t, output, "--node-limit")
	assert.Contains(t, output, "--threshold")
}
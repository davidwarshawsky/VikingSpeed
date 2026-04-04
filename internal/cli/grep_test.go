package cli

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGrepBasic(t *testing.T) {
	// Create buffers to capture output
	var outBuf, errBuf bytes.Buffer

	// Create the command
	cmd := grepCmd()
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{"vikingspeed"})

	// Run the command
	err := cmd.Execute()

	// Check error
	assert.NoError(t, err)

	// Combine output
	output := outBuf.String() + errBuf.String()
	assert.Contains(t, output, "Searching for pattern 'vikingspeed' in viking://")
	assert.Contains(t, output, "Results:")
	assert.Contains(t, output, "resources/VikingSpeed/README.md:5: * vikingspeed found here")
}

func TestGrepWithURI(t *testing.T) {
	// Create buffers to capture output
	var outBuf, errBuf bytes.Buffer

	// Create the command
	cmd := grepCmd()
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{"vikingspeed", "viking://resources"})

	// Run the command
	err := cmd.Execute()

	// Check error
	assert.NoError(t, err)

	// Combine output
	output := outBuf.String() + errBuf.String()
	assert.Contains(t, output, "Searching for pattern 'vikingspeed' in viking://resources")
}

func TestGrepWithExcludeURI(t *testing.T) {
	// Create buffers to capture output
	var outBuf, errBuf bytes.Buffer

	// Create the command
	cmd := grepCmd()
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{"vikingspeed", "--exclude-uri", "viking://user"})

	// Run the command
	err := cmd.Execute()

	// Check error
	assert.NoError(t, err)

	// Combine output
	output := outBuf.String() + errBuf.String()
	assert.Contains(t, output, "Excluding: viking://user")
}

func TestGrepWithIgnoreCase(t *testing.T) {
	// Create buffers to capture output
	var outBuf, errBuf bytes.Buffer

	// Create the command
	cmd := grepCmd()
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{"vikingspeed", "--ignore-case"})

	// Run the command
	err := cmd.Execute()

	// Check error
	assert.NoError(t, err)

	// Combine output
	output := outBuf.String() + errBuf.String()
	assert.Contains(t, output, "(case insensitive)")
}

func TestGrepWithNodeLimit(t *testing.T) {
	// Create buffers to capture output
	var outBuf, errBuf bytes.Buffer

	// Create the command
	cmd := grepCmd()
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

func TestGrepHelp(t *testing.T) {
	// Create buffers to capture output
	var outBuf, errBuf bytes.Buffer

	// Create the command
	cmd := grepCmd()
	cmd.SetOut(&outBuf)
	cmd.SetErr(&errBuf)
	cmd.SetArgs([]string{"--help"})

	// Run the command
	err := cmd.Execute()

	// Check error
	assert.NoError(t, err)

	// Combine output
	output := outBuf.String() + errBuf.String()
	assert.Contains(t, output, "Search for a pattern in the content")
	assert.Contains(t, output, "--exclude-uri")
	assert.Contains(t, output, "--ignore-case")
	assert.Contains(t, output, "--node-limit")
}
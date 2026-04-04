package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestDoctorCommand(t *testing.T) {
	// Test that doctor command can be created
	cmd := doctorCmd()
	if cmd == nil {
		t.Fatal("doctorCmd() returned nil")
	}
	
	if cmd.Use != "doctor" {
		t.Errorf("expected Use='doctor', got '%s'", cmd.Use)
	}
	
	if cmd.Short != "Diagnose VikingSpeed installation and dependencies" {
		t.Errorf("unexpected Short description")
	}
}

func TestDoctorCommandHelp(t *testing.T) {
	// Test that doctor command help works
	cmd := doctorCmd()
	
	// Capture output
	buf := new(bytes.Buffer)
	cmd.SetOutput(buf)
	
	// Run help
	err := cmd.Help()
	if err != nil {
		t.Fatalf("Help() failed: %v", err)
	}
	
	output := buf.String()
	if output == "" {
		t.Error("Help() produced no output")
	}
	
	// Check for expected content
	if !contains(output, "doctor") {
		t.Error("Help output doesn't contain 'doctor'")
	}
	if !contains(output, "Run diagnostic checks") {
		t.Error("Help output doesn't contain 'Run diagnostic checks'")
	}
}

func TestDoctorCommandRun(t *testing.T) {
	// Test that doctor command runs without crashing
	// (It will likely fail some checks, but that's okay for this test)
	cmd := doctorCmd()
	
	// Capture output
	buf := new(bytes.Buffer)
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	
	// Run command
	_ = cmd.RunE(cmd, []string{})
	
	// The command should run (though it might return an error due to missing config)
	// We just want to make sure it doesn't panic
	output := buf.String()
	if output == "" {
		t.Error("Command produced no output")
	}
	
	// Check for expected content
	if !contains(output, "VikingSpeed Doctor") {
		t.Error("Output doesn't contain 'VikingSpeed Doctor'")
	}
}

// Helper function to check if string contains substring
func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}
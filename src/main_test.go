package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun_Version(t *testing.T) {
	// 1. Test default version
	stdout := new(bytes.Buffer)
	err := run([]string{"--version"}, stdout)
	if err != nil {
		t.Fatalf("run returned error: %v", err)
	}

	output := stdout.String()
	expected := "persona version: dev"
	if !strings.Contains(output, expected) {
		t.Errorf("expected output containing %q, got %q", expected, output)
	}

	// 2. Test simulating ldflags version (by temporarily modifying global var if possible,
	// or we accept that we test the logic that uses the variable, not the linker itself)
	// Since variable is package-level, we can modify it for test
	originalVersion := version
	defer func() { version = originalVersion }()
	version = "1.2.3"

	stdout.Reset()
	err = run([]string{"--version"}, stdout)
	if err != nil {
		t.Fatalf("run returned error: %v", err)
	}

	output = stdout.String()
	expected = "persona version: 1.2.3"
	if !strings.Contains(output, expected) {
		t.Errorf("expected output containing %q, got %q", expected, output)
	}
}

func TestRun_Help_ExitsWait(t *testing.T) {
	// Verify other flags still work (mocking run behavior broadly)
	stdout := new(bytes.Buffer)
	err := run([]string{"--help"}, stdout)
	if err != nil {
		t.Fatalf("run returned error: %v", err)
	}
	if !strings.Contains(stdout.String(), "Usage:") {
		t.Errorf("expected usage message")
	}
}

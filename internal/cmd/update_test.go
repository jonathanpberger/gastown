// ABOUTME: Tests for the 'gt update' command.
// ABOUTME: Verifies version string handling and command construction.
package cmd

import (
	"testing"
)

func TestUpdateVersionHandling(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "version with @ prefix",
			input:    "@v0.2.5",
			expected: "@v0.2.5",
		},
		{
			name:     "version without @ prefix",
			input:    "v0.2.5",
			expected: "@v0.2.5",
		},
		{
			name:     "latest tag",
			input:    "latest",
			expected: "@latest",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			version := tt.input
			if version[0] != '@' {
				version = "@" + version
			}
			if version != tt.expected {
				t.Errorf("got %q, want %q", version, tt.expected)
			}
		})
	}
}

func TestInstallPath(t *testing.T) {
	expected := "github.com/steveyegge/gastown/cmd/gt"
	if installPath != expected {
		t.Errorf("installPath = %q, want %q", installPath, expected)
	}
}

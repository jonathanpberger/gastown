// ABOUTME: Tests for the 'gt update' command.
// ABOUTME: Verifies command configuration and module install path.
package cmd

import (
	"testing"
)

func TestUpdateCommand_ModuleInstallPath(t *testing.T) {
	expected := "github.com/steveyegge/gastown/cmd/gt@latest"
	if moduleInstallPath != expected {
		t.Errorf("moduleInstallPath = %q, want %q", moduleInstallPath, expected)
	}
}

func TestUpdateCommand_Configuration(t *testing.T) {
	if updateCmd.Use != "update" {
		t.Errorf("Use = %q, want %q", updateCmd.Use, "update")
	}
	if updateCmd.GroupID != GroupDiag {
		t.Errorf("GroupID = %q, want %q", updateCmd.GroupID, GroupDiag)
	}
	if updateCmd.Short == "" {
		t.Error("Short description should not be empty")
	}
}

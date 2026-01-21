// ABOUTME: Tests for the 'gt update' command.
// ABOUTME: Verifies command registration and basic error handling.
package cmd

import (
	"testing"
)

func TestUpdateCommandExists(t *testing.T) {
	// Verify the update command is registered with rootCmd
	found := false
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "update" {
			found = true
			break
		}
	}
	if !found {
		t.Error("update command not found in rootCmd")
	}
}

func TestUpdateCommandGroup(t *testing.T) {
	// Verify the update command is in the diagnostics group
	if updateCmd.GroupID != GroupDiag {
		t.Errorf("update command group = %q, want %q", updateCmd.GroupID, GroupDiag)
	}
}

func TestUpdateCommandExemptFromBeads(t *testing.T) {
	// Verify update is exempt from beads check
	if !beadsExemptCommands["update"] {
		t.Error("update command should be exempt from beads check")
	}
}

func TestUpdateCommandExemptFromBranchCheck(t *testing.T) {
	// Verify update is exempt from branch check
	if !branchCheckExemptCommands["update"] {
		t.Error("update command should be exempt from branch check")
	}
}

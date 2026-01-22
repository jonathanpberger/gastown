// ABOUTME: Tests for the MCP proxy manager.
// ABOUTME: Verifies proxy lifecycle management and configuration.

package mcpproxy

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewManager(t *testing.T) {
	tmpDir := t.TempDir()
	mgr := NewManager(tmpDir)

	if mgr == nil {
		t.Fatal("NewManager returned nil")
	}

	if mgr.townRoot != tmpDir {
		t.Errorf("townRoot = %q, want %q", mgr.townRoot, tmpDir)
	}

	if mgr.servers == nil {
		t.Error("servers map is nil")
	}
}

func TestManager_IsRunning_NotStarted(t *testing.T) {
	mgr := NewManager(t.TempDir())

	if mgr.IsRunning("github") {
		t.Error("IsRunning returned true for non-existent server")
	}
}

func TestManager_Status_Empty(t *testing.T) {
	mgr := NewManager(t.TempDir())

	status := mgr.Status()
	if len(status) != 0 {
		t.Errorf("Status returned %d servers, want 0", len(status))
	}
}

func TestManager_GetSSEURL_NotRunning(t *testing.T) {
	mgr := NewManager(t.TempDir())

	_, err := mgr.GetSSEURL("github")
	if err == nil {
		t.Error("GetSSEURL should return error for non-running server")
	}
}

func TestGenerateWorkspaceConfig(t *testing.T) {
	servers := map[string]string{
		"github":          "http://127.0.0.1:9876/sse",
		"chrome-devtools": "http://127.0.0.1:9877/sse",
	}

	config := GenerateWorkspaceConfig(servers)

	if len(config.MCPServers) != 2 {
		t.Errorf("MCPServers has %d entries, want 2", len(config.MCPServers))
	}

	gh, ok := config.MCPServers["github"]
	if !ok {
		t.Error("github server not found in config")
	} else {
		if gh.Type != "sse" {
			t.Errorf("github type = %q, want \"sse\"", gh.Type)
		}
		if gh.URL != "http://127.0.0.1:9876/sse" {
			t.Errorf("github URL = %q, want \"http://127.0.0.1:9876/sse\"", gh.URL)
		}
	}
}

func TestInstallWorkspaceConfig(t *testing.T) {
	tmpDir := t.TempDir()
	servers := map[string]string{
		"github": "http://127.0.0.1:9876/sse",
	}

	err := InstallWorkspaceConfig(tmpDir, servers)
	if err != nil {
		t.Fatalf("InstallWorkspaceConfig failed: %v", err)
	}

	// Check file was created
	mcpPath := filepath.Join(tmpDir, ".mcp.json")
	if _, err := os.Stat(mcpPath); os.IsNotExist(err) {
		t.Error(".mcp.json was not created")
	}

	// Calling again should not overwrite (idempotent)
	err = InstallWorkspaceConfig(tmpDir, servers)
	if err != nil {
		t.Errorf("Second InstallWorkspaceConfig failed: %v", err)
	}
}

func TestRemoveWorkspaceConfig(t *testing.T) {
	tmpDir := t.TempDir()
	mcpPath := filepath.Join(tmpDir, ".mcp.json")

	// Create the file first
	if err := os.WriteFile(mcpPath, []byte("{}"), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Remove it
	err := RemoveWorkspaceConfig(tmpDir)
	if err != nil {
		t.Fatalf("RemoveWorkspaceConfig failed: %v", err)
	}

	// Check file was removed
	if _, err := os.Stat(mcpPath); !os.IsNotExist(err) {
		t.Error(".mcp.json was not removed")
	}

	// Removing again should not error (idempotent)
	err = RemoveWorkspaceConfig(tmpDir)
	if err != nil {
		t.Errorf("Second RemoveWorkspaceConfig failed: %v", err)
	}
}

func TestIsProxyRunning_NoServer(t *testing.T) {
	// Test against a port that's unlikely to have anything listening
	// Use a high port that's probably not in use
	if IsProxyRunning(59999) {
		t.Error("IsProxyRunning returned true for port with no server")
	}
}

func TestGetSSEURLForPort(t *testing.T) {
	url := GetSSEURLForPort(9876)
	expected := "http://127.0.0.1:9876/sse"

	if url != expected {
		t.Errorf("GetSSEURLForPort(9876) = %q, want %q", url, expected)
	}
}

// ABOUTME: Tests for gt plugins <rig> command.
// ABOUTME: Tests plugin listing for specific rigs.
package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/steveyegge/gastown/internal/plugin"
)

func TestOutputPluginsJSON_EmptyList(t *testing.T) {
	var plugins []*plugin.Plugin

	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := outputPluginsJSON(plugins)

	w.Close()
	os.Stdout = old

	if err != nil {
		t.Fatalf("outputPluginsJSON failed: %v", err)
	}

	var buf bytes.Buffer
	buf.ReadFrom(r)

	var result []plugin.PluginSummary
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatalf("failed to unmarshal JSON: %v", err)
	}

	if len(result) != 0 {
		t.Errorf("expected empty array, got %d items", len(result))
	}
}

func TestOutputPluginsJSON_WithPlugins(t *testing.T) {
	plugins := []*plugin.Plugin{
		{
			Name:        "test-plugin",
			Description: "A test plugin",
			Location:    plugin.LocationRig,
			RigName:     "testrig",
			Path:        "/test/path",
			Gate:        &plugin.Gate{Type: plugin.GateCooldown, Duration: "1h"},
		},
	}

	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := outputPluginsJSON(plugins)

	w.Close()
	os.Stdout = old

	if err != nil {
		t.Fatalf("outputPluginsJSON failed: %v", err)
	}

	var buf bytes.Buffer
	buf.ReadFrom(r)

	var result []plugin.PluginSummary
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatalf("failed to unmarshal JSON: %v", err)
	}

	if len(result) != 1 {
		t.Fatalf("expected 1 plugin, got %d", len(result))
	}

	if result[0].Name != "test-plugin" {
		t.Errorf("expected name 'test-plugin', got %q", result[0].Name)
	}
	if result[0].GateType != plugin.GateCooldown {
		t.Errorf("expected gate type 'cooldown', got %q", result[0].GateType)
	}
}

func createTestWorkspace(t *testing.T) string {
	t.Helper()

	// Create temp directory as fake town root
	tmpDir, err := os.MkdirTemp("", "plugins-test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}

	// Create mayor/town.json marker file (required by workspace.Find)
	mayorDir := filepath.Join(tmpDir, "mayor")
	if err := os.MkdirAll(mayorDir, 0755); err != nil {
		t.Fatalf("failed to create mayor dir: %v", err)
	}
	townConfig := []byte(`{"name": "test-town"}`)
	if err := os.WriteFile(filepath.Join(mayorDir, "town.json"), townConfig, 0644); err != nil {
		t.Fatalf("failed to write town.json: %v", err)
	}

	return tmpDir
}

func TestRunPlugins_NonexistentRig(t *testing.T) {
	tmpDir := createTestWorkspace(t)
	defer os.RemoveAll(tmpDir)

	// Change to temp dir
	oldWd, _ := os.Getwd()
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	defer os.Chdir(oldWd)

	// Run command with nonexistent rig
	err := runPlugins(pluginsCmd, []string{"nonexistent"})

	if err == nil {
		t.Error("expected error for nonexistent rig")
	}
}

func TestRunPlugins_EmptyPluginsDir(t *testing.T) {
	tmpDir := createTestWorkspace(t)
	defer os.RemoveAll(tmpDir)

	// Create rig directory with empty plugins dir
	rigDir := filepath.Join(tmpDir, "testrig")
	if err := os.MkdirAll(filepath.Join(rigDir, "plugins"), 0755); err != nil {
		t.Fatalf("failed to create rig plugins dir: %v", err)
	}

	// Change to temp dir
	oldWd, _ := os.Getwd()
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}
	defer os.Chdir(oldWd)

	// Capture stdout
	old := os.Stdout
	_, w, _ := os.Pipe()
	os.Stdout = w

	pluginsJSON = false
	err := runPlugins(pluginsCmd, []string{"testrig"})

	w.Close()
	os.Stdout = old

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

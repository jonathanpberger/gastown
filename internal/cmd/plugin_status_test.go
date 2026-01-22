// ABOUTME: Tests for gt plugin status <name> command.
// ABOUTME: Tests plugin status output and gate state detection.
package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/steveyegge/gastown/internal/plugin"
)

func TestOutputPluginStatusJSON(t *testing.T) {
	p := &plugin.Plugin{
		Name:        "test-plugin",
		Description: "A test plugin",
		Location:    plugin.LocationRig,
		RigName:     "testrig",
		Path:        "/test/path",
		Gate:        &plugin.Gate{Type: plugin.GateCooldown, Duration: "1h"},
	}

	lastRun := &plugin.PluginRunBead{
		ID:        "test-run-1",
		CreatedAt: time.Now().Add(-30 * time.Minute),
		Result:    plugin.ResultSuccess,
	}

	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := outputPluginStatusJSON(p, plugin.GateCooldown, false, "ran 1 time(s) within 1h cooldown", lastRun, "30m")

	w.Close()
	os.Stdout = old

	if err != nil {
		t.Fatalf("outputPluginStatusJSON failed: %v", err)
	}

	var buf bytes.Buffer
	buf.ReadFrom(r)

	var result PluginStatus
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatalf("failed to unmarshal JSON: %v", err)
	}

	if result.Name != "test-plugin" {
		t.Errorf("expected name 'test-plugin', got %q", result.Name)
	}
	if result.GateType != "cooldown" {
		t.Errorf("expected gate type 'cooldown', got %q", result.GateType)
	}
	if result.GateOpen {
		t.Error("expected gate to be closed")
	}
	if result.CooldownRemaining != "30m" {
		t.Errorf("expected cooldown remaining '30m', got %q", result.CooldownRemaining)
	}
	if result.LastRun == nil {
		t.Fatal("expected last run to be non-nil")
	}
	if result.LastRun.Result != "success" {
		t.Errorf("expected last run result 'success', got %q", result.LastRun.Result)
	}
}

func TestOutputPluginStatusJSON_NoLastRun(t *testing.T) {
	p := &plugin.Plugin{
		Name:     "test-plugin",
		Location: plugin.LocationTown,
		Path:     "/test/path",
	}

	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := outputPluginStatusJSON(p, plugin.GateManual, false, "manual trigger only", nil, "")

	w.Close()
	os.Stdout = old

	if err != nil {
		t.Fatalf("outputPluginStatusJSON failed: %v", err)
	}

	var buf bytes.Buffer
	buf.ReadFrom(r)

	var result PluginStatus
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatalf("failed to unmarshal JSON: %v", err)
	}

	if result.LastRun != nil {
		t.Error("expected last run to be nil")
	}
	if result.GateReason != "manual trigger only" {
		t.Errorf("expected gate reason 'manual trigger only', got %q", result.GateReason)
	}
}

func TestOutputPluginStatusJSON_OpenGate(t *testing.T) {
	p := &plugin.Plugin{
		Name:     "test-plugin",
		Location: plugin.LocationRig,
		RigName:  "testrig",
		Path:     "/test/path",
		Gate:     &plugin.Gate{Type: plugin.GateCooldown, Duration: "1h"},
	}

	// Last run was more than 1h ago, gate should be open
	lastRun := &plugin.PluginRunBead{
		ID:        "test-run-1",
		CreatedAt: time.Now().Add(-2 * time.Hour),
		Result:    plugin.ResultSuccess,
	}

	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	err := outputPluginStatusJSON(p, plugin.GateCooldown, true, "", lastRun, "")

	w.Close()
	os.Stdout = old

	if err != nil {
		t.Fatalf("outputPluginStatusJSON failed: %v", err)
	}

	var buf bytes.Buffer
	buf.ReadFrom(r)

	var result PluginStatus
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatalf("failed to unmarshal JSON: %v", err)
	}

	if !result.GateOpen {
		t.Error("expected gate to be open")
	}
	if result.GateReason != "" {
		t.Errorf("expected empty gate reason, got %q", result.GateReason)
	}
}

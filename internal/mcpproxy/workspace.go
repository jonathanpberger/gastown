// ABOUTME: Workspace configuration for shared MCP servers.
// ABOUTME: Installs .mcp.json files to Claude workspaces pointing to shared proxies.

package mcpproxy

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// MCPConfig represents the .mcp.json file format.
type MCPConfig struct {
	MCPServers map[string]MCPServerEntry `json:"mcpServers"`
}

// MCPServerEntry represents a single MCP server configuration.
type MCPServerEntry struct {
	Type string `json:"type"`
	URL  string `json:"url,omitempty"`
}

// GenerateWorkspaceConfig generates an MCP config pointing to shared proxies.
func GenerateWorkspaceConfig(servers map[string]string) *MCPConfig {
	config := &MCPConfig{
		MCPServers: make(map[string]MCPServerEntry),
	}

	for name, url := range servers {
		config.MCPServers[name] = MCPServerEntry{
			Type: "sse",
			URL:  url,
		}
	}

	return config
}

// InstallWorkspaceConfig installs the .mcp.json file to a workspace directory.
// This configures Claude to use shared MCP proxies instead of spawning containers.
func InstallWorkspaceConfig(workDir string, servers map[string]string) error {
	config := GenerateWorkspaceConfig(servers)

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling config: %w", err)
	}

	mcpPath := filepath.Join(workDir, ".mcp.json")

	// Check if file already exists
	if _, err := os.Stat(mcpPath); err == nil {
		// File exists - don't overwrite to preserve any custom config
		return nil
	}

	if err := os.WriteFile(mcpPath, data, 0644); err != nil {
		return fmt.Errorf("writing .mcp.json: %w", err)
	}

	return nil
}

// RemoveWorkspaceConfig removes the .mcp.json file from a workspace directory.
func RemoveWorkspaceConfig(workDir string) error {
	mcpPath := filepath.Join(workDir, ".mcp.json")
	if err := os.Remove(mcpPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("removing .mcp.json: %w", err)
	}
	return nil
}

// GetProxyURLs returns a map of server names to their SSE URLs.
func GetProxyURLs(manager *Manager) map[string]string {
	status := manager.Status()
	urls := make(map[string]string)

	for name, s := range status {
		if s.Running {
			urls[name] = fmt.Sprintf("http://127.0.0.1:%d/sse", s.Port)
		}
	}

	return urls
}

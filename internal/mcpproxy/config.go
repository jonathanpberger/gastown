// ABOUTME: Default configuration for shared MCP servers.
// ABOUTME: Defines which MCP servers should be shared across Claude sessions.

package mcpproxy

import (
	"fmt"
	"net"
	"os"
	"time"
)

const (
	// DefaultGitHubPort is the default port for the shared GitHub MCP proxy.
	DefaultGitHubPort = 9876

	// DefaultChromePort is the default port for the shared Chrome DevTools MCP proxy.
	DefaultChromePort = 9877
)

// DefaultServers returns the default shared MCP server configurations.
// These servers will be shared across all Claude sessions in the town.
func DefaultServers() []*ServerConfig {
	servers := []*ServerConfig{}

	// GitHub MCP server - if PAT is available
	if pat := os.Getenv("GITHUB_PERSONAL_ACCESS_TOKEN"); pat != "" {
		servers = append(servers, &ServerConfig{
			Name:    "github",
			Command: "docker",
			Args: []string{
				"run", "-i", "--rm",
				"-e", "GITHUB_PERSONAL_ACCESS_TOKEN",
				"ghcr.io/github/github-mcp-server",
			},
			Env:  []string{"GITHUB_PERSONAL_ACCESS_TOKEN=" + pat},
			Port: DefaultGitHubPort,
		})
	}

	// Chrome DevTools MCP server
	servers = append(servers, &ServerConfig{
		Name:    "chrome-devtools",
		Command: "npx",
		Args:    []string{"chrome-devtools-mcp@latest"},
		Port:    DefaultChromePort,
	})

	return servers
}

// GitHubServer returns a ServerConfig for the GitHub MCP server.
func GitHubServer(pat string, port int) *ServerConfig {
	return &ServerConfig{
		Name:    "github",
		Command: "docker",
		Args: []string{
			"run", "-i", "--rm",
			"-e", "GITHUB_PERSONAL_ACCESS_TOKEN",
			"ghcr.io/github/github-mcp-server",
		},
		Env:  []string{"GITHUB_PERSONAL_ACCESS_TOKEN=" + pat},
		Port: port,
	}
}

// ChromeDevToolsServer returns a ServerConfig for the Chrome DevTools MCP server.
func ChromeDevToolsServer(port int) *ServerConfig {
	return &ServerConfig{
		Name:    "chrome-devtools",
		Command: "npx",
		Args:    []string{"chrome-devtools-mcp@latest"},
		Port:    port,
	}
}

// IsProxyRunning checks if a proxy is running on the given port.
func IsProxyRunning(port int) bool {
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 100*time.Millisecond)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

// GetSSEURLForPort returns the SSE URL for a proxy running on the given port.
func GetSSEURLForPort(port int) string {
	return fmt.Sprintf("http://127.0.0.1:%d/sse", port)
}

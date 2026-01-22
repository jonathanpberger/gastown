// ABOUTME: Manages shared MCP server proxies for Claude sessions.
// ABOUTME: Reduces memory by sharing containers instead of spawning per-session.

package mcpproxy

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"syscall"
	"time"
)

// ServerConfig defines configuration for a shared MCP server.
type ServerConfig struct {
	Name    string   // Server name (e.g., "github")
	Command string   // Command to run (e.g., "docker")
	Args    []string // Command arguments
	Env     []string // Environment variables
	Port    int      // Port for the SSE proxy
}

// Manager manages shared MCP server proxies.
type Manager struct {
	townRoot string
	logger   *log.Logger
	servers  map[string]*serverProcess
	mu       sync.Mutex
}

// serverProcess tracks a running MCP proxy process.
type serverProcess struct {
	config  *ServerConfig
	cmd     *exec.Cmd
	cancel  context.CancelFunc
	started time.Time
}

// NewManager creates a new MCP proxy manager.
func NewManager(townRoot string) *Manager {
	return &Manager{
		townRoot: townRoot,
		servers:  make(map[string]*serverProcess),
	}
}

// SetLogger sets the logger for the manager.
func (m *Manager) SetLogger(logger *log.Logger) {
	m.logger = logger
}

func (m *Manager) log(format string, args ...interface{}) {
	if m.logger != nil {
		m.logger.Printf("[mcpproxy] "+format, args...)
	}
}

// Start starts a shared MCP server proxy.
func (m *Manager) Start(config *ServerConfig) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check if already running
	if proc, ok := m.servers[config.Name]; ok {
		if proc.cmd != nil && proc.cmd.Process != nil {
			// Check if process is still alive
			if err := proc.cmd.Process.Signal(syscall.Signal(0)); err == nil {
				return fmt.Errorf("server %s is already running", config.Name)
			}
			// Process is dead, clean up
			delete(m.servers, config.Name)
		}
	}

	// Create context for cancellation
	ctx, cancel := context.WithCancel(context.Background())

	// Build mcp-proxy command
	// npx mcp-proxy --port PORT --host 127.0.0.1 -- COMMAND ARGS...
	args := []string{
		"mcp-proxy",
		"--port", strconv.Itoa(config.Port),
		"--host", "127.0.0.1",
		"--",
		config.Command,
	}
	args = append(args, config.Args...)

	cmd := exec.CommandContext(ctx, "npx", args...)
	cmd.Env = append(os.Environ(), config.Env...)

	// Create log file for this server
	logDir := filepath.Join(m.townRoot, "daemon", "mcpproxy")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		cancel()
		return fmt.Errorf("creating log directory: %w", err)
	}

	logFile, err := os.OpenFile(
		filepath.Join(logDir, config.Name+".log"),
		os.O_CREATE|os.O_APPEND|os.O_WRONLY,
		0600,
	)
	if err != nil {
		cancel()
		return fmt.Errorf("creating log file: %w", err)
	}

	cmd.Stdout = logFile
	cmd.Stderr = logFile

	// Start the proxy
	if err := cmd.Start(); err != nil {
		cancel()
		logFile.Close()
		return fmt.Errorf("starting proxy: %w", err)
	}

	// Store process info
	m.servers[config.Name] = &serverProcess{
		config:  config,
		cmd:     cmd,
		cancel:  cancel,
		started: time.Now(),
	}

	m.log("Started MCP proxy for %s on port %d (PID %d)", config.Name, config.Port, cmd.Process.Pid)

	// Write PID file
	pidFile := filepath.Join(logDir, config.Name+".pid")
	if err := os.WriteFile(pidFile, []byte(strconv.Itoa(cmd.Process.Pid)), 0644); err != nil {
		m.log("Warning: failed to write PID file: %v", err)
	}

	// Start goroutine to wait for process and clean up
	go func() {
		_ = cmd.Wait()
		logFile.Close()
		m.mu.Lock()
		delete(m.servers, config.Name)
		_ = os.Remove(pidFile)
		m.mu.Unlock()
		m.log("MCP proxy for %s exited", config.Name)
	}()

	return nil
}

// Stop stops a running MCP server proxy.
func (m *Manager) Stop(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	proc, ok := m.servers[name]
	if !ok {
		return fmt.Errorf("server %s is not running", name)
	}

	proc.cancel()
	delete(m.servers, name)

	m.log("Stopped MCP proxy for %s", name)
	return nil
}

// StopAll stops all running MCP server proxies.
func (m *Manager) StopAll() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for name, proc := range m.servers {
		proc.cancel()
		m.log("Stopped MCP proxy for %s", name)
	}
	m.servers = make(map[string]*serverProcess)
}

// IsRunning checks if a server proxy is running.
func (m *Manager) IsRunning(name string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	proc, ok := m.servers[name]
	if !ok {
		return false
	}

	if proc.cmd == nil || proc.cmd.Process == nil {
		return false
	}

	// Check if process is still alive
	return proc.cmd.Process.Signal(syscall.Signal(0)) == nil
}

// GetSSEURL returns the SSE URL for a running server.
func (m *Manager) GetSSEURL(name string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	proc, ok := m.servers[name]
	if !ok {
		return "", fmt.Errorf("server %s is not running", name)
	}

	return fmt.Sprintf("http://127.0.0.1:%d/sse", proc.config.Port), nil
}

// Status returns status information for all servers.
func (m *Manager) Status() map[string]ServerStatus {
	m.mu.Lock()
	defer m.mu.Unlock()

	status := make(map[string]ServerStatus)
	for name, proc := range m.servers {
		running := false
		pid := 0
		if proc.cmd != nil && proc.cmd.Process != nil {
			if proc.cmd.Process.Signal(syscall.Signal(0)) == nil {
				running = true
				pid = proc.cmd.Process.Pid
			}
		}
		status[name] = ServerStatus{
			Name:    name,
			Running: running,
			PID:     pid,
			Port:    proc.config.Port,
			Started: proc.started,
		}
	}
	return status
}

// ServerStatus contains status information for a server.
type ServerStatus struct {
	Name    string
	Running bool
	PID     int
	Port    int
	Started time.Time
}

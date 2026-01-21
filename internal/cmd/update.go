// ABOUTME: Provides the 'gt update' command to update the gt binary via go install.
// ABOUTME: Wraps 'go install github.com/steveyegge/gastown/cmd/gt@latest' with user-friendly output.
package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
	"github.com/steveyegge/gastown/internal/style"
	"github.com/steveyegge/gastown/internal/version"
)

const (
	// modulePath is the Go module path for the gt binary.
	modulePath = "github.com/steveyegge/gastown/cmd/gt"
)

var updateCmd = &cobra.Command{
	Use:     "update",
	GroupID: GroupDiag,
	Short:   "Update gt to the latest version",
	Long: `Update the gt binary to the latest version using go install.

This command runs 'go install github.com/steveyegge/gastown/cmd/gt@latest'
to fetch and install the newest version of gt from the repository.

Requirements:
  - Go must be installed and available in your PATH
  - Internet connection to fetch the latest version

Examples:
  gt update              # Update to latest version`,
	RunE: runUpdate,
}

func init() {
	rootCmd.AddCommand(updateCmd)
}

func runUpdate(cmd *cobra.Command, args []string) error {
	// Check if Go is available
	if _, err := exec.LookPath("go"); err != nil {
		return fmt.Errorf("go is not installed or not in PATH: %w", err)
	}

	// Show current version
	currentVersion := Version
	currentCommit := resolveCommitHash()
	fmt.Printf("%s Current version: %s", style.ArrowPrefix, currentVersion)
	if currentCommit != "" {
		fmt.Printf(" (%s)", version.ShortCommit(currentCommit))
	}
	fmt.Println()

	// Run go install
	fmt.Printf("%s Updating gt...\n", style.ArrowPrefix)

	installCmd := exec.Command("go", "install", modulePath+"@latest")
	installCmd.Env = os.Environ()

	// Capture output for error reporting
	output, err := installCmd.CombinedOutput()
	if err != nil {
		outputStr := strings.TrimSpace(string(output))
		if outputStr != "" {
			return fmt.Errorf("go install failed: %s", outputStr)
		}
		return fmt.Errorf("go install failed: %w", err)
	}

	// Show success
	fmt.Printf("%s Updated successfully!\n", style.SuccessPrefix)
	fmt.Printf("\n   Run %s to see the new version.\n", style.Dim.Render("gt version"))

	return nil
}

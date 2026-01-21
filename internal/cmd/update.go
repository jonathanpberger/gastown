// ABOUTME: Provides the 'gt update' command to update the gt binary.
// ABOUTME: Wraps 'go install' to fetch and install the latest version.
package cmd

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
)

const (
	// installPath is the Go module path for the gt command.
	installPath = "github.com/steveyegge/gastown/cmd/gt"
)

var updateCmd = &cobra.Command{
	Use:     "update",
	GroupID: GroupDiag,
	Short:   "Update gt to the latest version",
	Long: `Update gt to the latest version using go install.

This command runs 'go install github.com/steveyegge/gastown/cmd/gt@latest'
to fetch and install the newest version of gt.

Requires Go to be installed and available in your PATH.

Examples:
  gt update           # Update to latest version
  gt update @v0.2.5   # Update to specific version`,
	Args: cobra.MaximumNArgs(1),
	RunE: runUpdate,
}

func init() {
	rootCmd.AddCommand(updateCmd)
}

func runUpdate(cmd *cobra.Command, args []string) error {
	version := "@latest"
	if len(args) > 0 {
		version = args[0]
		// Ensure version starts with @
		if version[0] != '@' {
			version = "@" + version
		}
	}

	installTarget := installPath + version
	fmt.Printf("Updating gt: go install %s\n", installTarget)

	goCmd := exec.Command("go", "install", installTarget)
	goCmd.Stdout = os.Stdout
	goCmd.Stderr = os.Stderr

	if err := goCmd.Run(); err != nil {
		return fmt.Errorf("update failed: %w", err)
	}

	fmt.Println("Update complete. Run 'gt version' to verify.")
	return nil
}

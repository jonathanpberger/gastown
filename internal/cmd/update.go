// ABOUTME: Provides the 'gt update' command to update the binary via go install.
// ABOUTME: Wraps 'go install github.com/steveyegge/gastown/cmd/gt@latest'.
package cmd

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
)

const moduleInstallPath = "github.com/steveyegge/gastown/cmd/gt@latest"

var updateCmd = &cobra.Command{
	Use:     "update",
	GroupID: GroupDiag,
	Short:   "Update gt to the latest version",
	Long: `Update the gt binary to the latest version using go install.

This command runs: go install github.com/steveyegge/gastown/cmd/gt@latest

Requires Go to be installed and available in your PATH.

Examples:
  gt update     # Update to latest version`,
	RunE: runUpdate,
}

func init() {
	rootCmd.AddCommand(updateCmd)
}

func runUpdate(cmd *cobra.Command, args []string) error {
	fmt.Println("Updating gt to the latest version...")

	goCmd := exec.Command("go", "install", moduleInstallPath)
	goCmd.Stdout = os.Stdout
	goCmd.Stderr = os.Stderr

	if err := goCmd.Run(); err != nil {
		return fmt.Errorf("failed to update: %w", err)
	}

	fmt.Println("Update complete. Run 'gt version' to see the new version.")
	return nil
}

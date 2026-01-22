// ABOUTME: CLI command to list plugins for a specific rig.
// ABOUTME: Provides gt plugins <rig> for simple directory scanning of rig-level plugins.
package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/spf13/cobra"
	"github.com/steveyegge/gastown/internal/plugin"
	"github.com/steveyegge/gastown/internal/style"
	"github.com/steveyegge/gastown/internal/workspace"
)

var (
	pluginsJSON bool
)

var pluginsCmd = &cobra.Command{
	Use:     "plugins <rig>",
	GroupID: GroupConfig,
	Short:   "List plugins for a rig",
	Long: `List plugins in a specific rig's plugins directory.

Scans <rig>/plugins/ and lists all discovered plugins.

Examples:
  gt plugins gastown           # List plugins in gastown rig
  gt plugins beads --json      # JSON output`,
	Args: cobra.ExactArgs(1),
	RunE: runPlugins,
}

func init() {
	pluginsCmd.Flags().BoolVar(&pluginsJSON, "json", false, "Output as JSON")
	rootCmd.AddCommand(pluginsCmd)
}

func runPlugins(cmd *cobra.Command, args []string) error {
	rigName := args[0]

	townRoot, err := workspace.FindFromCwdOrError()
	if err != nil {
		return fmt.Errorf("not in a Gas Town workspace: %w", err)
	}

	// Check if rig exists
	rigDir := filepath.Join(townRoot, rigName)
	if info, err := os.Stat(rigDir); err != nil || !info.IsDir() {
		return fmt.Errorf("rig not found: %s", rigName)
	}

	// Create scanner for just this rig
	scanner := plugin.NewScanner(townRoot, []string{rigName})
	plugins, err := scanner.DiscoverAll()
	if err != nil {
		return fmt.Errorf("discovering plugins: %w", err)
	}

	// Filter to only rig-level plugins (exclude town-level)
	rigPlugins := make([]*plugin.Plugin, 0)
	for _, p := range plugins {
		if p.Location == plugin.LocationRig && p.RigName == rigName {
			rigPlugins = append(rigPlugins, p)
		}
	}

	// Sort by name
	sort.Slice(rigPlugins, func(i, j int) bool {
		return rigPlugins[i].Name < rigPlugins[j].Name
	})

	if pluginsJSON {
		return outputPluginsJSON(rigPlugins)
	}

	return outputPluginsText(rigPlugins, rigName, townRoot)
}

func outputPluginsJSON(plugins []*plugin.Plugin) error {
	summaries := make([]plugin.PluginSummary, len(plugins))
	for i, p := range plugins {
		summaries[i] = p.Summary()
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(summaries)
}

func outputPluginsText(plugins []*plugin.Plugin, rigName string, townRoot string) error {
	pluginsDir := filepath.Join(townRoot, rigName, "plugins")

	if len(plugins) == 0 {
		fmt.Printf("%s No plugins in %s\n", style.Dim.Render("○"), rigName)
		fmt.Printf("\n  Plugin directory: %s/\n", pluginsDir)
		fmt.Printf("\n  Create a plugin by adding a directory with plugin.md\n")
		return nil
	}

	fmt.Printf("%s %d plugin(s) in %s\n\n", style.Success.Render("●"), len(plugins), rigName)

	for _, p := range plugins {
		gateType := "manual"
		if p.Gate != nil && p.Gate.Type != "" {
			gateType = string(p.Gate.Type)
		}

		desc := p.Description
		if len(desc) > 50 {
			desc = desc[:47] + "..."
		}

		fmt.Printf("  %s %s\n", style.Bold.Render(p.Name), style.Dim.Render(fmt.Sprintf("[%s]", gateType)))
		if desc != "" {
			fmt.Printf("    %s\n", style.Dim.Render(desc))
		}
	}

	return nil
}

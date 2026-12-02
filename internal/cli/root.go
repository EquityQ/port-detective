// Package cli implements the terminal interface for port-detective with Cobra.
//
// Design principles:
//   - Keep output restrained with section titles, aligned tables, and simple separators.
//   - Honor NO_COLOR and disable colors when output is redirected or not a TTY.
//   - Support clean, undecorated JSON output for every subcommand.
//
// This package handles data retrieval and presentation; probes live in internal/core.
package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/EquityQ/port-detective/internal/core"
	"github.com/EquityQ/port-detective/internal/fingerprint"
	"github.com/EquityQ/port-detective/internal/version"
	"github.com/spf13/cobra"
)

type options struct {
	jsonOutput bool
	inspector  *core.Inspector
}

// NewRootCommand creates the root CLI command using the registered global detector.
func NewRootCommand() *cobra.Command {
	return NewRootCommandWithInspector(nil)
}

// NewRootCommandWithInspector creates the root CLI command bound to inspector.
func NewRootCommandWithInspector(inspector *core.Inspector) *cobra.Command {
	opts := &options{inspector: inspector}

	root := &cobra.Command{
		Use:     "port-detective",
		Aliases: []string{shortCommandName},
		Version: version.Value,
		Short:   "Local Port Detective and Process Diagnostic Tool",
		Long: strings.Join([]string{
			"port-detective (alias: pdv) —— Local Port Detective & Process Diagnostic CLI",
			"",
			"Instantly inspect ports, detect owning processes, identify project frameworks,",
			"and safely release the processes holding them.",
			"Native MCP server support for AI Agents (Claude Code / Cursor / Windsurf).",
		}, "\n"),
		Example: strings.Join([]string{
			"  pdv check 3000                 Inspect TCP port 3000 (short: pdv c 3000)",
			"  pdv scan                       Scan default dev ports (short: pdv s)",
			"  pdv kill 3000 --dry-run        Preview releasing port 3000 (short: pdv k 3000 --dry-run)",
			"  pdv clean --dry-run            Preview cleaning current project ports",
			"  pdv check ?                    Show help for a specific command",
		}, "\n"),
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.PersistentFlags().BoolVar(&opts.jsonOutput, "json", false, "output machine-readable JSON")
	root.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error { return usageError(err) })

	root.AddCommand(
		newCheckCommand(opts),
		newScanCommand(opts),
		newKillCommand(opts),
		newCleanCommand(opts),
		newWaitCommand(opts),
		newFindFreeCommand(opts),
		newDoctorCommand(opts),
		newUpdateCommand(opts),
		newMCPCommand(opts),
	)
	root.AddCommand(newCompletionCommand(root))
	root.InitDefaultHelpCmd()
	for _, sub := range root.Commands() {
		if sub.Name() == "help" {
			sub.Aliases = append([]string(nil), helpCommandAliases...)
			break
		}
	}
	root.InitDefaultHelpFlag()
	if helpFlag := root.Flags().Lookup("help"); helpFlag != nil {
		helpFlag.Usage = "help for port-detective (also: ?, /?, -?)"
	}
	root.SetUsageTemplate(cliUsageTemplate)
	return root
}

func Execute() {
	ExecuteWithInspector(core.NewInspector(fingerprint.DetectProject))
}

// ExecuteWithInspector runs the CLI with an explicitly injected Inspector.
func ExecuteWithInspector(inspector *core.Inspector) {
	root := NewRootCommandWithInspector(inspector)
	root.SetArgs(normalizeHelpArgs(os.Args[1:]))
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	root.SetContext(ctx)
	if code := executeCommand(root); code != 0 {
		os.Exit(code)
	}
}

// newCompletionCommand generates shell completion scripts without requiring a
// separate installation-time tool.
func newCompletionCommand(root *cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "completion <bash|zsh|fish|powershell>",
		Aliases: []string{"comp"},
		Short:   "Generate a shell completion script",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 {
				return fmt.Errorf("a shell is required: bash, zsh, fish, or powershell")
			}
			switch strings.ToLower(args[0]) {
			case "bash", "zsh", "fish", "powershell":
				return nil
			default:
				return fmt.Errorf("unsupported shell %q: choose bash, zsh, fish, or powershell", args[0])
			}
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			shell := strings.ToLower(args[0])
			out := stdout(cmd)
			var err error
			switch shell {
			case "bash":
				err = root.GenBashCompletionV2(out, true)
			case "zsh":
				err = root.GenZshCompletion(out)
			case "fish":
				err = root.GenFishCompletion(out, true)
			case "powershell":
				err = root.GenPowerShellCompletion(out)
			default:
				return fmt.Errorf("unreachable shell %q", args[0])
			}
			if err != nil {
				return err
			}
			return writeAliasCompletion(out, shell)
		},
	}
	return cmd
}

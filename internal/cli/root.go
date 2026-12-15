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
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/EquityQ/port-detective/internal/core"
	"github.com/EquityQ/port-detective/internal/fingerprint"
	"github.com/EquityQ/port-detective/internal/mcpserver"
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

// newMCPCommand starts the MCP Stdio server.
func newMCPCommand(opts *options) *cobra.Command {
	return &cobra.Command{
		Use:   "mcp",
		Short: "Start the MCP Stdio server",
		Long: strings.Join([]string{
			"Start the Model Context Protocol server over Stdio.",
			"",
			"The server communicates over standard input/output and registers:",
			"  inspect_port           inspect one port and its owning process",
			"  scan_dev_ports         scan DefaultDevPorts, explicit ports, or presets",
			"  free_port              release a port (dry_run=true by default)",
			"  clean_current_project  clean listeners for the current project",
			"  find_free_port         find a currently bindable loopback TCP port",
			"  wait_for_port          wait until a port becomes open or free",
			"  doctor                 diagnose binary, project path, and visibility",
			"",
			"Stdout is reserved for protocol messages; diagnostics go to stderr.",
		}, "\n"),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if opts.jsonOutput {
				return writeJSON(stdout(cmd), mcpserver.Describe())
			}

			perr := newPalette(os.Stderr)
			fmt.Fprintf(os.Stderr, "%s port-detective MCP Stdio server started; waiting for a client...\n",
				perr.paint(perr.dim, "·"))
			fmt.Fprintf(os.Stderr, "  Registered tools: inspect_port / scan_dev_ports / free_port / clean_current_project / find_free_port / wait_for_port / doctor\n")

			ctx, cancel := mcpserver.WaitForSignal(cmd.Context())
			defer cancel()

			if err := mcpserver.RunStdioServerWithInspector(ctx, opts.inspector); err != nil {
				return fmt.Errorf("MCP server exited unexpectedly: %w", err)
			}
			return nil
		},
	}
}

// commandError gives scripts stable exit codes while preserving wrapped causes.
type commandError struct {
	code   string
	status int
	err    error
}

func (e *commandError) Error() string { return e.err.Error() }
func (e *commandError) Unwrap() error { return e.err }

func usageError(err error) error {
	return &commandError{code: "invalid_arguments", status: 2, err: err}
}

func commandFailure(code string, status int, format string, args ...any) error {
	return &commandError{code: code, status: status, err: fmt.Errorf(format, args...)}
}

// executeCommand keeps errors on stderr, including when stdout contains an array
// or a watch stream. Successful output contracts are therefore unchanged.
func executeCommand(root *cobra.Command) int {
	cmd, err := root.ExecuteC()
	if err == nil {
		return 0
	}
	code, status := "operation_failed", 1
	var typed *commandError
	switch {
	case errors.As(err, &typed):
		code, status = typed.code, typed.status
	case errors.Is(err, context.DeadlineExceeded):
		code, status = "timeout", 3
	case errors.Is(err, context.Canceled):
		code, status = "canceled", 130
	case strings.HasPrefix(err.Error(), "unknown command"), strings.HasPrefix(err.Error(), "accepts "):
		code, status = "invalid_arguments", 2
	}
	jsonOutput, _ := root.PersistentFlags().GetBool("json")
	if cmd == nil {
		cmd = root
	}
	if jsonOutput {
		_ = writeJSON(cmd.ErrOrStderr(), map[string]any{"error": map[string]any{"code": code, "message": err.Error(), "exit_status": status}})
	} else {
		p := newPalette(cmd.ErrOrStderr())
		fmt.Fprintf(cmd.ErrOrStderr(), "%s %v\n", p.paint(p.warn, "Error:"), err)
		if code == "invalid_arguments" {
			target := invokedCommandName()
			if cmd.HasParent() {
				target = target + " " + cmd.Name()
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "%s\n", p.paint(p.dim, fmt.Sprintf("Run '%s ?' or '%s --help' to view available commands and usage.", target, target)))
		}
	}
	return status
}

func parsePort(s string) (int, error) {
	port, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0, usageError(fmt.Errorf("port %q is not a valid number", s))
	}
	if port < 1 || port > 65535 {
		return 0, usageError(fmt.Errorf("port %d is outside the valid range 1-65535", port))
	}
	return port, nil
}

func parsePortsList(s string) ([]int, error) {
	ports, err := core.ParsePortsList(s)
	if err != nil {
		return nil, usageError(err)
	}
	if len(ports) == 0 {
		return nil, usageError(fmt.Errorf("no valid ports were provided"))
	}
	return ports, nil
}

func confirm(ctx context.Context, in io.Reader) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	// Arbitrary readers cannot be interrupted safely. A buffered result lets the
	// input goroutine finish once its owner closes the reader, even after cancel.
	result := make(chan bool, 1)
	go func() {
		var answer string
		if _, err := fmt.Fscanln(in, &answer); err != nil {
			result <- false
			return
		}
		answer = strings.TrimSpace(strings.ToLower(answer))
		result <- answer == "y" || answer == "yes"
	}()
	select {
	case <-ctx.Done():
		return false, ctx.Err()
	case confirmed := <-result:
		if err := ctx.Err(); err != nil {
			return false, err
		}
		return confirmed, nil
	}
}

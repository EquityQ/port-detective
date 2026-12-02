package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

const (
	canonicalCommandName = "port-detective"
	shortCommandName     = "pdv"
	invokedAsEnvVar      = "PORT_DETECTIVE_INVOKED_AS"
)

var (
	helpCommandAliases = []string{"?", "/?", "？", "/h", "/help", "h"}

	// valueTakingFlags lists CLI flags that consume the next argument as a value
	// so question-mark normalization does not rewrite legitimate flag values.
	valueTakingFlags = map[string]bool{
		"--ports":      true,
		"--preset":     true,
		"--project":    true,
		"--protocol":   true,
		"--interval":   true,
		"--timeout":    true,
		"--state":      true,
		"--from":       true,
		"--to":         true,
		"--preview-id": true,
		"--to-version": true,
	}
)

func init() {
	cobra.AddTemplateFunc("primaryCmd", invokedCommandName)
	cobra.AddTemplateFunc("altCmd", alternateCommandName)
	cobra.AddTemplateFunc("cmdAliasesLabel", formatCommandAliases)
	cobra.AddTemplateFunc("useLineForDisplay", displayUseLine)
}

func normalizeCommandName(raw string) string {
	base := strings.TrimSpace(raw)
	if base == "" {
		return canonicalCommandName
	}
	// Normalize both Windows and POSIX path separators so behavior is identical
	// across platforms and unit tests.
	if idx := strings.LastIndexAny(base, `/\`); idx >= 0 {
		base = base[idx+1:]
	}
	ext := strings.ToLower(filepath.Ext(base))
	switch ext {
	case ".exe", ".cmd", ".bat", ".ps1", ".js", ".cjs", ".mjs":
		base = base[:len(base)-len(ext)]
	}
	if strings.EqualFold(base, shortCommandName) {
		return shortCommandName
	}
	return canonicalCommandName
}

func invokedCommandName() string {
	if envName := strings.TrimSpace(os.Getenv(invokedAsEnvVar)); envName != "" {
		return normalizeCommandName(envName)
	}
	if len(os.Args) > 0 {
		return normalizeCommandName(os.Args[0])
	}
	return canonicalCommandName
}

func alternateCommandName() string {
	if invokedCommandName() == shortCommandName {
		return canonicalCommandName
	}
	return shortCommandName
}

func formatCommandAliases(cmd *cobra.Command) string {
	if cmd == nil || len(cmd.Aliases) == 0 {
		return ""
	}
	if cmd.Name() == "help" {
		return "(?, /?, h)"
	}
	return "(" + strings.Join(cmd.Aliases, ", ") + ")"
}

func displayUseLine(cmd *cobra.Command) string {
	line := cmd.UseLine()
	primary := invokedCommandName()
	if primary != canonicalCommandName && strings.HasPrefix(line, canonicalCommandName+" ") {
		return primary + line[len(canonicalCommandName):]
	}
	return line
}

func isQuestionHelpToken(arg string) bool {
	switch strings.ToLower(strings.TrimSpace(arg)) {
	case "?", "/?", "-?", "？", "/h", "/help":
		return true
	default:
		return false
	}
}

// normalizeHelpArgs translates cmd/terminal help tokens (?, /?, -?, full-width ？,
// /h, /help) into standard Cobra help arguments before flag parsing, while leaving
// values after "--" or value-taking flags untouched.
func normalizeHelpArgs(args []string) []string {
	if len(args) == 0 {
		return args
	}

	if isQuestionHelpToken(args[0]) {
		if len(args) == 1 || isQuestionHelpToken(args[1]) {
			return []string{"--help"}
		}
		out := make([]string, len(args))
		out[0] = "help"
		copy(out[1:], args[1:])
		return out
	}

	var out []string
	expectValue := false
	for i, arg := range args {
		if arg == "--" {
			break
		}
		if expectValue {
			expectValue = false
			continue
		}
		if valueTakingFlags[arg] {
			expectValue = true
			continue
		}
		if isQuestionHelpToken(arg) {
			if out == nil {
				out = make([]string, len(args))
				copy(out, args)
			}
			out[i] = "--help"
		}
	}
	if out == nil {
		return args
	}
	return out
}

const cliUsageTemplate = `Usage:{{if not .HasParent}}
  {{primaryCmd}} [command]
  {{altCmd}} [command]{{else}}{{if .Runnable}}
  {{useLineForDisplay .}}{{end}}{{if .HasAvailableSubCommands}}
  {{useLineForDisplay .}} [command]{{end}}{{end}}{{if and .HasParent (gt (len .Aliases) 0)}}

Aliases:
  {{.NameAndAliases}}{{end}}{{if .HasAvailableSubCommands}}{{$cmds := .Commands}}{{if eq (len .Groups) 0}}

Available Commands:{{range $cmds}}{{if (or .IsAvailableCommand (eq .Name "help"))}}
  {{rpad .Name .NamePadding }} {{rpad (cmdAliasesLabel .) 12}} {{.Short}}{{end}}{{end}}{{else}}{{range $group := .Groups}}

{{.Title}}{{range $cmds}}{{if (and (eq .GroupID $group.ID) (or .IsAvailableCommand (eq .Name "help")))}}
  {{rpad .Name .NamePadding }} {{rpad (cmdAliasesLabel .) 12}} {{.Short}}{{end}}{{end}}{{end}}{{if not .AllChildCommandsHaveGroup}}

Additional Commands:{{range $cmds}}{{if (and (eq .GroupID "") (or .IsAvailableCommand (eq .Name "help")))}}
  {{rpad .Name .NamePadding }} {{rpad (cmdAliasesLabel .) 12}} {{.Short}}{{end}}{{end}}{{end}}{{end}}{{end}}{{if .HasExample}}

Examples:
{{.Example}}{{end}}{{if .HasAvailableLocalFlags}}

Flags:
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableInheritedFlags}}

Global Flags:
{{.InheritedFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasHelpSubCommands}}

Additional help topics:{{range .Commands}}{{if .IsAdditionalHelpTopicCommand}}
  {{rpad .CommandPath .CommandPathPadding}} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableSubCommands}}

Use "{{if not .HasParent}}{{primaryCmd}}{{else}}{{useLineForDisplay .}}{{end}} [command] --help" or "{{if not .HasParent}}{{primaryCmd}}{{else}}{{useLineForDisplay .}}{{end}} [command] ?" for more information about a command.{{end}}
`

// writeAliasCompletion appends shell completion registration for the short "pdv" command.
func writeAliasCompletion(w io.Writer, shell string) error {
	switch shell {
	case "bash":
		_, err := fmt.Fprint(w, "\nif [[ $(type -t compopt) = \"builtin\" ]]; then\n    complete -o default -F __start_port-detective pdv\nelse\n    complete -o default -o nospace -F __start_port-detective pdv\nfi\n")
		return err
	case "zsh":
		_, err := fmt.Fprint(w, "\ncompdef _port-detective pdv\n")
		return err
	case "fish":
		_, err := fmt.Fprint(w, "\ncomplete -c pdv -w port-detective\n")
		return err
	case "powershell":
		_, err := fmt.Fprint(w, "\nRegister-ArgumentCompleter -CommandName 'pdv' -ScriptBlock ${__port_detectiveCompleterBlock}\n")
		return err
	default:
		return nil
	}
}

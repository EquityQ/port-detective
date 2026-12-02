package cli

import (
	"bytes"
	"encoding/json"
	"net"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/EquityQ/port-detective/internal/core"
)

func captureNormalizedRun(t *testing.T, args ...string) (string, string, int) {
	t.Helper()

	root := NewRootCommand()
	var out, errOut bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&errOut)
	root.SetArgs(normalizeHelpArgs(args))

	status := executeCommand(root)
	return out.String(), errOut.String(), status
}

func TestNormalizeCommandName(t *testing.T) {
	cases := map[string]string{
		"":                         "port-detective",
		"port-detective":           "port-detective",
		"port-detective.exe":       "port-detective",
		"/usr/local/bin/pdv":       "pdv",
		`C:\tools\pdv.exe`:         "pdv",
		`F:\npm\PDV.CMD`:           "pdv",
		"pdv.bat":                  "pdv",
		"pdv.ps1":                  "pdv",
		"pdv.js":                   "pdv",
		"pdv":                      "pdv",
		"cli.test.exe":             "port-detective",
		"unrelated-custom-wrapper": "port-detective",
	}

	for in, want := range cases {
		if got := normalizeCommandName(in); got != want {
			t.Errorf("normalizeCommandName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestInvokedCommandNameEnvOverride(t *testing.T) {
	t.Setenv(invokedAsEnvVar, "pdv")
	if got := invokedCommandName(); got != "pdv" {
		t.Fatalf("invokedCommandName() = %q, want pdv", got)
	}
	if got := alternateCommandName(); got != "port-detective" {
		t.Fatalf("alternateCommandName() = %q, want port-detective", got)
	}

	t.Setenv(invokedAsEnvVar, "port-detective")
	if got := invokedCommandName(); got != "port-detective" {
		t.Fatalf("invokedCommandName() = %q, want port-detective", got)
	}
	if got := alternateCommandName(); got != "pdv" {
		t.Fatalf("alternateCommandName() = %q, want pdv", got)
	}
}

func TestNormalizeHelpArgs(t *testing.T) {
	cases := []struct {
		name string
		in   []string
		want []string
	}{
		{"empty", nil, nil},
		{"bare-slice", []string{}, []string{}},
		{"question", []string{"?"}, []string{"--help"}},
		{"slash-question", []string{"/?"}, []string{"--help"}},
		{"dash-question", []string{"-?"}, []string{"--help"}},
		{"fullwidth-question", []string{"？"}, []string{"--help"}},
		{"slash-h", []string{"/h"}, []string{"--help"}},
		{"slash-help-upper", []string{"/HELP"}, []string{"--help"}},
		{"double-question", []string{"?", "?"}, []string{"--help"}},
		{"question-dash-question", []string{"?", "-?"}, []string{"--help"}},
		{"prefix-subcommand", []string{"?", "check"}, []string{"help", "check"}},
		{"slash-question-subcommand", []string{"/?", "scan"}, []string{"help", "scan"}},
		{"dash-question-alias", []string{"-?", "k"}, []string{"help", "k"}},
		{"fullwidth-subcommand", []string{"？", "clean"}, []string{"help", "clean"}},
		{"postfix-question", []string{"check", "?"}, []string{"check", "--help"}},
		{"postfix-slash-question", []string{"scan", "/?"}, []string{"scan", "--help"}},
		{"postfix-dash-question", []string{"kill", "3000", "-?"}, []string{"kill", "3000", "--help"}},
		{"postfix-alias-question", []string{"c", "?"}, []string{"c", "--help"}},
		{"global-flag-then-question", []string{"--json", "?"}, []string{"--json", "--help"}},
		{"value-flag-preserves-question", []string{"clean", "--project", "/?"}, []string{"clean", "--project", "/?"}},
		{"protocol-flag-preserves-question", []string{"check", "8080", "--protocol", "?"}, []string{"check", "8080", "--protocol", "?"}},
		{"double-dash-stops-rewriting", []string{"check", "--", "?"}, []string{"check", "--", "?"}},
		{"regular-args-unchanged", []string{"check", "8080", "--json"}, []string{"check", "8080", "--json"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := normalizeHelpArgs(tc.in)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("normalizeHelpArgs(%v) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

func TestRootBareAndQuestionHelpDisplayAllCommands(t *testing.T) {
	expectedCommands := []string{
		"check", "(c, chk)",
		"clean", "(cl)",
		"completion", "(comp)",
		"doctor", "(doc)",
		"find-free", "(ff, free)",
		"help", "(?, /?, h)",
		"kill", "(k)",
		"mcp",
		"scan", "(s, ls)",
		"update", "(up)",
		"wait", "(w)",
		"port-detective [command]",
		"pdv [command]",
	}

	invocations := [][]string{
		{},
		{"?"},
		{"/?"},
		{"-?"},
		{"？"},
		{"/h"},
		{"/help"},
		{"h"},
		{"-h"},
		{"--help"},
		{"help"},
	}

	for _, args := range invocations {
		name := "bare"
		if len(args) > 0 {
			name = strings.Join(args, "_")
		}
		t.Run(name, func(t *testing.T) {
			out, errOut, status := captureNormalizedRun(t, args...)
			if status != 0 {
				t.Fatalf("args %v returned status %d, stderr=%q", args, status, errOut)
			}
			for _, token := range expectedCommands {
				if !strings.Contains(out, token) {
					t.Errorf("args %v help output missing %q:\n%s", args, token, out)
				}
			}
		})
	}

	// Direct Cobra execution (without normalizeHelpArgs) must still recognize help aliases.
	for _, alias := range []string{"?", "/?", "？", "/h", "/help", "h"} {
		out, errOut, err := captureRun(t, alias)
		if err != nil {
			t.Fatalf("direct help alias %q failed: %v (stderr=%q)", alias, err, errOut)
		}
		if !strings.Contains(out, "Available Commands:") || !strings.Contains(out, "pdv [command]") {
			t.Fatalf("direct help alias %q did not render command list:\n%s", alias, out)
		}
	}
}

func TestHelpAdaptsPrimaryCommandWhenInvokedAsPdv(t *testing.T) {
	t.Setenv(invokedAsEnvVar, "pdv")

	out, errOut, status := captureNormalizedRun(t, "?")
	if status != 0 {
		t.Fatalf("pdv ? failed with status %d, stderr=%q", status, errOut)
	}
	pdvIdx := strings.Index(out, "  pdv [command]")
	fullIdx := strings.Index(out, "  port-detective [command]")
	if pdvIdx < 0 || fullIdx < 0 || pdvIdx > fullIdx {
		t.Fatalf("expected pdv [command] before port-detective [command], got:\n%s", out)
	}
	if !strings.Contains(out, `Use "pdv [command] --help" or "pdv [command] ?"`) {
		t.Fatalf("expected pdv footer hint, got:\n%s", out)
	}

	subOut, subErr, subStatus := captureNormalizedRun(t, "check", "?")
	if subStatus != 0 {
		t.Fatalf("pdv check ? failed with status %d, stderr=%q", subStatus, subErr)
	}
	if !strings.Contains(subOut, "  pdv check <port> [flags]") {
		t.Fatalf("expected pdv subcommand usage line, got:\n%s", subOut)
	}
	if !strings.Contains(subOut, "check, c, chk") {
		t.Fatalf("expected subcommand aliases in help output, got:\n%s", subOut)
	}
}

func TestSubcommandQuestionHelpForms(t *testing.T) {
	cases := []struct {
		args   []string
		expect string
	}{
		{[]string{"check", "?"}, "Inspect a TCP or UDP port"},
		{[]string{"check", "/?"}, "Inspect a TCP or UDP port"},
		{[]string{"check", "-?"}, "Inspect a TCP or UDP port"},
		{[]string{"?", "check"}, "Inspect a TCP or UDP port"},
		{[]string{"/?", "c"}, "Inspect a TCP or UDP port"},
		{[]string{"s", "?"}, "Concurrently scan local TCP or UDP ports"},
		{[]string{"-?", "k"}, "Terminate the process occupying a TCP or UDP port"},
		{[]string{"cl", "/?"}, "Discover local TCP listeners"},
		{[]string{"w", "?"}, "Wait for TCP occupancy"},
		{[]string{"ff", "?"}, "Find the first TCP port bindable"},
		{[]string{"doc", "?"}, "Show runtime details"},
		{[]string{"up", "?"}, "Check GitHub Releases"},
	}

	for _, tc := range cases {
		t.Run(strings.Join(tc.args, "_"), func(t *testing.T) {
			out, errOut, status := captureNormalizedRun(t, tc.args...)
			if status != 0 {
				t.Fatalf("args %v failed with status %d, stderr=%q", tc.args, status, errOut)
			}
			if !strings.Contains(out, tc.expect) {
				t.Fatalf("args %v output missing %q:\n%s", tc.args, tc.expect, out)
			}
		})
	}
}

func TestShortSubcommandAliasesExecute(t *testing.T) {
	listener := testListener(t)
	port := strconv.Itoa(listener.Addr().(*net.TCPAddr).Port)

	// check aliases: c, chk
	for _, alias := range []string{"c", "chk"} {
		out, _, err := captureRun(t, alias, port, "--json")
		if err != nil {
			t.Fatalf("%s %s --json failed: %v", alias, port, err)
		}
		var diag core.PortDiagnostic
		if err := json.Unmarshal([]byte(out), &diag); err != nil || !diag.IsOpen || strconv.Itoa(diag.Port) != port {
			t.Fatalf("%s returned unexpected diagnostic: %v (%q)", err, out, out)
		}
	}

	// scan aliases: s, ls
	for _, alias := range []string{"s", "ls"} {
		out, _, err := captureRun(t, alias, "--ports", port, "--json")
		if err != nil {
			t.Fatalf("%s --ports %s --json failed: %v", alias, port, err)
		}
		var diags []core.PortDiagnostic
		if err := json.Unmarshal([]byte(out), &diags); err != nil || len(diags) != 1 || strconv.Itoa(diags[0].Port) != port {
			t.Fatalf("%s returned unexpected scan result: %v (%q)", err, out, out)
		}
	}

	// kill alias: k (dry-run)
	out, _, err := captureRun(t, "k", port, "--dry-run", "--json")
	if err != nil {
		t.Fatalf("k %s --dry-run --json failed: %v", port, err)
	}
	if !strings.Contains(out, `"dry_run": true`) {
		t.Fatalf("k --dry-run output unexpected: %s", out)
	}

	// clean alias: cl (dry-run)
	out, _, err = captureRun(t, "cl", "--ports", port, "--dry-run", "--json")
	if err != nil {
		t.Fatalf("cl --dry-run --json failed: %v", err)
	}
	var cleaned []core.PortDiagnostic
	if err := json.Unmarshal([]byte(out), &cleaned); err != nil {
		t.Fatalf("cl returned invalid JSON: %v (%q)", err, out)
	}

	// wait alias: w
	out, _, err = captureRun(t, "w", port, "--state", "open", "--timeout", "2s", "--json")
	if err != nil {
		t.Fatalf("w %s failed: %v", port, err)
	}
	var waited core.PortDiagnostic
	if err := json.Unmarshal([]byte(out), &waited); err != nil || !waited.IsOpen {
		t.Fatalf("w returned unexpected diagnostic: %v (%q)", err, out)
	}

	// find-free aliases: ff, free
	for _, alias := range []string{"ff", "free"} {
		out, _, err := captureRun(t, alias, "--from", "45300", "--to", "45400", "--json")
		if err != nil {
			t.Fatalf("%s failed: %v", alias, err)
		}
		var free freePortResult
		if err := json.Unmarshal([]byte(out), &free); err != nil || free.Port < 45300 || free.Port > 45400 {
			t.Fatalf("%s returned unexpected result: %v (%q)", err, out, out)
		}
	}

	// doctor alias: doc
	out, _, err = captureRun(t, "doc", "--json")
	if err != nil {
		t.Fatalf("doc --json failed: %v", err)
	}
	var report doctorReport
	if err := json.Unmarshal([]byte(out), &report); err != nil || report.Version == "" {
		t.Fatalf("doc returned unexpected report: %v (%q)", err, out)
	}

	// completion alias: comp
	out, _, err = captureRun(t, "comp", "powershell")
	if err != nil {
		t.Fatalf("comp powershell failed: %v", err)
	}
	if !strings.Contains(out, "Register-ArgumentCompleter -CommandName 'pdv'") {
		t.Fatalf("comp powershell missing pdv completer registration")
	}
}

func TestCompletionRegistersPdvAlias(t *testing.T) {
	markers := map[string]string{
		"bash":       "complete -o default -F __start_port-detective pdv",
		"zsh":        "compdef _port-detective pdv",
		"fish":       "complete -c pdv -w port-detective",
		"powershell": "Register-ArgumentCompleter -CommandName 'pdv'",
	}

	for shell, marker := range markers {
		t.Run(shell, func(t *testing.T) {
			out, _, err := captureRun(t, "completion", shell)
			if err != nil {
				t.Fatalf("completion %s failed: %v", shell, err)
			}
			if !strings.Contains(out, marker) {
				t.Fatalf("completion %s missing pdv alias marker %q", shell, marker)
			}
		})
	}
}

func TestInvalidArgumentsHintMentionsQuestionHelp(t *testing.T) {
	t.Setenv(invokedAsEnvVar, "pdv")

	out, errOut, status := captureNormalizedRun(t, "nonexistent-subcommand")
	if status != 2 {
		t.Fatalf("expected status 2 for unknown command, got %d", status)
	}
	if out != "" {
		t.Fatalf("expected empty stdout, got %q", out)
	}
	if !strings.Contains(errOut, "Run 'pdv ?' or 'pdv --help'") {
		t.Fatalf("expected question-help hint on stderr, got %q", errOut)
	}

	// Non-JSON subcommand usage error points to that subcommand's help.
	subOut, subErr, subStatus := captureNormalizedRun(t, "check")
	if subStatus != 2 || subOut != "" {
		t.Fatalf("expected status 2 for missing port, got status=%d stdout=%q", subStatus, subOut)
	}
	if !strings.Contains(subErr, "Run 'pdv check ?' or 'pdv check --help'") {
		t.Fatalf("expected subcommand question-help hint on stderr, got %q", subErr)
	}

	// JSON mode must keep stderr strictly valid JSON without trailing human hints.
	for _, args := range [][]string{
		{"check", "--json"},
		{"scan", "--ports", "bad", "--json"},
	} {
		jsonOut, jsonErr, jsonStatus := captureNormalizedRun(t, args...)
		if jsonStatus != 2 || jsonOut != "" {
			t.Fatalf("unexpected JSON error for %v: status=%d stdout=%q", args, jsonStatus, jsonOut)
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(jsonErr), &payload); err != nil {
			t.Fatalf("JSON error stderr polluted for %v: %v (%q)", args, err, jsonErr)
		}
	}
}

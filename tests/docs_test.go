package tests

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// TestDocs_ReadmeCoversEveryCommand is the automated "update the docs"
// trigger: it walks the real command tree via `xli --help` (which
// already recursively lists every group's subcommands, see
// cli.ShowNestedCommands) and fails if any command isn't mentioned
// anywhere in README.md. Run via `go test ./...`, so it fails locally
// and in CI the moment a command is added, renamed, or removed without
// a matching README update — see .github/workflows/ci.yml and
// .githooks/pre-commit, both of which run this test.
func TestDocs_ReadmeCoversEveryCommand(t *testing.T) {
	res := run(t, 5*time.Second, "--help")
	if res.ExitCode != 0 {
		t.Fatalf("xli --help exit code = %d, want 0 (stderr=%s)", res.ExitCode, res.Stderr)
	}

	readme := readReadme(t)

	for _, name := range commandNamesFromHelp(t, res.Stdout) {
		if !strings.Contains(readme, name) {
			t.Errorf("README.md doesn't mention command %q — update the docs when adding/renaming/removing a command", name)
		}
	}
}

func readReadme(t *testing.T) string {
	t.Helper()

	root, err := filepath.Abs("..") // tests/ -> repo root
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatalf("read README.md: %v", err)
	}
	return string(data)
}

// commandLineRE matches one "  <path>  <short description>" line from
// cobra's help listing, e.g. "  hardware cpu           print CPU
// information". Root's own renderer (cli.ShowNestedCommands) always
// leaves at least a 2-space gap between the path and its description,
// which is what the \s{2,} requires.
var commandLineRE = regexp.MustCompile(`^  (\S[\S ]*?)\s{2,}\S`)

// commandNamesFromHelp extracts every command path listed in `xli
// --help`'s output (e.g. "watch", "hardware cpu"), skipping cobra's
// generated help/completion commands, which aren't worth requiring in
// the docs.
func commandNamesFromHelp(t *testing.T, helpText string) []string {
	t.Helper()

	var names []string
	for _, line := range strings.Split(helpText, "\n") {
		m := commandLineRE.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		name := strings.TrimSpace(m[1])
		if strings.HasPrefix(name, "-") {
			continue // a Flags:/Global Flags: line (e.g. "-w, --every ..."), not a command
		}
		if name == "help" || name == "completion" || strings.HasPrefix(name, "completion ") {
			continue
		}
		names = append(names, name)
	}
	if len(names) == 0 {
		t.Fatal("parsed zero command names out of --help output; commandLineRE may no longer match cli.ShowNestedCommands' format")
	}
	return names
}

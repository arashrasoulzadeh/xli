package tests

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

func TestEcho_Args(t *testing.T) {
	res := run(t, 5*time.Second, "echo", "hello", "world")

	if res.ExitCode != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr=%s)", res.ExitCode, res.Stderr)
	}
	if got := strings.TrimSpace(res.Stdout); got != "hello world" {
		t.Errorf("stdout = %q, want %q", got, "hello world")
	}
}

func TestEcho_Stdin(t *testing.T) {
	cmd := exec.Command(binPath, "echo")
	cmd.Stdin = strings.NewReader("piped in\n")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		t.Fatalf("run xli echo (stdin): %v (stderr=%s)", err, stderr.String())
	}
	if got := strings.TrimSpace(stdout.String()); got != "piped in" {
		t.Errorf("stdout = %q, want %q", got, "piped in")
	}
}

// TestEcho_StdinMultilineStreams is the regression test for "piping
// echo does not end": echo used to buffer the whole stream (io.ReadAll)
// before printing anything, so a slow/open-ended producer would never
// produce output. It now reads line by line, so N lines in produce N
// lines out, in order, regardless of how the upstream paces them.
func TestEcho_StdinMultilineStreams(t *testing.T) {
	cmd := exec.Command(binPath, "echo")
	cmd.Stdin = strings.NewReader("line1\nline2\nline3\n")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		t.Fatalf("run xli echo (multiline stdin): %v (stderr=%s)", err, stderr.String())
	}
	want := "line1\nline2\nline3\n"
	if stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestEcho_JSONFormat(t *testing.T) {
	res := run(t, 5*time.Second, "echo", "hi", "--format", "json")

	if res.ExitCode != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr=%s)", res.ExitCode, res.Stderr)
	}
	if got := strings.TrimSpace(res.Stdout); got != `{"text":"hi"}` {
		t.Errorf("stdout = %q, want %q", got, `{"text":"hi"}`)
	}
}

// TestEcho_JSONFormatMultilineIsOneValidArray is the regression test
// for the follow-up bug: NDJSON (one object per line) is not valid
// under a single json.Unmarshal/Decode call, defeating the point of
// --format json. Multi-line stdin must produce exactly one syntactically
// valid JSON array holding every line, which this parses with the
// standard library to actually prove — not just string-compares.
func TestEcho_JSONFormatMultilineIsOneValidArray(t *testing.T) {
	cmd := exec.Command(binPath, "echo", "--format", "json")
	cmd.Stdin = strings.NewReader("a\nb\nc\n")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		t.Fatalf("run xli echo --format json (multiline stdin): %v (stderr=%s)", err, stderr.String())
	}

	var got []struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("stdout is not valid JSON: %v\nstdout=%s", err, stdout.String())
	}
	want := []string{"a", "b", "c"}
	if len(got) != len(want) {
		t.Fatalf("got %d entries, want %d: %+v", len(got), len(want), got)
	}
	for i, w := range want {
		if got[i].Text != w {
			t.Errorf("entry %d: text = %q, want %q", i, got[i].Text, w)
		}
	}
}

// TestEcho_YAMLFormatMultilineIsOneSequence mirrors the JSON case for
// --format yaml: one valid YAML sequence, not one document per line.
func TestEcho_YAMLFormatMultilineIsOneSequence(t *testing.T) {
	cmd := exec.Command(binPath, "echo", "--format", "yaml")
	cmd.Stdin = strings.NewReader("a\nb\n")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		t.Fatalf("run xli echo --format yaml (multiline stdin): %v (stderr=%s)", err, stderr.String())
	}

	var got []struct {
		Text string `yaml:"text"`
	}
	if err := yaml.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("stdout is not valid YAML: %v\nstdout=%s", err, stdout.String())
	}
	want := []string{"a", "b"}
	if len(got) != len(want) {
		t.Fatalf("got %d entries, want %d: %+v", len(got), len(want), got)
	}
	for i, w := range want {
		if got[i].Text != w {
			t.Errorf("entry %d: text = %q, want %q", i, got[i].Text, w)
		}
	}
}

// TestEcho_JSONFormatSingleLineStdinIsStillArray checks the boundary
// case: even a single line from stdin (as opposed to args) goes
// through the "collect into an array" path, so its shape stays
// consistent regardless of how many lines happen to arrive.
func TestEcho_JSONFormatSingleLineStdinIsStillArray(t *testing.T) {
	cmd := exec.Command(binPath, "echo", "--format", "json")
	cmd.Stdin = strings.NewReader("one line\n")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		t.Fatalf("run xli echo --format json (single-line stdin): %v (stderr=%s)", err, stderr.String())
	}
	want := "[{\"text\":\"one line\"}]\n"
	if stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestEcho_ColorWrapsANSI(t *testing.T) {
	for _, tc := range []struct {
		color, ansi string
	}{
		{"black", "\x1b[30m"},
		{"red", "\x1b[31m"},
		{"green", "\x1b[32m"},
		{"yellow", "\x1b[33m"},
		{"blue", "\x1b[34m"},
		{"magenta", "\x1b[35m"},
		{"cyan", "\x1b[36m"},
		{"white", "\x1b[37m"},
	} {
		res := run(t, 5*time.Second, "echo", "hello", "--color", tc.color)

		if res.ExitCode != 0 {
			t.Fatalf("color=%s: exit code = %d, want 0 (stderr=%s)", tc.color, res.ExitCode, res.Stderr)
		}
		want := tc.ansi + "hello" + "\x1b[0m\n"
		if res.Stdout != want {
			t.Errorf("color=%s: stdout = %q, want %q", tc.color, res.Stdout, want)
		}
	}
}

// TestEcho_GradientUsesTruecolor checks that --color=from,to renders a
// per-character 24-bit gradient (the classic 8-color palette has no
// in-between shades, so a real gradient needs truecolor escapes),
// starting and ending at the two named colors' exact RGB values.
func TestEcho_GradientUsesTruecolor(t *testing.T) {
	res := run(t, 5*time.Second, "echo", "hi", "--color", "red,blue")

	if res.ExitCode != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr=%s)", res.ExitCode, res.Stderr)
	}
	if !strings.HasPrefix(res.Stdout, "\x1b[38;2;205;49;49mh") {
		t.Errorf("stdout = %q, want it to start at red's RGB (205,49,49)", res.Stdout)
	}
	if !strings.Contains(res.Stdout, "\x1b[38;2;36;114;200mi\x1b[0m") {
		t.Errorf("stdout = %q, want it to end at blue's RGB (36,114,200)", res.Stdout)
	}
}

func TestEcho_GradientJSONFormatHasNoANSI(t *testing.T) {
	res := run(t, 5*time.Second, "echo", "hi", "--color", "red,blue", "--format", "json")

	if res.ExitCode != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr=%s)", res.ExitCode, res.Stderr)
	}
	want := `{"text":"hi","color":"red,blue"}`
	if got := strings.TrimSpace(res.Stdout); got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
}

func TestEcho_InvalidGradientErrors(t *testing.T) {
	res := run(t, 5*time.Second, "echo", "hello", "--color", "red,pink")

	if res.ExitCode == 0 {
		t.Fatalf("exit code = 0, want non-zero for an invalid gradient color (stdout=%s)", res.Stdout)
	}
	if !strings.Contains(res.Stderr, "unknown color in gradient") {
		t.Errorf("stderr = %q, want it to mention the invalid gradient color", res.Stderr)
	}
}

func TestEcho_ColorJSONFormatHasNoANSI(t *testing.T) {
	res := run(t, 5*time.Second, "echo", "hello", "--color", "red", "--format", "json")

	if res.ExitCode != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr=%s)", res.ExitCode, res.Stderr)
	}
	want := `{"text":"hello","color":"red"}`
	if got := strings.TrimSpace(res.Stdout); got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
	if strings.Contains(res.Stdout, "\x1b[") {
		t.Errorf("stdout = %q, want no ANSI escapes in JSON output", res.Stdout)
	}
}

func TestEcho_InvalidColorErrors(t *testing.T) {
	res := run(t, 5*time.Second, "echo", "hello", "--color", "pink")

	if res.ExitCode == 0 {
		t.Fatalf("exit code = 0, want non-zero for an invalid color (stdout=%s)", res.Stdout)
	}
	if !strings.Contains(res.Stderr, "invalid color") {
		t.Errorf("stderr = %q, want it to mention the invalid color", res.Stderr)
	}
}

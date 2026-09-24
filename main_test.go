package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeSnippets(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "note.md"), []byte("score: 5\nshort note body"), 0o644); err != nil {
		t.Fatalf("write snippet: %v", err)
	}
	return dir
}

func TestRunExitCodes(t *testing.T) {
	dir := writeSnippets(t)
	cases := []struct {
		name string
		args []string
		want int
	}{
		{name: "success", args: []string{"--budget", "128", dir}, want: 0},
		{name: "bad budget", args: []string{"--budget", "0", dir}, want: 2},
		{name: "unknown flag", args: []string{"--nope"}, want: 2},
		{name: "missing dir", args: []string{filepath.Join(dir, "absent")}, want: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			if got := run(tc.args, &out, &errOut); got != tc.want {
				t.Fatalf("run(%v) = %d, want %d (stderr %q)", tc.args, got, tc.want, errOut.String())
			}
		})
	}
}

func TestRunPrintsTotal(t *testing.T) {
	dir := writeSnippets(t)
	var out, errOut bytes.Buffer
	if code := run([]string{"--budget", "128", dir}, &out, &errOut); code != 0 {
		t.Fatalf("run returned %d, stderr %q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "total: ") {
		t.Fatalf("output missing total line: %q", out.String())
	}
	if !strings.Contains(out.String(), "note.md") {
		t.Fatalf("output missing snippet name: %q", out.String())
	}
}

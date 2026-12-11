package main

import (
	"strings"
	"testing"
)

func TestPackSkipsOversized(t *testing.T) {
	snippets := []Snippet{
		{Path: "big.md", Text: strings.Repeat("word ", 200), Score: 9},
		{Path: "small.md", Text: "tiny body", Score: 1},
	}
	chosen := Pack(snippets, 40)
	if len(chosen) != 1 || chosen[0].Path != "small.md" {
		t.Fatalf("Pack kept %+v, want only small.md", chosen)
	}
}

func TestRenderTotals(t *testing.T) {
	chosen := []Snippet{{Path: "a.md", Text: "hello world", Score: 1}}
	out := Render(chosen, 64)
	if !strings.Contains(out, "context budget: 64 tokens") {
		t.Fatalf("missing budget header: %q", out)
	}
	if !strings.Contains(out, "[1] a.md") {
		t.Fatalf("missing snippet header: %q", out)
	}
	if !strings.Contains(out, "across 1 snippets") {
		t.Fatalf("missing total line: %q", out)
	}
}

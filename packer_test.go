package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestEstimateTokens(t *testing.T) {
	cases := []struct {
		name string
		text string
		want int
	}{
		{name: "empty", text: "", want: 0},
		{name: "whitespace only", text: "   \n\t", want: 0},
		{name: "three chars", text: "abc", want: 1},
		{name: "four chars", text: "abcd", want: 1},
		{name: "five chars", text: "abcde", want: 2},
		{name: "padded words", text: "  hello world  ", want: 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := EstimateTokens(tc.text); got != tc.want {
				t.Fatalf("EstimateTokens(%q) = %d, want %d", tc.text, got, tc.want)
			}
		})
	}
}

func TestSplitScore(t *testing.T) {
	cases := []struct {
		name      string
		input     string
		wantScore int
		wantBody  string
	}{
		{name: "no header", input: "plain body", wantScore: 0, wantBody: "plain body"},
		{name: "score header", input: "score: 7\nbody text", wantScore: 7, wantBody: "body text"},
		{name: "score only", input: "score: 2", wantScore: 2, wantBody: ""},
		{name: "bad number", input: "score: high\nbody", wantScore: 0, wantBody: "score: high\nbody"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			score, body := splitScore(tc.input)
			if score != tc.wantScore || body != tc.wantBody {
				t.Fatalf("splitScore(%q) = (%d, %q), want (%d, %q)", tc.input, score, body, tc.wantScore, tc.wantBody)
			}
		})
	}
}

func TestLoadSnippetsOrder(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"low.md":   "low priority note",
		"high.txt": "score: 9\nhigh priority note",
		"mid.rst":  "score: 4\nmid priority note",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "skip.json"), []byte("ignored"), 0o644); err != nil {
		t.Fatalf("write skip file: %v", err)
	}
	snippets, err := LoadSnippets(dir)
	if err != nil {
		t.Fatalf("LoadSnippets: %v", err)
	}
	want := []string{"high.txt", "mid.rst", "low.md"}
	if len(snippets) != len(want) {
		t.Fatalf("got %d snippets, want %d", len(snippets), len(want))
	}
	for i, name := range want {
		if snippets[i].Path != name {
			t.Fatalf("position %d = %q, want %q", i, snippets[i].Path, name)
		}
	}
}

func TestLoadSnippetsEmptyDir(t *testing.T) {
	if _, err := LoadSnippets(t.TempDir()); !errors.Is(err, ErrEmptyDir) {
		t.Fatalf("got %v, want ErrEmptyDir", err)
	}
}

func TestPackBudget(t *testing.T) {
	snippets := []Snippet{
		{Path: "a.md", Text: "first snippet body", Score: 3},
		{Path: "b.md", Text: "second snippet body", Score: 2},
		{Path: "c.md", Text: "third snippet body", Score: 1},
	}
	cases := []struct {
		name   string
		budget int
		want   int
	}{
		{name: "zero budget", budget: 0, want: 0},
		{name: "tiny budget", budget: 3, want: 0},
		{name: "one snippet", budget: 12, want: 1},
		{name: "room for all", budget: 500, want: 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := len(Pack(snippets, tc.budget)); got != tc.want {
				t.Fatalf("Pack(budget=%d) kept %d snippets, want %d", tc.budget, got, tc.want)
			}
		})
	}
}

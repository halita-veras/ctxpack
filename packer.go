package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Snippet is one retrieved chunk of text plus the score that ranks it.
type Snippet struct {
	Path  string
	Text  string
	Score int
}

// ErrEmptyDir is returned when a snippets directory holds no readable files.
var ErrEmptyDir = errors.New("snippets directory contains no readable files")

// EstimateTokens approximates token usage with a four-characters-per-token rule.
func EstimateTokens(text string) int {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return 0
	}
	return (len([]rune(trimmed)) + 3) / 4
}

// LoadSnippets reads .md, .txt, and .rst files from dir, highest score first.
func LoadSnippets(dir string) ([]Snippet, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	snippets := make([]Snippet, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !isSnippetFile(entry.Name()) {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, err
		}
		score, body := splitScore(strings.TrimSpace(string(raw)))
		if body == "" {
			continue
		}
		snippets = append(snippets, Snippet{Path: entry.Name(), Text: body, Score: score})
	}
	if len(snippets) == 0 {
		return nil, ErrEmptyDir
	}
	sort.SliceStable(snippets, func(i, j int) bool {
		if snippets[i].Score != snippets[j].Score {
			return snippets[i].Score > snippets[j].Score
		}
		return snippets[i].Path < snippets[j].Path
	})
	return snippets, nil
}

// isSnippetFile reports whether name has an extension we know how to read.
func isSnippetFile(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".md", ".txt", ".rst":
		return true
	default:
		return false
	}
}

// splitScore pulls an optional leading "score: N" line off a snippet body.
func splitScore(text string) (int, string) {
	line, rest, found := strings.Cut(text, "\n")
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(strings.ToLower(trimmed), "score:") {
		return 0, strings.TrimSpace(text)
	}
	n, err := strconv.Atoi(strings.TrimSpace(trimmed[len("score:"):]))
	if err != nil {
		return 0, strings.TrimSpace(text)
	}
	if !found {
		return n, ""
	}
	return n, strings.TrimSpace(rest)
}

// cost estimates the tokens a snippet occupies in the rendered block.
func cost(s Snippet) int {
	return EstimateTokens(s.Text) + EstimateTokens(s.Path) + 4
}

// Pack keeps snippets in priority order until the next one would exceed budget.
func Pack(snippets []Snippet, budget int) []Snippet {
	if budget <= 0 {
		return nil
	}
	chosen := make([]Snippet, 0, len(snippets))
	used := 0
	for _, s := range snippets {
		next := cost(s)
		if used+next > budget {
			continue
		}
		chosen = append(chosen, s)
		used += next
	}
	return chosen
}

// Render writes the chosen snippets as one context block with a running total.
func Render(chosen []Snippet, budget int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "context budget: %d tokens\n", budget)
	used := 0
	for i, s := range chosen {
		next := cost(s)
		used += next
		fmt.Fprintf(&b, "\n[%d] %s (~%d tokens)\n", i+1, s.Path, next)
		b.WriteString(s.Text)
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "\ntotal: %d/%d tokens across %d snippets\n", used, budget, len(chosen))
	return b.String()
}

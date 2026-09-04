package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run parses flags, loads snippets, and prints the packed context block.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ctxpack", flag.ContinueOnError)
	fs.SetOutput(stderr)
	budget := fs.Int("budget", 2048, "token budget for the packed context block")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *budget <= 0 {
		fmt.Fprintln(stderr, "ctxpack: budget must be a positive integer")
		return 2
	}
	dir := "."
	if fs.NArg() > 0 {
		dir = fs.Arg(0)
	}
	snippets, err := LoadSnippets(dir)
	if err != nil {
		fmt.Fprintf(stderr, "ctxpack: %v\n", err)
		return 1
	}
	chosen := Pack(snippets, *budget)
	fmt.Fprint(stdout, Render(chosen, *budget))
	return 0
}

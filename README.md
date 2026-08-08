# ctxpack

A small CLI that packs retrieved text snippets into one token-bounded context block.
Snippets are read from a directory, ranked by score, and added until the budget runs out.

## Usage

    go run . --budget 2048 snippets/

A snippet file may start with a `score: 3` line to raise its priority; files without
one get a score of 0. Only .md, .txt, and .rst files are read.

Install with `go install github.com/halita-veras/ctxpack@latest`, then run
`ctxpack --budget 1024 snippets/`.

Tests:

    go test ./...

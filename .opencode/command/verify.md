---
description: Run the full Go verification suite from the src directory.
agent: build
---

Run the project verification commands from `src/` in order:

1. `gofmt -l .`
2. `go build ./...`
3. `go vet ./...`
4. `go test ./...`

If `gofmt -l .` lists files, report them but do not rewrite files unless asked. Summarize each command's result and any failures with the relevant file and line.

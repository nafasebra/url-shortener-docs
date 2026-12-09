---
description: Check Go formatting from the src directory.
agent: build
---

Run `gofmt -l .` in `src/` to list files that are not formatted.

If any files are listed, format them with `gofmt -w` and report which files changed.

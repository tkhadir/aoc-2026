---
name: go-best-practices
description: Produces idiomatic, reliable Go code and tests. Use whenever writing or reviewing Go code for this repository.
---

- Use only the Go standard library. Keep the implementation focused and split parsing, solving, and output into small functions with clear responsibilities.
- Return errors from parsing and solving instead of silently ignoring malformed input. Add context to errors where it helps diagnose the failing operation.
- Use `bufio` or `io.ReadAll` appropriately for input size. Avoid `bufio.Scanner` limits unless its buffer is explicitly sized for the input.
- Choose integer types deliberately and guard arithmetic that could overflow under the puzzle constraints.
- Keep standard output reserved for the puzzle answer. Send diagnostics to standard error and avoid debug output.
- Write deterministic table-driven tests for the puzzle examples and meaningful edge cases. Keep tests independent of network access and private puzzle input.
- Test functions must use Go's exact testing signature, for example `func TestSolve(t *testing.T)`.
- Format source and test files with `gofmt`. Do not add third-party dependencies, global mutable state, or unnecessary abstractions.

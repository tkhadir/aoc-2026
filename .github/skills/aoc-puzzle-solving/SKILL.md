---
name: aoc-puzzle-solving
description: Solves an Advent of Code puzzle part from its statement and examples. Use whenever implementing an Advent of Code solution.
---

1. Read the selected part and its examples carefully. Treat the requested year, day, and part as authoritative.
2. Derive the input format, output, constraints, and important edge cases before choosing an algorithm. Do not assume the real input is limited to the examples.
3. Prefer an algorithm whose time and memory use fit the stated constraints. Explain any non-obvious algorithmic choice briefly in code comments.
4. Implement a pure `solve(input string) (string, error)` function. Keep input parsing separate from the algorithm and do not hardcode the personal puzzle input or its answer.
5. Add table-driven tests in `main_test.go` for relevant examples in the statement, including expected answers for the selected part. If the selected part has no example with a known answer, test representative edge cases without inventing expected puzzle answers.
6. Make `main.go` read all input from standard input, call `solve`, write errors to standard error with a non-zero exit, and print only the answer to standard output.
7. Check boundary cases suggested by the statement, including empty lines, repeated values, grid boundaries, and integer size where applicable.
8. Before implementing, estimate the real input size and the worst-case time and memory complexity. Do not treat passing the small examples as evidence that an algorithm will scale to the puzzle input.
9. Reject unbounded exhaustive search over input-sized choices (for example, trying six tile shapes independently for each of N unknown cells is O(6^N)). If search is necessary, justify its bound and use effective pruning, memoization, or a suitable state-space reduction.
10. Enforce global constraints during search whenever possible. In particular, do not defer checks such as connectivity or cycle validity until a complete assignment if doing so permits an exponential number of locally valid but globally invalid assignments; use incremental pruning or an algorithm that models the global constraint directly.
11. Include a nontrivial scale case when examples are too small to expose performance problems. Treat full-input execution as a separate validation gate: if it times out, redesign or optimize the algorithm instead of repeating it unchanged. An example-only test pass is not sufficient.

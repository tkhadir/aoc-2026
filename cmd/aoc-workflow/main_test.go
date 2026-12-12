package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractPuzzleIncludesEarlierParts(t *testing.T) {
	page := []byte(
		`<article class="day-desc"><h2>Part one</h2><p>First</p></article>` +
			`<article class="day-desc"><h2>Part two</h2><p>Use <code>stdin</code>.</p>` +
			`<pre><code>  .#` + "\n" + `.#</code></pre></article>`,
	)

	puzzle, count, err := extractPuzzle(page, 2)
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("article count = %d, want 2", count)
	}
	partOneIndex := strings.Index(puzzle, "Part one")
	partTwoIndex := strings.Index(puzzle, "Part two")
	if partOneIndex < 0 || partTwoIndex < 0 || partOneIndex >= partTwoIndex {
		t.Fatalf("expected both parts in order, got %q", puzzle)
	}
	if !strings.Contains(puzzle, "`stdin`") {
		t.Fatalf("inline code formatting was lost: %q", puzzle)
	}
	if !strings.Contains(puzzle, "  .#\n.#") {
		t.Fatalf("preformatted spacing was lost: %q", puzzle)
	}
}

func TestExtractPuzzlePartOneExcludesLaterParts(t *testing.T) {
	page := []byte(
		`<article class="day-desc"><h2>Part one</h2><p>First</p></article>` +
			`<article class="day-desc"><h2>Part two</h2><p>Second</p></article>`,
	)

	puzzle, count, err := extractPuzzle(page, 1)
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("article count = %d, want 2", count)
	}
	if !strings.Contains(puzzle, "Part one") || strings.Contains(puzzle, "Part two") {
		t.Fatalf("part one context included the wrong articles: %q", puzzle)
	}
}

func TestExtractPuzzleReportsUnavailablePart(t *testing.T) {
	page := []byte(`<article class="day-desc"><p>Part one</p></article>`)
	puzzle, count, err := extractPuzzle(page, 2)
	if err == nil || puzzle != "" || count != 1 {
		t.Fatalf("extractPuzzle() = (%q, %d, %v), want empty puzzle, one article, and an error", puzzle, count, err)
	}
}

func TestSummarizeAppendsEscapedAnswer(t *testing.T) {
	dir := t.TempDir()
	answerPath := filepath.Join(dir, "answer.txt")
	summaryPath := filepath.Join(dir, "summary.md")
	if err := os.WriteFile(answerPath, []byte("<script>alert(1)</script>\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(summaryPath, []byte("Existing summary\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AOC_YEAR", "2026")
	t.Setenv("AOC_DAY", "4")
	t.Setenv("AOC_PART", "1")
	t.Setenv("GITHUB_STEP_SUMMARY", summaryPath)

	if err := summarize(answerPath); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(summaryPath)
	if err != nil {
		t.Fatal(err)
	}
	result := string(content)
	if !strings.HasPrefix(result, "Existing summary\n") {
		t.Fatalf("existing summary was replaced: %q", result)
	}
	if strings.Contains(result, "<script>") || !strings.Contains(result, "&lt;script&gt;") {
		t.Fatalf("summary did not escape answer HTML: %q", result)
	}
}

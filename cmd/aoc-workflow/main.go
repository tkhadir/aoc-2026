package main

import (
	"bytes"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	xhtml "golang.org/x/net/html"
)

const maxResponseSize = 10 << 20

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: workflow <prepare|summarize>")
	}

	switch args[0] {
	case "prepare":
		return prepare()
	case "summarize":
		if len(args) != 2 {
			return fmt.Errorf("usage: workflow summarize <answer-file>")
		}
		return summarize(args[1])
	default:
		return fmt.Errorf("unknown command %q; use prepare or summarize", args[0])
	}
}

func prepare() error {
	year, err := envInt("AOC_YEAR")
	if err != nil {
		return err
	}
	day, err := envInt("AOC_DAY")
	if err != nil {
		return err
	}
	part, err := envInt("AOC_PART")
	if err != nil {
		return err
	}
	if year < 2015 || year > 9999 {
		return fmt.Errorf("year must be 2015 or later")
	}
	if day < 1 || day > 25 {
		return fmt.Errorf("day must be between 1 and 25")
	}
	if part != 1 && part != 2 {
		return fmt.Errorf("part must be 1 or 2")
	}

	session := strings.TrimSpace(os.Getenv("AOC_SESSION"))
	if session == "" {
		return fmt.Errorf("configure the AOC_SESSION repository secret")
	}
	repository := os.Getenv("AOC_REPOSITORY")
	if repository == "" {
		repository = "GitHub Actions"
	}
	outputDir, err := requiredEnv("OUTPUT_DIR")
	if err != nil {
		return err
	}
	inputPath, err := requiredEnv("INPUT_PATH")
	if err != nil {
		return err
	}

	baseURL := fmt.Sprintf("https://adventofcode.com/%d/day/%d", year, day)
	page, _, err := fetch(baseURL, session, repository)
	if err != nil {
		return err
	}
	puzzle, articleCount, err := extractPuzzle(page, part)
	if err != nil {
		if articleCount > 0 && articleCount < part {
			return fmt.Errorf("part %d is not available yet", part)
		}
		return fmt.Errorf("no puzzle statement found; check AOC_SESSION and puzzle availability")
	}

	puzzleInput, contentType, err := fetch(baseURL+"/input", session, repository)
	if err != nil {
		return err
	}
	if len(bytes.TrimSpace(puzzleInput)) == 0 ||
		strings.Contains(strings.ToLower(contentType), "text/html") ||
		isHTML(puzzleInput) {
		return fmt.Errorf("Advent of Code did not return a valid puzzle input")
	}

	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return fmt.Errorf("create work directory: %w", err)
	}
	if err := os.WriteFile(filepath.Join(outputDir, "puzzle.md"), []byte(puzzle+"\n"), 0o600); err != nil {
		return fmt.Errorf("write puzzle statement: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(inputPath), 0o700); err != nil {
		return fmt.Errorf("create private input directory: %w", err)
	}
	if err := os.WriteFile(inputPath, puzzleInput, 0o600); err != nil {
		return fmt.Errorf("write private puzzle input: %w", err)
	}
	return nil
}

func envInt(name string) (int, error) {
	value, err := requiredEnv(name)
	if err != nil {
		return 0, err
	}
	number, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer", name)
	}
	return number, nil
}

func requiredEnv(name string) (string, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return "", fmt.Errorf("%s is required", name)
	}
	return value, nil
}

func fetch(url, session, repository string) ([]byte, string, error) {
	request, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, "", fmt.Errorf("create Advent of Code request: %w", err)
	}
	request.AddCookie(&http.Cookie{Name: "session", Value: session})
	request.Header.Set("User-Agent", fmt.Sprintf(
		"AoC workflow for %s (https://github.com/%s)",
		repository,
		repository,
	))

	client := &http.Client{Timeout: 30 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return nil, "", fmt.Errorf("could not retrieve Advent of Code data: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, "", fmt.Errorf("Advent of Code returned HTTP %d", response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponseSize+1))
	if err != nil {
		return nil, "", fmt.Errorf("read Advent of Code response: %w", err)
	}
	if len(body) > maxResponseSize {
		return nil, "", fmt.Errorf("Advent of Code response exceeds the 10 MiB limit")
	}
	return body, response.Header.Get("Content-Type"), nil
}

func extractPuzzle(page []byte, part int) (string, int, error) {
	document, err := xhtml.Parse(bytes.NewReader(page))
	if err != nil {
		return "", 0, fmt.Errorf("parse puzzle page: %w", err)
	}
	articles := make([]*xhtml.Node, 0, 2)
	var collect func(*xhtml.Node)
	collect = func(node *xhtml.Node) {
		if node.Type == xhtml.ElementNode && node.Data == "article" && hasClass(node, "day-desc") {
			articles = append(articles, node)
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			collect(child)
		}
	}
	collect(document)

	if part < 1 || part > len(articles) {
		return "", len(articles), fmt.Errorf("requested puzzle part is unavailable")
	}
	var statement strings.Builder
	for _, article := range articles[:part] {
		renderHTML(article, &statement, false)
	}
	puzzle := strings.TrimSpace(statement.String())
	if puzzle == "" {
		return "", len(articles), fmt.Errorf("puzzle statement is empty")
	}
	return puzzle, len(articles), nil
}

func hasClass(node *xhtml.Node, class string) bool {
	for _, attribute := range node.Attr {
		if attribute.Key != "class" {
			continue
		}
		for _, candidate := range strings.Fields(attribute.Val) {
			if candidate == class {
				return true
			}
		}
	}
	return false
}

func renderHTML(node *xhtml.Node, output *strings.Builder, inPre bool) {
	if node.Type == xhtml.TextNode {
		output.WriteString(node.Data)
		return
	}
	if node.Type != xhtml.ElementNode {
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			renderHTML(child, output, inPre)
		}
		return
	}

	switch node.Data {
	case "article", "blockquote", "br", "h2", "h3", "li", "ol", "p", "table", "tr", "ul":
		output.WriteByte('\n')
	case "pre":
		output.WriteString("\n```\n")
		inPre = true
	case "code":
		if !inPre {
			output.WriteByte('`')
		}
	case "img":
		for _, attribute := range node.Attr {
			if attribute.Key == "alt" && attribute.Val != "" {
				output.WriteByte(' ')
				output.WriteString(attribute.Val)
				output.WriteByte(' ')
			}
		}
	}

	for child := node.FirstChild; child != nil; child = child.NextSibling {
		renderHTML(child, output, inPre)
	}

	switch node.Data {
	case "article", "blockquote", "h2", "h3", "li", "ol", "p", "table", "tr", "ul":
		output.WriteByte('\n')
	case "pre":
		output.WriteString("\n```\n")
	case "code":
		if !inPre {
			output.WriteByte('`')
		}
	}
}

func isHTML(body []byte) bool {
	prefix := bytes.ToLower(bytes.TrimSpace(body))
	return bytes.HasPrefix(prefix, []byte("<!doctype html")) || bytes.HasPrefix(prefix, []byte("<html"))
}

func summarize(answerPath string) error {
	answer, err := os.ReadFile(answerPath)
	if err != nil {
		return fmt.Errorf("read generated answer: %w", err)
	}
	value := strings.TrimSpace(string(answer))
	if value == "" {
		return fmt.Errorf("generated solution returned an empty answer")
	}
	if len(value) > 10000 {
		return fmt.Errorf("answer is too long to add safely to the workflow summary")
	}

	year, err := requiredEnv("AOC_YEAR")
	if err != nil {
		return err
	}
	day, err := requiredEnv("AOC_DAY")
	if err != nil {
		return err
	}
	part, err := requiredEnv("AOC_PART")
	if err != nil {
		return err
	}
	summaryPath, err := requiredEnv("GITHUB_STEP_SUMMARY")
	if err != nil {
		return err
	}

	summary := formatSummary(year, day, part, value)
	file, err := os.OpenFile(summaryPath, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("open workflow summary: %w", err)
	}
	defer file.Close()
	if _, err := io.WriteString(file, summary); err != nil {
		return fmt.Errorf("write workflow summary: %w", err)
	}
	return nil
}

func formatSummary(year, day, part, answer string) string {
	return fmt.Sprintf(
		"## Advent of Code %s — jour %s, partie %s\n\n**Réponse**\n\n<pre>%s</pre>\n",
		year, day, part, html.EscapeString(answer),
	)
}

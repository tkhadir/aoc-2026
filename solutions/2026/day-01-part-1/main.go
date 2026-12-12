package main

import (
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

func parseIDs(input string) ([]int64, error) {
	fields := strings.Fields(input)
	if len(fields) == 0 {
		return nil, fmt.Errorf("input contains no IDs")
	}

	ids := make([]int64, 0, len(fields))
	for i, field := range fields {
		id, err := strconv.ParseInt(field, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("parse ID at position %d: %w", i+1, err)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func multiplyInt64(a, b int64) (int64, error) {
	if a == 0 || b == 0 {
		return 0, nil
	}
	if (a > 0 && b > 0 && a > math.MaxInt64/b) ||
		(a > 0 && b < 0 && b < math.MinInt64/a) ||
		(a < 0 && b > 0 && a < math.MinInt64/b) ||
		(a < 0 && b < 0 && b < math.MaxInt64/a) {
		return 0, fmt.Errorf("product overflow")
	}
	return a * b, nil
}

func solve(input string) (string, error) {
	ids, err := parseIDs(input)
	if err != nil {
		return "", err
	}

	counts := make(map[int64]int)
	for _, id := range ids {
		counts[id]++
	}
	if len(counts) < 3 {
		return "", fmt.Errorf("input contains fewer than three distinct IDs")
	}

	// Sort by frequency first; ascending IDs provide a deterministic rule for ties.
	ranked := make([]int64, 0, len(counts))
	for id := range counts {
		ranked = append(ranked, id)
	}
	sort.Slice(ranked, func(i, j int) bool {
		if counts[ranked[i]] == counts[ranked[j]] {
			return ranked[i] < ranked[j]
		}
		return counts[ranked[i]] > counts[ranked[j]]
	})

	product := int64(1)
	for _, id := range ranked[:3] {
		var err error
		product, err = multiplyInt64(product, id)
		if err != nil {
			return "", err
		}
	}

	return strconv.FormatInt(product, 10), nil
}

func main() {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, "read input:", err)
		os.Exit(1)
	}

	answer, err := solve(string(input))
	if err != nil {
		fmt.Fprintln(os.Stderr, "solve:", err)
		os.Exit(1)
	}
	fmt.Println(answer)
}

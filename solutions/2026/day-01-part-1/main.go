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
	ids := make([]int64, 0, len(fields))

	for i, field := range fields {
		id, err := strconv.ParseInt(field, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("parse ID %d (%q): %w", i+1, field, err)
		}
		if id < 0 {
			return nil, fmt.Errorf("ID %d (%q) must be non-negative", i+1, field)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func solve(input string) (string, error) {
	ids, err := parseIDs(input)
	if err != nil {
		return "", err
	}

	counts := make(map[int64]int64)
	for _, id := range ids {
		count := counts[id]
		if count == math.MaxInt64 {
			return "", fmt.Errorf("frequency count overflow for ID %d", id)
		}
		counts[id] = count + 1
	}
	if len(counts) < 3 {
		return "", fmt.Errorf("need at least three distinct IDs, found %d", len(counts))
	}

	type frequency struct {
		id    int64
		count int64
	}
	frequencies := make([]frequency, 0, len(counts))
	for id, count := range counts {
		frequencies = append(frequencies, frequency{id: id, count: count})
	}

	// Sort by frequency first; the ID is a deterministic tie-breaker.
	sort.Slice(frequencies, func(i, j int) bool {
		if frequencies[i].count != frequencies[j].count {
			return frequencies[i].count > frequencies[j].count
		}
		return frequencies[i].id > frequencies[j].id
	})

	product := int64(1)
	for i := 0; i < 3; i++ {
		if frequencies[i].id != 0 && product > math.MaxInt64/frequencies[i].id {
			return "", fmt.Errorf("overflow multiplying the three most common IDs")
		}
		product *= frequencies[i].id
	}

	return strconv.FormatInt(product, 10), nil
}

func main() {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read input: %v\n", err)
		os.Exit(1)
	}

	answer, err := solve(string(input))
	if err != nil {
		fmt.Fprintf(os.Stderr, "solve: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(answer)
}

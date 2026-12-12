package main

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

type idCount struct {
	id    uint64
	count int
}

func parseInput(input string) ([]uint64, error) {
	fields := strings.Fields(input)
	ids := make([]uint64, 0, len(fields))
	for i, field := range fields {
		id, err := strconv.ParseUint(field, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("parse ID %q at position %d: %w", field, i+1, err)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func solve(input string) (string, error) {
	ids, err := parseInput(input)
	if err != nil {
		return "", err
	}

	counts := make(map[uint64]int)
	for _, id := range ids {
		if counts[id] == int(^uint(0)>>1) {
			return "", fmt.Errorf("count overflow for ID %d", id)
		}
		counts[id]++
	}
	if len(counts) < 3 {
		return "", fmt.Errorf("need at least 3 distinct IDs, got %d", len(counts))
	}

	ranked := make([]idCount, 0, len(counts))
	for id, count := range counts {
		ranked = append(ranked, idCount{id: id, count: count})
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].count != ranked[j].count {
			return ranked[i].count > ranked[j].count
		}
		return ranked[i].id > ranked[j].id
	})

	product := uint64(1)
	for i := 0; i < 3; i++ {
		if ranked[i].id != 0 && product > ^uint64(0)/ranked[i].id {
			return "", fmt.Errorf("multiplication overflow for top IDs")
		}
		product *= ranked[i].id
	}

	return strconv.FormatUint(product, 10), nil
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

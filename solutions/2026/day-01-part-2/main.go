package main

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

type idFrequency struct {
	id    int64
	count int
}

const (
	minInt64 = -int64(^uint64(0)>>1) - 1
	maxInt64 = int64(^uint64(0) >> 1)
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
			return nil, fmt.Errorf("parse ID %d (%q): %w", i+1, field, err)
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

	frequencies := make(map[int64]int)
	for _, id := range ids {
		frequencies[id]++
	}
	if len(frequencies) < 3 {
		return "", fmt.Errorf("input contains only %d distinct IDs; three are required", len(frequencies))
	}

	leastCommon := make([]idFrequency, 0, len(frequencies))
	for id, count := range frequencies {
		leastCommon = append(leastCommon, idFrequency{id: id, count: count})
	}
	sort.Slice(leastCommon, func(i, j int) bool {
		if leastCommon[i].count == leastCommon[j].count {
			return leastCommon[i].id < leastCommon[j].id
		}
		return leastCommon[i].count < leastCommon[j].count
	})

	product := int64(1)
	for i := 0; i < 3; i++ {
		id := leastCommon[i].id
		if (id > 0 && (product > maxInt64/id || product < minInt64/id)) ||
			(id < 0 && ((product > 0 && id < minInt64/product) ||
				(product < 0 && (product < maxInt64/id || id < maxInt64/product)))) {
			return "", fmt.Errorf("multiplication overflow")
		}
		product *= id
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

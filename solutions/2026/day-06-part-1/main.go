package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func parseManual(input string) (map[int64][]int64, error) {
	adj := make(map[int64][]int64)
	scanner := bufio.NewScanner(strings.NewReader(input))
	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		left, right, ok := strings.Cut(line, "-")
		if !ok || strings.TrimSpace(left) == "" {
			return nil, fmt.Errorf("invalid connection on line %d: %q", lineNumber, line)
		}

		from, err := strconv.ParseInt(strings.TrimSpace(left), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid light ID on line %d: %q", lineNumber, left)
		}

		adj[from] = adj[from]
		if strings.TrimSpace(right) == "" {
			continue
		}
		seen := make(map[int64]bool)
		for _, value := range strings.Split(right, ",") {
			value = strings.TrimSpace(value)
			if value == "" {
				return nil, fmt.Errorf("empty neighbor on line %d", lineNumber)
			}
			to, err := strconv.ParseInt(value, 10, 64)
			if err != nil {
				return nil, fmt.Errorf("invalid neighbor ID %q on line %d", value, lineNumber)
			}
			if from == to {
				return nil, fmt.Errorf("self-connection for light %d on line %d", from, lineNumber)
			}
			if seen[to] {
				continue
			}
			seen[to] = true

			adj[from] = append(adj[from], to)
			adj[to] = append(adj[to], from)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read input: %w", err)
	}
	if len(adj) == 0 {
		return nil, fmt.Errorf("instruction manual is empty")
	}
	return adj, nil
}

func solve(input string) (string, error) {
	adj, err := parseManual(input)
	if err != nil {
		return "", err
	}

	bestID := int64(0)
	bestEccentricity := len(adj) + 1
	centerCount := 0

	for start := range adj {
		distance := make(map[int64]int, len(adj))
		queue := make([]int64, 0, len(adj))
		distance[start] = 0
		queue = append(queue, start)

		eccentricity := 0
		for head := 0; head < len(queue); head++ {
			current := queue[head]
			for _, next := range adj[current] {
				if _, visited := distance[next]; visited {
					continue
				}
				distance[next] = distance[current] + 1
				if distance[next] > eccentricity {
					eccentricity = distance[next]
				}
				queue = append(queue, next)
			}
		}

		if len(distance) != len(adj) {
			return "", fmt.Errorf("wire connections are disconnected")
		}
		if eccentricity < bestEccentricity {
			bestEccentricity = eccentricity
			bestID = start
			centerCount = 1
		} else if eccentricity == bestEccentricity {
			centerCount++
		}
	}

	if centerCount != 1 {
		return "", fmt.Errorf("grid does not have exactly one middle light")
	}
	return strconv.FormatInt(bestID, 10), nil
}

func main() {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	answer, err := solve(string(input))
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(answer)
}

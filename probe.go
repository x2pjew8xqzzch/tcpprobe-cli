package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Result summarises every attempt made against one target.
type Result struct {
	Target  string  `json:"target"`
	Sent    int     `json:"sent"`
	OK      int     `json:"ok"`
	Loss    float64 `json:"loss"`
	MinMS   float64 `json:"min_ms"`
	AvgMS   float64 `json:"avg_ms"`
	MaxMS   float64 `json:"max_ms"`
	LastErr string  `json:"last_error,omitempty"`
}

// readTargets loads host:port pairs from a plain text file. Blank lines,
// comments and duplicate entries are ignored.
func readTargets(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	seen := make(map[string]bool)
	targets := make([]string, 0, 16)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if !strings.Contains(line, ":") {
			return nil, fmt.Errorf("target %q is missing a port", line)
		}
		if seen[line] {
			continue
		}
		seen[line] = true
		targets = append(targets, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(targets) == 0 {
		return nil, fmt.Errorf("no targets found in %s", path)
	}
	return targets, nil
}

package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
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

// probeTarget dials one target cfg.Attempts times and keeps the latency
// distribution plus the last dial error.
func probeTarget(target string, cfg Config) Result {
	res := Result{Target: target, Sent: cfg.Attempts}
	var total time.Duration
	hasMin := false
	for attempt := 0; attempt < cfg.Attempts; attempt++ {
		start := time.Now()
		conn, err := net.DialTimeout("tcp", target, cfg.Timeout)
		elapsed := time.Since(start)
		if err != nil {
			res.LastErr = err.Error()
			continue
		}
		conn.Close()

		ms := float64(elapsed.Microseconds()) / 1000.0
		res.OK++
		total += elapsed
		if !hasMin || ms < res.MinMS {
			res.MinMS = ms
			hasMin = true
		}
		if ms > res.MaxMS {
			res.MaxMS = ms
		}
	}
	if res.OK > 0 {
		res.AvgMS = float64(total.Microseconds()) / 1000.0 / float64(res.OK)
	}
	res.Loss = float64(res.Sent-res.OK) / float64(res.Sent)
	return res
}

// runProbes fans the target list out over cfg.Workers goroutines.
func runProbes(targets []string, cfg Config) []Result {
	workers := cfg.Workers
	if workers > len(targets) {
		workers = len(targets)
	}
	jobs := make(chan int)
	results := make([]Result, len(targets))
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for index := range jobs {
				results[index] = probeTarget(targets[index], cfg)
			}
		}()
	}
	for index := range targets {
		jobs <- index
	}
	close(jobs)
	wg.Wait()
	return results
}

// sortResults reorders the report in place.
func sortResults(results []Result, key string) {
	switch key {
	case "avg":
		sort.SliceStable(results, func(i, j int) bool { return results[i].AvgMS < results[j].AvgMS })
	case "loss":
		sort.SliceStable(results, func(i, j int) bool { return results[i].Loss > results[j].Loss })
	default:
		sort.SliceStable(results, func(i, j int) bool { return results[i].Target < results[j].Target })
	}
}

// anyFailed reports whether at least one attempt did not connect.
func anyFailed(results []Result) bool {
	for _, r := range results {
		if r.OK < r.Sent {
			return true
		}
	}
	return false
}

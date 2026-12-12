package main

import (
	"testing"
	"time"
)

func TestParseFlagsDefaults(t *testing.T) {
	cfg, path, err := parseFlags([]string{"targets.txt"})
	if err != nil {
		t.Fatalf("parseFlags: %v", err)
	}
	if path != "targets.txt" {
		t.Fatalf("unexpected path %q", path)
	}
	if cfg.Workers != 8 || cfg.Attempts != 3 {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if cfg.Timeout != 2*time.Second {
		t.Fatalf("unexpected timeout %v", cfg.Timeout)
	}
}

func TestParseFlagsOverrides(t *testing.T) {
	cfg, _, err := parseFlags([]string{"--workers", "16", "--attempts", "5", "--sort", "loss", "--json", "hosts.txt"})
	if err != nil {
		t.Fatalf("parseFlags: %v", err)
	}
	if cfg.Workers != 16 || cfg.Attempts != 5 || cfg.SortBy != "loss" || !cfg.JSON {
		t.Fatalf("overrides not applied: %+v", cfg)
	}
}

func TestParseFlagsRejectsBadWorkers(t *testing.T) {
	if _, _, err := parseFlags([]string{"--workers", "0", "hosts.txt"}); err == nil {
		t.Fatal("expected an error for zero workers")
	}
}

func TestParseFlagsRejectsBadAttempts(t *testing.T) {
	if _, _, err := parseFlags([]string{"--attempts", "21", "hosts.txt"}); err == nil {
		t.Fatal("expected an error for too many attempts")
	}
}

func TestParseFlagsRequiresTargetsFile(t *testing.T) {
	if _, _, err := parseFlags([]string{"--workers", "4"}); err == nil {
		t.Fatal("expected an error when the targets file is missing")
	}
}

func TestSortResultsByAverage(t *testing.T) {
	results := []Result{
		{Target: "b:1", AvgMS: 4.2},
		{Target: "a:1", AvgMS: 1.1},
		{Target: "c:1", AvgMS: 2.6},
	}
	sortResults(results, "avg")
	if results[0].Target != "a:1" || results[2].Target != "b:1" {
		t.Fatalf("unexpected order: %+v", results)
	}
}

func TestSummaryLineCountsAttempts(t *testing.T) {
	results := []Result{{Sent: 3, OK: 3}, {Sent: 3, OK: 1}}
	if got := summaryLine(results); got != "4/6 attempts succeeded" {
		t.Fatalf("unexpected summary %q", got)
	}
}

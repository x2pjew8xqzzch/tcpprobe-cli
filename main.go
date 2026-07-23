// Command tcpprobe measures TCP connect latency across a list of targets.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

// Config holds the options for one probe run.
type Config struct {
	Workers  int
	Timeout  time.Duration
	Attempts int
	JSON     bool
	SortBy   string
}

const (
	exitFailed = 1
	exitUsage  = 2
)

// parseFlags validates the command line and returns the run config and the
// targets file path.
func parseFlags(args []string) (Config, string, error) {
	cfg := Config{}
	fs := flag.NewFlagSet("tcpprobe", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.IntVar(&cfg.Workers, "workers", 8, "concurrent probe workers (1..512)")
	fs.DurationVar(&cfg.Timeout, "timeout", 2*time.Second, "dial timeout per attempt")
	fs.IntVar(&cfg.Attempts, "attempts", 3, "attempts per target (1..20)")
	fs.BoolVar(&cfg.JSON, "json", false, "emit JSON instead of a table")
	fs.StringVar(&cfg.SortBy, "sort", "target", "sort order: target, avg, loss")
	if err := fs.Parse(args); err != nil {
		return cfg, "", err
	}
	if cfg.Workers < 1 || cfg.Workers > 512 {
		return cfg, "", fmt.Errorf("workers must be between 1 and 512")
	}
	if cfg.Attempts < 1 || cfg.Attempts > 20 {
		return cfg, "", fmt.Errorf("attempts must be between 1 and 20")
	}
	if cfg.Timeout <= 0 {
		return cfg, "", fmt.Errorf("timeout must be positive")
	}
	switch cfg.SortBy {
	case "target", "avg", "loss":
	default:
		return cfg, "", fmt.Errorf("unknown sort key %q", cfg.SortBy)
	}
	if fs.NArg() != 1 {
		return cfg, "", fmt.Errorf("expected exactly one targets file")
	}
	return cfg, fs.Arg(0), nil
}

func main() {
	cfg, path, err := parseFlags(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "tcpprobe: %v\n", err)
		fmt.Fprintln(os.Stderr, "usage: tcpprobe targets.txt --workers 16")
		os.Exit(exitUsage)
	}

	targets, err := readTargets(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "tcpprobe: %v\n", err)
		os.Exit(exitUsage)
	}

	results := runProbes(targets, cfg)
	sortResults(results, cfg.SortBy)

	if cfg.JSON {
		err = writeJSON(os.Stdout, results)
	} else {
		err = writeTable(os.Stdout, results)
		if err == nil {
			fmt.Fprintln(os.Stdout, summaryLine(results))
		}
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "tcpprobe: %v\n", err)
		os.Exit(exitFailed)
	}
	if anyFailed(results) {
		os.Exit(exitFailed)
	}
}

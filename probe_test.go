package main

import (
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func startListener(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			conn.Close()
		}
	}()
	return ln.Addr().String()
}

func TestProbeTargetSucceeds(t *testing.T) {
	addr := startListener(t)
	cfg := Config{Workers: 2, Timeout: time.Second, Attempts: 3}
	res := probeTarget(addr, cfg)
	if res.OK != 3 {
		t.Fatalf("expected 3 successes, got %d", res.OK)
	}
	if res.Loss != 0 {
		t.Fatalf("expected zero loss, got %v", res.Loss)
	}
	if res.MinMS > res.AvgMS || res.AvgMS > res.MaxMS {
		t.Fatalf("latency bounds out of order: %+v", res)
	}
}

func TestProbeTargetRecordsFailure(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := ln.Addr().String()
	ln.Close()

	cfg := Config{Workers: 1, Timeout: 200 * time.Millisecond, Attempts: 2}
	res := probeTarget(addr, cfg)
	if res.OK != 0 || res.Loss != 1 {
		t.Fatalf("expected full loss, got %+v", res)
	}
	if res.LastErr == "" {
		t.Fatal("expected the dial error to be recorded")
	}
}

func TestReadTargetsSkipsCommentsAndDuplicates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "targets.txt")
	body := "# audit list\n\n127.0.0.1:80\n127.0.0.1:80\n127.0.0.1:443\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write targets: %v", err)
	}
	targets, err := readTargets(path)
	if err != nil {
		t.Fatalf("readTargets: %v", err)
	}
	if len(targets) != 2 {
		t.Fatalf("expected 2 targets, got %d", len(targets))
	}
}

func TestReadTargetsRejectsMissingPort(t *testing.T) {
	path := filepath.Join(t.TempDir(), "targets.txt")
	if err := os.WriteFile(path, []byte("127.0.0.1\n"), 0o644); err != nil {
		t.Fatalf("write targets: %v", err)
	}
	if _, err := readTargets(path); err == nil {
		t.Fatal("expected an error for a target without a port")
	}
}

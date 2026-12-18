# tcpprobe-cli

A small TCP connect latency probe for environment audits. Point it at a file of
`host:port` targets and it dials each one from a worker pool, then reports the
min / avg / max connect time and the loss rate. Standard library only, so a Go
toolchain is the single dependency.

## Quick start

```sh
go run . targets.txt --workers 16
```

Targets are one per line. Blank lines and `#` comments are skipped, duplicates
are probed once, and a target without a port is rejected before any dialing
starts.

```text
# env-audits reachability list
db.internal:5432
cache.internal:6379
api.internal:443
```

## Flags

| Flag | Default | Notes |
| --- | --- | --- |
| `--workers` | `8` | Concurrent probe goroutines, 1..512 |
| `--timeout` | `2s` | Dial timeout for one attempt |
| `--attempts` | `3` | Attempts per target, 1..20 |
| `--sort` | `target` | `target`, `avg`, or `loss` |
| `--json` | `false` | JSON output instead of the table |

## Sample run

```text
$ go run . targets.txt --workers 4 --attempts 5
TARGET                SENT  OK  LOSS  MIN    AVG    MAX
api.internal:443      5     5   0%    1.20   1.44   1.91
cache.internal:6379   5     4   20%   0.44   0.51   0.60
db.internal:5432      5     5   0%    2.10   2.35   2.88
14/15 attempts succeeded
```

Loss is reported per target, so a single refused dial shows up as `20%` rather
than a silent success. A target that never connects keeps its last dial error
in the JSON output and stays in the table, which is why `--sort loss` puts the
worst rows first. `--json` keeps the same fields in snake_case, handy when the
run is piped into another check.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Every attempt connected |
| `1` | At least one attempt failed |
| `2` | Bad flags or an unreadable targets file |

## Tests

```sh
go test ./...
go vet ./...
```

The tests open throwaway listeners on `127.0.0.1`, so nothing leaves the
machine and no external service is required.

Source: https://github.com/x2pjew8xqzzch/tcpprobe-cli

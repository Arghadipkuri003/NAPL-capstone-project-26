# CPU Scheduling Simulator (Go)

A single-binary CPU scheduling simulator with a web GUI, REST API and SQLite history.

**Algorithms:** FCFS · SJF (non-preemptive) · SRTF · Priority (non-preemptive & preemptive) · Round Robin  
**Metrics:** CT, TAT, WT, RT, averages, CPU utilisation, throughput, idle-time handling  
**Extras:** animated Gantt chart, compare-all view, CSV export, saved runs in SQLite

## Run

### 1. Terminal / CLI Mode (Gantt Chart & Metric Table)
```bash
# Run with sample processes
go run . -sample -algo fcfs
go run . -sample -algo sjf
go run . -sample -algo rr -q 2
go run . -sample -algo priority

# Compare all algorithms in terminal
go run . -sample -compare

# Custom processes (PID:AT:BT:Priority) & CSV export
go run . -procs "P1:0:5:2,P2:1:3:1,P3:2:8:4" -algo rr -q 2 -csv result.csv

# Interactive CLI mode
go run . -cli
```

### 2. Web GUI Mode
```bash
go run .             # Opens server at http://127.0.0.1:8080
go run . -addr :9000 -db my.db
```

### 3. Tests
```bash
go test ./...
```
The SQLite driver (`mattn/go-sqlite3`) needs a C compiler (gcc / MinGW-w64 on Windows).
To avoid cgo, swap the import in `store/store.go` for `modernc.org/sqlite` and use driver name `"sqlite"`.

## Structure
```
main.go                 HTTP server, routes, embedded GUI
scheduler/scheduler.go  algorithms, validation, metrics, CSV writer
scheduler/*_test.go     hand-verified test cases
store/store.go          SQLite persistence
web/index.html          GUI (vanilla JS, no build step)
```

## API
| Method | Path | Purpose |
|---|---|---|
| POST | /api/simulate | run one algorithm |
| POST | /api/compare | run all algorithms |
| POST | /api/csv | download CSV report |
| POST/GET | /api/runs | save / list runs |
| GET/DELETE | /api/runs/{id} | load / delete a run |

Body: `{"algorithm":"rr","quantum":2,"processes":[{"pid":"P1","arrival":0,"burst":5,"priority":1}]}`

## Conventions
Integer time units, single CPU, lower priority number = higher priority. Ties: earlier arrival, then input order.
In Round Robin, processes arriving during a slice queue ahead of the preempted process.

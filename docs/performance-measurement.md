# Measure Ergo performance

Run `task perf` from the repository root. It builds the current CLI, creates a
temporary 1,500-task backlog with about 30,000 transactions, and writes the
results to `.scratch/perf/latest.json`. It does not change a real backlog.

The first `list --json` run has no Ergo cache. The runner then measures 30
separate processes for `list --ready`, `list --json`, `show`, and `claim`, plus
30 batches of four concurrent ready-list commands. It reopens the claimed task
outside each timed claim. The table reports median and 95th-percentile wall
time, median CPU time, and the highest peak memory
seen in single-process runs. The concurrent row reports batch wall time and
total CPU time; it leaves memory blank because process peaks may occur at
different moments. The JSON file keeps every sample and the fixture and
binary details so two runs can be compared. On Windows, Go does not expose
the child process's peak memory through `ProcessState`; the runner leaves that
field out and prints `unavailable`.

Use the same machine and `--machine` label when comparing two binaries:

```sh
go run ./scripts/perf --binary /path/to/ergo --machine "M5 Pro" \
  --output .scratch/perf/candidate.json
```

Compare wall time first. CPU time shows whether a command uses more processor
time even when wall time stays flat. Peak memory shows what one process demands;
several agents can multiply that demand. The first-use row has one sample, so
it has no 95th percentile. Run the command again when first-use behavior matters.

Run `task perf-scale` when a change touches cache loading, replay, or graph
queries. Its existing benchmarks measure how warm reads grow with current tasks
and with retained history. The scorecard does not measure cold operating-system
disk caches or competing writes. Keep it out of CI pass/fail gates because
runner load changes timings.

## Ergo 6.1.0 results

We ran the macOS arm64 release binary from Homebrew on December 3, 2026.
The MacBook Pro had an Apple M5 Pro, 48 GB of memory, and macOS 27.2.1.
Both generated backlogs kept their full history and journal. The 100-task
backlog had 2,245 log records, and the 1,500-task backlog had 30,380.

| Operation | 100 tasks median | 100 tasks p95 | 1,500 tasks median | 1,500 tasks p95 |
| --- | ---: | ---: | ---: | ---: |
| `list --ready` | 13.1 ms | 14.3 ms | 9.0 ms | 9.4 ms |
| `list --json` | 13.1 ms | 15.3 ms | 8.0 ms | 8.4 ms |
| `show` | 13.6 ms | 16.6 ms | 9.4 ms | 10.0 ms |
| Four concurrent ready lists (whole batch) | 19.4 ms | 27.7 ms | 12.7 ms | 15.4 ms |
| `claim` | 21.1 ms | 25.4 ms | 19.0 ms | 20.7 ms |

The runner timed 30 repeats per row, including process startup, and
discarded command output. The first `list --json` took **14.8 ms**
at 100 tasks and **161.4 ms** at 1,500 tasks, one sample each. The first
read of the larger backlog builds Ergo's replay cache. Later commands
reuse it. The smaller log stays below the 4 MiB cache threshold, so each
command replays its history. The operating system can keep file data in
memory throughout the run.

From the repo root, point the runner at an installed or extracted 6.1.0
release binary. Substitute your own machine label and use it for both runs.

```sh
for tasks in 100 1500; do
  go run ./scripts/perf --binary /opt/homebrew/bin/ergo --tasks "$tasks" \
    --machine "MacBook Pro (Apple M5 Pro, 48 GB, macOS 27.2.1)" \
    --output ".scratch/perf/6.1.0-${tasks}.json"
done
```

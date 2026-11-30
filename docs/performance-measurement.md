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

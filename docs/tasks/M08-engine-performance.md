# M08: Engine performance

### KS-090: Cumulative work tables
**Size:** L · **Depends on:** KS-012
**Scope.** Precompute, per calendar, cumulative working minutes at interval boundaries over the project span.
**Acceptance.** `WorkBetween` over five years costs O(log n).
**Tests.** Benchmarks; equivalence with the day-walking version on random inputs.

### KS-091: Fast Add and Sub
**Size:** M · **Depends on:** KS-090
**Scope.** Binary search on the cumulative table for `Add`/`Sub`.
**Acceptance.** `Add(t, one year)` under 5 microseconds (SPEC 4.5).
**Tests.** Benchmarks; property tests from KS-018 still pass.

### KS-092: Compact adjacency
**Size:** M · **Depends on:** none
**Scope.** Build predecessor/successor lists as flat index arrays once per run; avoid maps and repeated validation in the hot path.
**Acceptance.** Allocation count per run drops by at least 5x.
**Tests.** `go test -bench -benchmem`.

### KS-093: FS-only CPM within budget
**Size:** M · **Depends on:** KS-091, KS-092
**Scope.** Meet `cpm_fs_only` (150 ms). Currently over budget.
**Acceptance.** `make bench` shows ok.
**Tests.** `cmd/ksbench`.

### KS-094: Full CPM within budget
**Size:** M · **Depends on:** KS-093, KS-031, KS-050
**Scope.** Meet `cpm_full` (400 ms) with all link types, calendars, constraints.
**Acceptance.** `make bench` shows ok.
**Tests.** `cmd/ksbench`.

### KS-095: Incremental rescheduling
**Size:** XL · **Depends on:** KS-094
**Scope.** After one edit, recompute only the affected forward cone and backward cone.
**Acceptance.** Result equals a full reschedule on 1,000 random edits; median under 50 ms.
**Tests.** Differential test; budget `incremental_reschedule_one_edit`.

### KS-096: Benchmark tracking
**Size:** S · **Depends on:** KS-093
**Scope.** `make bench-json` writes results for comparison between commits.
**Acceptance.** Two runs can be diffed with a small script in `tools/`.
**Tests.** Script test.

### KS-097: Parallel independent subnetworks
**Size:** M · **Depends on:** KS-092
**Scope.** Schedule disconnected components concurrently.
**Acceptance.** Identical results to sequential runs; speed-up on a 4-component schedule.
**Tests.** Determinism test; benchmark.

### KS-098: Streaming load and save
**Size:** M · **Depends on:** none
**Scope.** Decode and encode project files without holding two full copies in memory.
**Acceptance.** Peak memory for a 50,000-activity file under 3x its size.
**Tests.** Memory benchmark.

### KS-099: Memory budget at 50,000 activities
**Size:** M · **Depends on:** KS-092
**Scope.** Whole pipeline under 500 MB for 50,000 activities.
**Acceptance.** Measured by a test behind a flag.
**Tests.** `cmd/ksbench -n 50000`.

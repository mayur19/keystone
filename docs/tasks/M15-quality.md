# M15: Testing, documentation, release

### KS-170: Engine coverage
**Size:** M · **Depends on:** none
**Scope.** Raise statement coverage of `internal/...` to at least 80 %.
**Acceptance.** `make cover` reports 80 % or more.
**Tests.** `make cover`.

### KS-171: Fuzz tests
**Size:** M · **Depends on:** none
**Scope.** Go fuzz targets for project file decoding and calendar arithmetic.
**Acceptance.** No panics after 10 minutes of fuzzing; corpus committed.
**Tests.** `go test -fuzz`.

### KS-172: Brute-force differential checker
**Size:** L · **Depends on:** KS-023, KS-030
**Scope.** An independent minute-by-minute scheduler for tiny networks (up to 8 activities, 2 weeks) used to cross-check CPM dates.
**Acceptance.** 10,000 random tiny networks agree with the engine.
**Tests.** Differential test.

### KS-173: Generator golden hashes
**Size:** S · **Depends on:** none
**Scope.** Commit SHA-256 of generated schedules for fixed seeds so generator changes are deliberate.
**Acceptance.** A changed hash fails with instructions.
**Tests.** Unit test.

### KS-174: User guide
**Size:** M · **Depends on:** KS-131
**Scope.** A guide covering files, calendars, links, constraints, progress, levelling and the Gantt.
**Acceptance.** Every SPEC section is reachable from the guide.
**Tests.** Doc review.

### KS-175: Sample projects
**Size:** S · **Depends on:** KS-012
**Scope.** Three sample projects (house build, plant shutdown, software release) written by hand.
**Acceptance.** They load and schedule without warnings.
**Tests.** Test that loads them.

### KS-176: Single check target
**Size:** S · **Depends on:** none
**Scope.** `make ci` runs format, vet, tests, conformance with the current minimum, and benchmarks in report mode.
**Acceptance.** Exit code reflects failures only for regressions.
**Tests.** Run it.

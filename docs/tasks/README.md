# Tasks

This folder breaks the rest of Keystone into tasks. Each task has an ID
(`KS-nnn`), a size, its dependencies, the scope, acceptance criteria, and the
tests that prove it is done. Error messages in the code that say "not
implemented (see task KS-nnn)" point here.

Sizes are relative: **S** is a focused change to one package, **M** is a
feature with its own tests, **L** touches several packages or needs real
design work, **XL** is a subsystem.

A task is done when:

1. its acceptance criteria hold,
2. the listed tests exist and pass,
3. `make check` passes,
4. any reference schedules it unlocks are added to `mustPass` in
   `internal/conform/conform_test.go`, and
5. SPEC.md is updated if behaviour was clarified.

## Milestones

| File | Area | Tasks |
|------|------|-------|
| [M01-calendars.md](M01-calendars.md) | Calendars | KS-010 to KS-019 |
| [M02-relationships.md](M02-relationships.md) | Relationship types and activity types | KS-020 to KS-029 |
| [M03-multi-calendar.md](M03-multi-calendar.md) | Multiple calendars and lags | KS-030 to KS-039 |
| [M04-constraints.md](M04-constraints.md) | Date constraints | KS-040 to KS-049 |
| [M05-progress.md](M05-progress.md) | Progress and the data date | KS-050 to KS-059 |
| [M06-levelling.md](M06-levelling.md) | Resources and levelling | KS-060 to KS-076 |
| [M07-import-export.md](M07-import-export.md) | XER and project XML | KS-080 to KS-089 |
| [M08-engine-performance.md](M08-engine-performance.md) | Engine performance | KS-090 to KS-099 |
| [M09-persistence-api.md](M09-persistence-api.md) | Commands, undo, persistence, HTTP API | KS-100 to KS-116 |
| [M10-gantt.md](M10-gantt.md) | Gantt rendering | KS-120 to KS-129 |
| [M11-editing.md](M11-editing.md) | Interactive editing | KS-130 to KS-139 |
| [M12-baselines-ev.md](M12-baselines-ev.md) | Baselines and earned value | KS-140 to KS-146 |
| [M13-structure.md](M13-structure.md) | WBS, codes, filters | KS-150 to KS-154 |
| [M14-paths-diagnostics.md](M14-paths-diagnostics.md) | Longest path, float paths, diagnostics | KS-160 to KS-165 |
| [M15-quality.md](M15-quality.md) | Testing, documentation, release | KS-170 to KS-176 |

149 tasks in total.

## Already done

The foundation is in place and is not listed as tasks:

* project model, validation and topological order (`internal/model`)
* weekly-pattern calendar arithmetic with both normalisations
  (`internal/calendar`)
* forward and backward passes for finish-to-start links with lags on one
  calendar, total and free float, milestones (`internal/cpm`)
* project file read, write and atomic save (`internal/projfile`)
* deterministic schedule generator (`internal/gen`, `cmd/ksgen`)
* conformance runner and 40 hand-worked reference schedules, 12 passing
  (`internal/conform`, `cmd/ksconform`)
* performance budgets and benchmark runner (`tests/perf/budgets.json`,
  `cmd/ksbench`); the FS-only CPM is currently over its 150 ms budget
* HTTP server with read endpoints and a static canvas Gantt
  (`internal/server`, `web/`)

## Suggested order

Calendars (M01) and relationship types (M02) unblock almost everything else.
Multiple calendars (M03), constraints (M04) and progress (M05) can then run
in parallel. Levelling (M06) needs M02 and M03. The Gantt work (M10) can
start at any time against FS-only generated schedules, but its frame-time
budget can only be met together with KS-107 (row windows) and KS-120 (typed
row store). Performance (M08) should start early: the budgets are tight and
retrofitting speed into a finished engine is much harder than designing for
it.

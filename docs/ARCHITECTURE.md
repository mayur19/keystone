# Architecture

Keystone has two halves: a scheduling engine and server written in Go with
only the standard library, and a browser client written in plain
TypeScript that draws the Gantt chart on a canvas. They talk over a small
JSON API.

```
                 ┌──────────────────────────── Go process ─────────────────────────────┐
 project.json ──▶│ projfile ──▶ model ──▶ cpm ──▶ level ──▶ (baseline / ev, planned)   │
 .xer / .xml  ──▶│ import (planned)          ▲                                         │
                 │                   calendar ┘                                         │
                 │                                      server ◀── command log / undo   │
                 └──────────────────────────────────────┬──────────────────────────────┘
                                                        │ JSON over HTTP
                                         ┌──────────────▼──────────────┐
                                         │ web/ (TypeScript, canvas)   │
                                         │ api.ts  gantt.ts  grid/edit │
                                         └─────────────────────────────┘
```

## Packages

| Package | Responsibility |
|---------|----------------|
| `internal/model` | Plain data types for projects, plus structural validation and topological ordering. No scheduling logic. |
| `internal/calendar` | Compiled calendars and working-time arithmetic: `NextWorkStart`, `PrevWorkEnd`, `Add`, `Sub`, `WorkBetween`. |
| `internal/cpm` | Forward and backward passes, floats, criticality. Later: constraints, progress, longest path, float paths, diagnostics. |
| `internal/level` | Resource usage profiles and serial levelling. Runs after `cpm` and only moves scheduled dates. |
| `internal/projfile` | The Keystone JSON file format: read, write, atomic save, model conversion. |
| `internal/gen` | Deterministic synthetic schedules for tests and benchmarks. |
| `internal/conform` | Loads the hand-verified reference schedules and compares engine output with them. |
| `internal/server` | HTTP API and static file serving. |
| `internal/errs` | `NotImplemented` errors carrying task IDs. |
| `cmd/keystone` | The server binary. |
| `cmd/ksgen`, `cmd/ksconform`, `cmd/ksbench` | Generator, conformance runner, performance budgets. |

Planned packages: `internal/importer/xer`, `internal/importer/mspdi`,
`internal/baseline`, `internal/ev`, `internal/command` (edit commands and
undo), `internal/store` (autosave and history).

## Data flow of a scheduling run

1. **Validate** the model (SPEC 3.9). Every problem is collected.
2. **Compile calendars** once per run (later: cache across runs).
3. **Order** activities topologically.
4. **Forward pass** over the order, then **backward pass** in reverse.
5. **Floats and flags.**
6. **Levelling** (optional) on a copy of the scheduled dates.
7. The result is a `cpm.Result` indexed like `Project.Activities`.

The engine is a pure function from model to result. It never mutates the
project. This keeps undo simple (replay commands against an immutable
snapshot) and lets the server answer reads while a reschedule runs.

## Design choices

**Minutes, not floating-point days.** All durations and floats are integer
working minutes. Fractional days lead to rounding drift over thousands of
activities; minutes are exact and still fit comfortably in an `int`.

**Two normalisations.** Every date is either start-type or finish-type (SPEC
4.2). Getting this right is most of what makes a scheduler agree with hand
calculations, so the calendar package owns it and nothing else re-implements
it.

**Wall-clock UTC.** Schedules are about working hours on a site, not
instants on the global timeline. Treating times as zoneless UTC removes
daylight-saving bugs entirely.

**Fixtures worked by hand.** Reference schedules are written from the
spec, not from engine output, and say how each value was derived. A
reference value that was copied from the engine proves nothing.

**Canvas, not DOM.** A 10,000-row Gantt chart built from DOM nodes cannot
scroll at 60 frames per second on a machine without a GPU. The client draws
only what is visible on a single canvas and keeps all row data in typed
arrays (planned, KS-120).

**No third-party Go modules, almost no npm.** The target machines build
offline. The Go side uses only the standard library; the web client's only
build dependency is the TypeScript compiler. Playwright is optional and only
used by the frame-time harness.

## Where the hard parts are

* **Calendar arithmetic at speed.** The current implementation walks day by
  day. Long lags and 24-hour calendars over multi-year projects need
  precomputed cumulative work tables with binary search (KS-090, KS-091).
* **Mixed relationship types with multiple calendars.** SS, FF and SF on
  different calendars with lags on a third calendar, plus milestones, is
  where most schedulers disagree with each other. The reference schedules
  pin down Keystone's answer.
* **Progress.** Retained logic versus progress override with partially
  complete chains, plus a data date, changes both passes.
* **Levelling.** Serial levelling over 10,000 activities and 40 resources in
  under two seconds needs efficient profile structures (interval trees or
  segment trees over time) and incremental updates as activities are placed.
* **Incremental rescheduling.** Dragging a bar must reschedule only the
  affected downstream cone and redraw within one frame.
* **Import.** XER encodes calendars in a nested text format inside a single
  field; project XML has its own duration and lag notations.

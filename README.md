# Keystone

Keystone is an open-source project scheduler for large, complex projects:
construction sites, plant shutdowns, big engineering programmes. It works
out the critical path, respects work calendars and date constraints, levels
resources so nobody is double-booked, tracks progress against a baseline,
and shows the result in a Gantt chart that stays fast at 10,000+ activities.

The engine and server are written in Go using only the standard library. The
web client is plain TypeScript drawing on a canvas. Everything builds
offline.

> **Status: early construction.** The foundation is in place: the project
> model, calendar arithmetic, critical path for finish-to-start links on one
> calendar, the file format, a schedule generator, a static Gantt, and the
> test infrastructure that measures everything else. The rest is specified in
> [`docs/SPEC.md`](docs/SPEC.md) and broken into 149 tasks in
> [`docs/tasks`](docs/tasks/README.md).

## Why

Scheduling tools for serious projects are expensive, closed and tied to
one vendor's desktop or server. Their results are hard to check. Keystone
aims to be a scheduler you can read, test and trust:

* **Checked against hand-worked examples.** Every behaviour is pinned down
  by reference schedules worked out on paper from the spec, with the
  working written down next to the expected dates.
* **Fast on real sizes.** Performance budgets for a 10,000-activity schedule
  are part of the repository and measured by a command, not promised in a
  slide deck.
* **Open formats.** A documented JSON project file, plus import from the
  exchange formats that common scheduling tools already write.

## Current status

| Area | Status |
|------|--------|
| Project model, validation, cycle detection | Done |
| Calendar arithmetic (weekly patterns, lunch breaks, 24-hour calendars) | Done |
| Calendar exceptions and holidays | Planned (KS-012) |
| CPM: finish-to-start links with lags and leads, milestones, total and free float | Done |
| CPM: SS, FF, SF links | Planned (KS-020 to KS-023) |
| Multiple calendars and lag calendars | Planned (KS-030, KS-031) |
| Constraints (SNET, FNET, SNLT, FNLT, MSO, MFO, ALAP) | Planned (KS-040 to KS-047) |
| Progress, data date, retained logic and progress override | Planned (KS-050 to KS-053) |
| Resource levelling | Planned (KS-060 to KS-076) |
| Baselines and earned value | Planned (KS-140 to KS-146) |
| XER and project XML import | Planned (KS-080 to KS-088) |
| Project file read, write, atomic save | Done |
| HTTP API (read endpoints) | Done |
| Gantt: static canvas draw | Done |
| Gantt: virtual scrolling, zoom, dependency lines, editing | Planned (KS-120 onwards) |
| Reference schedules | **12 / 40 passing** |
| FS-only CPM on 10,000 activities | **Over budget** (about 1.1 s, budget 150 ms) |

## Building

You need Go 1.21 or newer. The web client needs Node with npm (for the
TypeScript compiler only).

```sh
make build     # bin/keystone, bin/ksgen, bin/ksconform, bin/ksbench
make web       # compiles web/src to web/dist
make check     # gofmt, go vet, go test
```

## Running

```sh
make run                                  # serves a generated 10,000-activity schedule
bin/keystone -project plan.json           # serves your own project file
```

Then open <http://127.0.0.1:8080/>.

Generate schedules for testing:

```sh
bin/ksgen -n 10000 -seed 42 -fs-only -o big.json
```

## Measuring

```sh
make conform          # hand-worked reference schedules: pass/total by area
make conform-verbose  # every case, with the task that will unlock it
make bench            # engine performance against tests/perf/budgets.json
make perf-ui          # optional: Gantt frame-time budget in Chrome (Playwright)
```

The reference schedules live in [`tests/reference`](tests/reference). Each
file is a complete little project, the expected dates and floats, and notes
explaining how they were worked out. See SPEC section 15.

## Layout

```
cmd/            keystone server, generator, conformance runner, benchmark
internal/       model, calendar, cpm, level, projfile, gen, conform, server
web/            TypeScript canvas client
tests/reference hand-worked reference schedules
tests/perf      performance budgets and the browser frame-time harness
docs/           SPEC, ARCHITECTURE, ROADMAP, tasks
```

[`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) explains how the pieces fit
together and where the hard problems are.

## Contributing

Contributions are welcome. Start with [`CONTRIBUTING.md`](CONTRIBUTING.md)
and pick a task from [`docs/tasks`](docs/tasks/README.md).

## Licence

MIT. See [LICENSE](LICENSE).

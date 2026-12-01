# Roadmap

| Milestone | Outcome | Reference schedules unlocked |
|-----------|---------|------------------------------|
| M01 Calendars | Holidays, shifts, inheritance | R-030 |
| M02 Relationship types | SS, FF, SF, level of effort | R-020 to R-023 |
| M03 Multiple calendars | Activity calendars, lag calendars | R-031 to R-033 |
| M04 Constraints | All seven constraint types, negative float | R-040 to R-046 |
| M05 Progress | Actuals, data date, retained logic and override | R-050 to R-053 |
| M06 Levelling | Serial levelling within the 2 s budget | R-060 to R-065 |
| M07 Import and export | XER and project XML | |
| M08 Engine performance | All engine budgets met, incremental rescheduling | |
| M09 Persistence and API | Commands, undo, journal, full API | |
| M10 Gantt | Virtualised canvas within the frame budget | |
| M11 Editing | Drag, link, inline editing with live rescheduling | |
| M12 Baselines and EV | Variances and earned value | |
| M13 Structure | WBS summaries, codes, filters | |
| M14 Paths and diagnostics | Longest path, float paths, diagnostics | |
| M15 Quality | Coverage, fuzzing, differential checking, guide | |

A 1.0 release needs every reference schedule passing, every budget in
`tests/perf/budgets.json` met, and the frame-time harness passing without
`fixme` scenarios.

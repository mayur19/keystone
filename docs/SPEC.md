# Keystone specification

This document is normative. "Must" and "must not" are requirements; "should"
is a strong recommendation. Section numbers are stable and are cited by the
reference schedules (`tests/reference/*.json`, field `spec`) and by the
tasks in [`docs/tasks`](tasks/README.md). When the code and this document
disagree, the document wins until it is changed on purpose.

## 1. Scope and terms

1.1. Keystone schedules projects with up to at least 50,000 activities
using the critical path method (CPM), work calendars, date constraints,
progress, and resource levelling, and shows the result in an interactive
Gantt chart in the browser.

1.2. Terms:

* **Activity**: a unit of work with a duration, or a milestone with none.
* **Relationship** (link): a logic dependency from a predecessor to a
  successor, of type FS, SS, FF or SF, with an optional lag.
* **Early dates** (ES, EF): the earliest the activity can start and finish
  given logic, constraints and the data date.
* **Late dates** (LS, LF): the latest it can start and finish without
  delaying the project finish or breaking a constraint.
* **Scheduled dates** (Start, Finish): the dates the plan actually uses.
  They equal the early dates unless the activity is ALAP (6.7), levelled
  (section 9) or in progress (section 8).
* **Total float** (TF): LS minus ES, in working time.
* **Free float** (FF): how far an activity can slip without delaying any
  successor's early date (5.5).
* **Working minute**: the unit of all durations, lags and floats.

## 2. Time model

2.1. All date-times are wall-clock times with minute precision and no time
zone, written `YYYY-MM-DDTHH:MM`. The engine treats them as UTC so that
daylight-saving changes never move work.

2.2. Durations, lags and floats are integers in working minutes internally.
Files and the API express them in hours (`duration_h`, `lag_h`, `tf_h`);
values are rounded to the nearest minute on load.

2.3. A duration is measured on the activity's calendar. A lag is measured on
the calendar chosen by 5.4. Floats are reported on the activity's calendar.

2.4. The project start is an instant. An activity with no driving
predecessor starts at the first working instant of its own calendar at or
after the project start (or the data date, 8.2).

## 3. Project file format

3.1. A project file is a UTF-8 JSON object with `"format":
"keystone-project"` and `"version": 1`. Readers must reject other values
and unknown fields.

3.2. Top-level fields: `name`, `start`, `data_date` (optional),
`default_calendar`, `calendars`, `resources` (optional), `activities`,
`relationships`, `settings` (optional).

3.3. Calendar: `id`, `name`, `week` (map from `sun`..`sat` to a list of
`["HH:MM","HH:MM"]` intervals, sorted and non-overlapping, `24:00` allowed as
an end), `exceptions` (list of `{date, work}`; empty `work` makes the date a
holiday).

3.4. Activity: `id` (unique), `name`, `type` (`task` default,
`start_milestone`, `finish_milestone`, `level_of_effort`), `duration_h`,
`calendar`, `wbs`, `priority`, `constraint` (`{type, date}`), `progress`
(`{actual_start, actual_finish, remaining_h}`), `resources` (list of
`{resource, units}`).

3.5. Relationship: `pred`, `succ`, `type` (default `FS`), `lag_h` (may be
negative), `lag_calendar` (optional per-link override).

3.6. Settings: `lag_calendar` (`predecessor` default, `successor`, `24h`,
`project`), `progress_logic` (`retained` default, `override`), `level`,
`level_within_float`.

3.7. Writers must produce stable output: the same project always encodes to
the same bytes, with activities and relationships in model order.

3.8. Saving must be atomic: write a temporary file, then rename over the
target. A crash during save must leave either the old or the new file.

3.9. Validation (before scheduling) must report every problem it finds, not
only the first: duplicate IDs, unknown references, self links, duplicate
links, bad intervals, milestones with duration, constraints missing dates,
and relationship cycles (naming one activity on the cycle).

## 4. Calendars

4.1. A calendar is a weekly pattern of work intervals plus date exceptions.
Each activity uses its own calendar or the project default. A calendar with
no working time in its weekly pattern is invalid.

4.2. Arithmetic. Two normalisations apply everywhere:

* **Start-type** instants are moved forward to the next instant at which
  work can begin (`NextWorkStart`). With a 08:00-12:00, 13:00-17:00 day,
  12:00 normalises to 13:00 and Friday 17:00 to Monday 08:00.
* **Finish-type** instants are moved backward to the last instant at which
  work was being done (`PrevWorkEnd`). Monday 08:00 normalises to Friday
  17:00.

`Add(t, d)` starts from the start-normalisation of t and returns a
finish-type instant; `Sub(t, d)` starts from the finish-normalisation of t
and returns a start-type instant. `WorkBetween(a, b)` counts working
minutes in [a, b) and is negative when b < a. For every t and d > 0:
`WorkBetween(s, Add(s, d)) = d` and `Sub(Add(s, d), d) = s` where s is
start-normalised.

4.3. Exceptions replace the weekly pattern for one date. An exception with
no intervals is a holiday; one with intervals is a changed or extra work
day. Exceptions may fall on weekends.

4.4. Arithmetic must not loop forever: searches give up after 50 years and
report an error naming the calendar.

4.5. Calendar arithmetic over long spans must be faster than walking day by
day: an `Add` of one year must cost no more than a few microseconds once the
calendar is compiled (see 12.1).

## 5. Critical path method

5.1. The relationship network must be acyclic. Activities are processed in
a deterministic topological order (file order breaks ties).

5.2. Forward pass. For each activity, ES is the latest of: the project
start (2.4), the data date for unstarted work (8.2), each predecessor's
requirement (5.7), and early constraints (section 6). ES is then
start-normalised on the activity calendar (except for finish milestones,
5.6), and EF = Add(ES, duration).

5.3. Backward pass. Activities without successors take the project finish
(the latest EF of any activity) as their LF. Otherwise LF is the earliest
requirement from any successor (5.7), and late constraints apply (section
6). LF is finish-normalised (except for start milestones, 5.6), and
LS = Sub(LF, duration). Where a successor link constrains the late start
directly (SS, SF), LS is the earliest such requirement and LF = Add(LS,
duration) if that is earlier than the LF from other links.

5.4. Lags. A lag is a working-time offset applied to the link's driving
date. Negative lags (leads) are allowed. The lag calendar is chosen by the
relationship's `lag_calendar` if set, otherwise by the project setting:
`predecessor` (default), `successor`, `24h` (elapsed time, every minute
counts), or `project` (the project default calendar). The result of applying
a lag is then normalised on the successor's calendar.

5.5. Floats. TF = WorkBetween(ES, LS) on the activity calendar and may be
negative (6.8). FF is the minimum, over all successor links, of the working
time between the date the link requires and the successor's early date it
drives; for an activity with no successors FF = WorkBetween(EF, project
finish). FF must never exceed TF when TF >= 0.

5.6. Milestones. A finish milestone (and any zero-duration task) takes the
raw instant its predecessors require, so it sits at 17:00 on the day its
predecessor finishes, not at 08:00 the next day. A start milestone is
start-normalised forward. Symmetrically in the backward pass, a start
milestone driven by successors takes their raw late start, and a finish
milestone is finish-normalised.

5.7. Relationship types. With predecessor P, successor S and lag L:

| Type | Forward requirement on S | Backward requirement on P |
|------|--------------------------|---------------------------|
| FS | ES(S) >= EF(P) + L | LF(P) <= LS(S) - L |
| SS | ES(S) >= ES(P) + L | LS(P) <= LS(S) - L |
| FF | EF(S) >= EF(P) + L | LF(P) <= LF(S) - L |
| SF | EF(S) >= ES(P) + L | LS(P) <= LF(S) - L |

A requirement on EF(S) is converted to ES(S) = Sub(EF requirement,
duration). An activity can never start before the project start, even if an
FF or SF requirement would allow it (see reference R-023).

5.8. Multiple calendars. Each date is normalised on the calendar of the
activity it belongs to. A date carried across a link is first computed on
the lag calendar (5.4) and then normalised on the receiving activity's
calendar. This means late dates can carry float of less than a day when two
calendars have different working hours (reference R-031).

5.9. Longest path. The longest path is the chain of driving relationships
from the project finish back to the start. A link is driving when it
determines the successor's early date. The engine must report driving
flags per relationship and a longest-path flag per activity.

5.10. Float paths. Activities are grouped into float paths: path 1 is the
longest path; each further path follows the most critical remaining
driving chain. The engine must support at least the first 20 paths.

5.11. Diagnostics. Each run must report: open-ended activities (no
predecessor or no successor), constraints that cause negative float, links
whose lag exceeds 50 working days, out-of-sequence progress, and activities
whose scheduled dates differ from early dates and why.

## 6. Constraints

6.1. SNET (start no earlier than): ES >= date.

6.2. FNLT (finish no later than): LF <= date. May produce negative float.

6.3. SNLT (start no later than): LS <= date. May produce negative float.

6.4. FNET (finish no earlier than): EF >= date, so ES >= Sub(date,
duration).

6.5. MSO (mandatory start on): ES = LS = date, overriding logic in both
passes. Predecessors see the constrained LS.

6.6. MFO (mandatory finish on): EF = LF = date, overriding logic.

6.7. ALAP (as late as possible): early and late dates are computed as
normal; the scheduled dates are the late dates.

6.8. Negative float is reported, never hidden. A late constraint that is
earlier than the early dates makes TF negative on the constrained activity
and on every predecessor path that drives it.

6.9. Secondary constraints. An activity may carry one secondary constraint
from {SNET, FNET, SNLT, FNLT} in addition to its primary one. Conflicting
combinations must be rejected at validation.

## 7. Structure

7.1. WBS. Activities belong to a WBS node identified by a dotted code. The
engine must compute summary dates (earliest start, latest finish) and
summary float (minimum TF) per WBS node.

7.2. Activity codes are user-defined key/value classifications used for
grouping, filtering and levelling priority.

7.3. Level-of-effort activities have no duration of their own; their dates
span from the earliest start of their predecessors' driving dates to the
latest finish of their successors' driven dates and they never drive other
activities.

## 8. Progress

8.1. An activity is not started, in progress (actual start, no actual
finish) or complete (both actuals). Complete activities keep their actual
dates and are ignored by the forward pass except as predecessors whose EF is
their actual finish.

8.2. Data date. When a data date is set, no unstarted work and no
remaining work may be scheduled before it. An in-progress activity's
remaining duration starts at the data date (or later, per 8.3) and its
scheduled start is its actual start.

8.3. Out-of-sequence progress. When a successor has started before its
predecessor finished:

* **Retained logic**: the successor's remaining work still waits for the
  predecessor link as if the successor had not started.
* **Progress override**: links into a started successor are ignored for its
  remaining work.

8.4. Actual dates after the data date, and actual finishes without actual
starts, are validation errors.

## 9. Resources and levelling

9.1. A resource has a constant limit (`max_units`). An assignment requires
a constant number of units for the whole of the activity's scheduled
working time on the activity calendar.

9.2. Usage profiles. The engine must produce, for each resource, a
piecewise-constant usage profile over time from the scheduled dates.
Fractional units are allowed; comparisons use exact arithmetic on
hundredths of a unit.

9.3. Priority. The serial levelling algorithm repeatedly picks the next
activity to place from those whose predecessors are all placed. The default
order is: set priority (lower number first; unset priorities come after all
set ones), then earliest early start, then smallest total float, then
activity ID. The order must be configurable as a list of rules.

9.4. Placement. An activity is placed at the earliest time at or after its
logic-driven start (using already-placed predecessors' scheduled dates) at
which every assigned resource has enough free units for the whole
duration. Successors move with it through logic.

9.5. Levelling within float. When enabled, an activity is never delayed
past its late start. If no feasible slot exists within float, it stays at
its logic-driven start and the over-allocation is reported.

9.6. Splitting. When enabled, an activity may be split around peaks into
pieces of at least a configured minimum length; total work is unchanged.

9.7. Levelling must be deterministic and must not change early or late
dates; it changes only scheduled dates and reports each delay with its
cause.

## 10. Baselines and earned value

10.1. A baseline is a frozen copy of scheduled dates, durations and costs.
A project may keep up to 10 baselines and nominate one as current.

10.2. Variances: start, finish and duration variance against the current
baseline, in working days on the activity calendar.

10.3. Earned value per activity and rolled up by WBS: planned value,
earned value, actual cost, SV, CV, SPI, CPI, EAC (CPI method), ETC, VAC, as
of the data date, using linear spread of budget over baseline working time.

## 11. HTTP API

11.1. JSON over HTTP. `GET /api/health`, `GET /api/project`, `GET
/api/schedule`. Mutations use POST/PATCH/DELETE on `/api/activities/{id}`
and `/api/relationships/{pred}/{succ}`.

11.2. Errors are JSON `{"error": "...", "task": "KS-nnn"}`. Features not yet
built answer 501 with the task ID. Validation failures answer 422 with the
list of problems.

11.3. Every mutation is a command that can be undone; `POST /api/undo` and
`POST /api/redo` walk the command history.

11.4. `GET /api/schedule` must support row windows (`offset`, `limit`) so
the client never downloads more than it renders.

## 12. Performance

12.1. Budgets live in `tests/perf/budgets.json` and are measured on a
generated schedule of 10,000 activities (fixed seed) on the reference
machine: 4 cores, 16 GB, no GPU.

12.2. Engine budgets (median of 5 runs): load 300 ms, save 300 ms, CPM on
an FS-only network 150 ms, CPM with all features 400 ms, CPM plus levelling
2 s, incremental reschedule after one edit 50 ms.

12.3. Gantt budgets in Chrome: first paint 1.5 s; scroll and pan p95
frame time 16 ms with no frame over 50 ms; zoom p95 33 ms; dragging a bar
with live rescheduling p95 16 ms.

12.4. Budgets must not be relaxed to make a test pass.

## 13. Import and export

13.1. XER import reads the tab-separated table format exported by common
enterprise scheduling tools: `%T` table headers, `%F` field lists, `%R`
rows. Keystone must import projects, calendars (including their encoded
work patterns and exceptions), WBS, activities, relationships, resources,
assignments and constraints, and report everything it skips.

13.2. Project XML import reads the XML interchange format used by common
desktop project tools: calendars with week days and exceptions, tasks with
outline levels, predecessor links with lag formats, resources and
assignments.

13.3. Import is clean-room: written from public descriptions of the
formats and from sample files created for this project. No third-party
sample files are committed.

13.4. A round trip through Keystone's own format must preserve every field
Keystone models.

## 14. Web client

14.1. The Gantt chart is drawn on a canvas. Only visible rows and visible
time range are drawn (virtualisation), so cost does not grow with
schedule size.

14.2. The left pane is a grid with configurable columns (ID, name, dates,
floats, WBS, resources) and WBS grouping with expand and collapse.

14.3. The time scale supports zoom levels from hours to years with two-tier
headers, and shows non-working time shading for the default calendar.

14.4. Dependency lines are drawn between visible bars with orthogonal
routing; links to off-screen rows are drawn as stubs.

14.5. Editing: inline cell edit, drag to move, drag the end to change
duration, drag between bars to link. Every edit reschedules and redraws
within the budgets of 12.3.

## 15. Conformance

15.1. The reference schedules in `tests/reference` are small projects
worked out by hand. Each lists the spec sections it exercises and notes
showing the working. A case passes only if every expected value matches
exactly.

15.2. Once a case passes it must keep passing (`internal/conform`
`mustPass`).

15.3. New behaviour should arrive with new reference schedules. Expected
values are worked by hand from this document, never copied from engine
output.

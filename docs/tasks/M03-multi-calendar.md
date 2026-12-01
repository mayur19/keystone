# M03: Multiple calendars and lags

### KS-030: Activity calendars in both passes
**Size:** L · **Depends on:** KS-012
**Scope.** Remove the single-calendar restriction. Each activity's dates use
its own calendar; dates crossing a link are normalised on the receiving
activity's calendar (SPEC 5.8). Open-ended activities use the project finish
normalised on their own calendar.
**Acceptance.** R-031 and R-033 pass, including the 1 h of float on A in
R-031. Activities without predecessors start at their own calendar's first
working instant at or after the project start.
**Tests.** R-031, R-033 in `mustPass`; unit tests for a 24-hour activity
feeding a standard one and vice versa.

### KS-031: Project lag calendar setting
**Size:** M · **Depends on:** KS-030
**Scope.** Implement the four `lag_calendar` rules (SPEC 5.4) for all link
types, including leads.
**Acceptance.** R-032a, R-032b, R-032c pass. Negative lags work under every
rule.
**Tests.** Reference schedules in `mustPass`; a unit test per rule with a
lead.

### KS-032: Calendar cache
**Size:** S · **Depends on:** KS-030
**Scope.** Compile each calendar once per run and reuse compiled calendars
across runs while the calendar definitions are unchanged.
**Acceptance.** Rescheduling an unchanged 10,000-activity project compiles
zero calendars on the second run.
**Tests.** Unit test using a compile counter.

### KS-033: Per-relationship lag calendars
**Size:** S · **Depends on:** KS-031
**Scope.** Honour `Relationship.LagCalendar`, which overrides the project
rule for one link. Accept a rule name or a calendar ID.
**Acceptance.** A link with `lag_calendar: "24h"` in a project set to
`predecessor` behaves like R-032c.
**Tests.** Unit test; validation of unknown calendar IDs.

### KS-034: Percentage lags
**Size:** M · **Depends on:** KS-031
**Scope.** Allow `lag_pct` on a link: the lag is that share of the
predecessor's duration, rounded to the minute, measured on the lag calendar.
Mutually exclusive with `lag_h`.
**Acceptance.** FS with 50 % after a 40 h predecessor equals a 20 h lag.
Validation rejects both fields together.
**Tests.** Unit tests; file round trip.

### KS-035: Elapsed durations
**Size:** M · **Depends on:** KS-030
**Scope.** Allow an activity duration to be elapsed time (`duration_unit:
"elapsed"`), measured on a continuous calendar regardless of the activity
calendar, while start-normalisation still uses the activity calendar.
**Acceptance.** A 48 elapsed-hour curing activity starting Friday 08:00
finishes Sunday 08:00.
**Tests.** Unit tests; a reference schedule.

### KS-036: Float reporting units on mixed calendars
**Size:** S · **Depends on:** KS-030, KS-017
**Scope.** Report float both in hours and in days of the activity calendar,
and add a project setting to compute critical flags from hours or days.
**Acceptance.** On a four-tens activity, 10 h of float shows as 1 d.
**Tests.** Unit and API tests.

### KS-037: Multi-calendar reference schedules
**Size:** M · **Depends on:** KS-031
**Scope.** Write at least eight more hand-worked reference schedules with
three or more calendars, leads across weekends, night shifts and holidays
falling inside lags.
**Acceptance.** Each fixture has notes showing the working. All pass.
**Tests.** The fixtures, added to `mustPass`.

### KS-038: Project finish on mixed calendars
**Size:** S · **Depends on:** KS-030
**Scope.** Define and test the project finish when open ends are on
different calendars: the latest raw EF, then each open end
finish-normalises it on its own calendar.
**Acceptance.** An open end on four-tens finishing Thursday 17:30 and one on
standard finishing Friday 17:00: the four-tens activity's LF is Thursday
17:30 and its TF is zero.
**Tests.** Unit test; SPEC 5.3 updated if wording changes.

### KS-039: Critical threshold options
**Size:** S · **Depends on:** KS-036
**Scope.** Support "critical if TF <= threshold" with the threshold in hours
or days, and "critical if on the longest path" (after KS-160).
**Acceptance.** Options are exposed in the API and the Gantt colours follow
them.
**Tests.** Unit tests on R-005 with thresholds of 0 h and 8 h.

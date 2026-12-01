# M01: Calendars

### KS-010: Calendar library and inheritance
**Size:** M · **Depends on:** none
**Scope.** Let a calendar name a `base` calendar and override only some
weekdays and exceptions. Resolve inheritance when compiling. Reject cycles
and unknown bases at validation.
**Acceptance.**
- A derived calendar with no overrides behaves identically to its base.
- Overriding Friday only changes Friday; base exceptions still apply unless
  overridden by a derived exception on the same date.
- Inheritance chains of any depth resolve; cycles are validation errors
  naming the calendars involved.
**Tests.** `internal/calendar`: table tests on derived calendars;
`internal/model`: validation tests for unknown base and cycles; file round
trip in `internal/projfile`.

### KS-011: Exception validation
**Size:** S · **Depends on:** none
**Scope.** Validate calendar exceptions: dates parse, no duplicate dates in
one calendar, intervals sorted, non-overlapping and within 00:00-24:00.
**Acceptance.** Every rule produces a distinct validation problem listing
the calendar and date. All problems are reported in one pass (SPEC 3.9).
**Tests.** `internal/model` table tests, one per rule; `internal/projfile`
rejects malformed exception dates.

### KS-012: Exceptions in calendar arithmetic
**Size:** M · **Depends on:** KS-011
**Scope.** Remove the not-implemented error from `calendar.Compile` and make
every arithmetic function honour holidays and changed work days (SPEC 4.3).
**Acceptance.**
- Reference schedule R-030 passes.
- `Add`, `Sub`, `WorkBetween`, `NextWorkStart`, `PrevWorkEnd` all skip
  holidays and use exception intervals where present, including exceptions
  on weekends that add work.
- The round-trip identities of SPEC 4.2 hold on calendars with dense
  exceptions (property test).
**Tests.** `internal/calendar` tests for holidays at start, middle and end
of a span, consecutive holidays, a working Saturday, a half day; property
test over random exception sets; R-030 added to `mustPass`.

### KS-013: Calendar errors with context
**Size:** S · **Depends on:** none
**Scope.** When arithmetic gives up (SPEC 4.4) the error must name the
calendar, the starting instant and the amount being added.
**Acceptance.** `ErrNoWorkTime` is still matchable with `errors.Is`; the
message includes the calendar ID; scheduling errors name the activity.
**Tests.** A calendar whose only working day is an exception in the past;
assert the error text and `errors.Is`.

### KS-014: Night shifts across midnight
**Size:** M · **Depends on:** KS-012
**Scope.** Support shifts such as 22:00-06:00 written as `22:00-24:00` on
one day and `00:00-06:00` on the next. Arithmetic must treat the pair as one
continuous span: an instant at midnight between them is neither a valid
finish nor a gap.
**Acceptance.** `Add(Mon 22:00, 8h)` = `Tue 06:00`; `NextWorkStart(Tue
00:00)` = `Tue 00:00`; `PrevWorkEnd(Tue 00:00)` = `Tue 00:00`;
`WorkBetween(Mon 23:00, Tue 01:00)` = 120.
**Tests.** `internal/calendar` table tests for night shifts, including a
night shift that ends on a holiday.

### KS-015: Resource calendars
**Size:** M · **Depends on:** KS-012
**Scope.** Allow a resource to carry its own calendar (`Resource.Calendar`).
For now it affects only availability in profiles and levelling (KS-067); the
activity calendar still drives durations.
**Acceptance.** Validation rejects unknown resource calendars. The compiled
calendar set for a run includes every resource calendar exactly once.
**Tests.** `internal/model` validation; a unit test that compiling a project
with 40 resources sharing 3 calendars compiles 3 calendars.

### KS-016: Calendar statistics
**Size:** S · **Depends on:** KS-012
**Scope.** Expose hours per day (mode of working days), hours per week and
working days in a date range for each calendar.
**Acceptance.** Standard calendar reports 8 h/day and 40 h/week; four-tens
reports 10 and 40; continuous reports 24 and 168. Ranges honour exceptions.
**Tests.** `internal/calendar` tests.

### KS-017: Duration display units
**Size:** S · **Depends on:** KS-016
**Scope.** Durations and floats can be shown in hours, or in days using the
activity calendar's hours per day. Add a project setting
`display_hours_per_day` used when calendars differ, and expose both forms in
the API.
**Acceptance.** A 30 h activity on four-tens shows as 3 d; on standard as
3.75 d. `tf_d` is added to schedule rows.
**Tests.** `internal/server` response test; unit tests for the conversion.

### KS-018: Property tests for calendar identities
**Size:** M · **Depends on:** KS-012, KS-014
**Scope.** Randomised tests that generate calendars (1-4 intervals per day,
random weekly patterns, random exceptions, night shifts) and check the
identities of SPEC 4.2 for random instants and amounts, plus monotonicity
(`Add` is non-decreasing in both arguments).
**Acceptance.** 10,000 random checks run in under 2 s in `go test`; a
failing case prints a minimal reproduction.
**Tests.** The property test itself, seeded and deterministic.

### KS-019: Recurring exceptions
**Size:** M · **Depends on:** KS-012
**Scope.** Exceptions that repeat yearly on a fixed date or on the nth
weekday of a month (for example "last Monday of May"), with an optional
range of years. Expanded when the calendar is compiled for the project's
date range.
**Acceptance.** Expansion covers the project span plus a margin; a
recurring holiday that falls on a weekend does not shift (no observed-day
rules) unless `observed: "nearest_weekday"` is set.
**Tests.** Expansion unit tests across leap years; a schedule test where a
recurring holiday delays an activity.

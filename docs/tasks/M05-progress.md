# M05: Progress and the data date

### KS-050: Actual dates and remaining duration
**Size:** L · **Depends on:** none
**Scope.** Schedule in-progress and complete activities (SPEC 8.1, 8.2):
complete activities keep actuals; in-progress ones keep their actual start
and schedule remaining duration from the data date.
**Acceptance.** R-050 and R-052 pass. Late dates of complete activities
equal their actuals and their float is zero.
**Tests.** R-050, R-052 in `mustPass`; unit tests for a complete activity
with an open-ended successor.

### KS-051: Data date for unstarted work
**Size:** S · **Depends on:** KS-050
**Scope.** No unstarted activity may start before the data date.
**Acceptance.** R-053 passes. A data date on a non-working instant is
start-normalised per activity calendar.
**Tests.** R-053 in `mustPass`.

### KS-052: Retained logic
**Size:** M · **Depends on:** KS-050
**Scope.** Out-of-sequence successors keep waiting for their predecessors'
links for their remaining work (SPEC 8.3).
**Acceptance.** R-051a passes. Works for SS and FF links too.
**Tests.** R-051a in `mustPass`; unit tests with SS and FF.

### KS-053: Progress override
**Size:** M · **Depends on:** KS-050
**Scope.** Links into started successors are ignored for their remaining
work.
**Acceptance.** R-051b passes.
**Tests.** R-051b in `mustPass`.

### KS-054: Progress validation
**Size:** S · **Depends on:** KS-050
**Scope.** SPEC 8.4: actuals after the data date, finish without start,
finish before start, and remaining duration on complete activities are
validation errors.
**Acceptance.** Each rule produces its own problem text.
**Tests.** `internal/model` table tests.

### KS-055: Suspend and resume
**Size:** M · **Depends on:** KS-050
**Scope.** An in-progress activity may carry `suspend` and `resume` dates;
no work is scheduled between them. Remaining work after the data date
resumes at the later of the data date and the resume date.
**Acceptance.** An activity suspended Tuesday and resumed the next Monday
with 2 d remaining finishes Tuesday of the following week.
**Tests.** Unit tests; one reference schedule.

### KS-056: Percent complete types
**Size:** M · **Depends on:** KS-050
**Scope.** Duration percent complete (derived from remaining duration),
physical percent complete (entered) and units percent complete (from
assignments). Expose all three; earned value (KS-143) uses the configured
one.
**Acceptance.** A 10 d activity with 4 d remaining reports 60 % duration
complete.
**Tests.** Unit tests.

### KS-057: Expected finish dates
**Size:** S · **Depends on:** KS-050
**Scope.** An in-progress activity may set `expected_finish`, which
overrides remaining duration: remaining = working time from the data date to
the expected finish.
**Acceptance.** Remaining duration is recomputed and reported.
**Tests.** Unit test.

### KS-058: Out-of-sequence report
**Size:** S · **Depends on:** KS-052
**Scope.** List every link where the successor started before the
predecessor's link requirement was met, with the scheduling rule applied.
**Acceptance.** R-051a's A->B link is listed.
**Tests.** Unit test; included in diagnostics (KS-162).

### KS-059: Progress reference schedules
**Size:** M · **Depends on:** KS-052, KS-053, KS-055
**Scope.** At least ten more hand-worked reference schedules covering chains
of partially complete activities, suspended work, progress with constraints,
and progress on mixed calendars.
**Acceptance.** All pass with worked notes.
**Tests.** The fixtures, in `mustPass`.

# M02: Relationship types and activity types

### KS-020: Start-to-start links
**Size:** M · **Depends on:** none
**Scope.** Implement SS in both passes per SPEC 5.7, including the rule in
5.3 that SS constrains the predecessor's late start directly.
**Acceptance.** R-020 passes. An SS link with a negative lag works. An
activity with both FS and SS predecessors takes the latest requirement.
**Tests.** `internal/cpm` unit tests; R-020 in `mustPass`; at least two new
hand-worked reference schedules mixing SS and FS.

### KS-021: Finish-to-finish links
**Size:** M · **Depends on:** none
**Scope.** Implement FF in both passes, converting EF requirements to ES
(SPEC 5.7) and clamping to the project start.
**Acceptance.** R-021 and R-023 pass. An FF link into a milestone works.
**Tests.** `internal/cpm` unit tests; R-021, R-023 in `mustPass`.

### KS-022: Start-to-finish links
**Size:** M · **Depends on:** KS-020, KS-021
**Scope.** Implement SF in both passes.
**Acceptance.** R-022 passes. SF with zero lag and with a negative lag both
produce dates that satisfy the inequality in SPEC 5.7.
**Tests.** `internal/cpm` unit tests; R-022 in `mustPass`.

### KS-023: Mixed link types on one activity
**Size:** M · **Depends on:** KS-020, KS-021, KS-022
**Scope.** Combine requirements of all four link types into one ES and one
LF/LS per activity, handling the case where an FF requirement and an SS
requirement both bind.
**Acceptance.** A generated 10,000-activity schedule with all four link
types on one calendar schedules without error, and every link's inequality
holds in both passes (checked by an invariant test). No activity starts
before the project start.
**Tests.** Invariant test over generated schedules with five seeds; three
new reference schedules.

### KS-024: Free float for every link type
**Size:** M · **Depends on:** KS-023
**Scope.** Generalise free float (SPEC 5.5) so each link type measures slack
between the date it constrains and the successor date it drives.
**Acceptance.** FF never exceeds TF when TF >= 0 on any generated schedule.
FF of R-023's predecessor is 24 h.
**Tests.** Invariant test; unit test per link type.

### KS-025: Driving relationship flags
**Size:** M · **Depends on:** KS-023
**Scope.** Mark each relationship as driving when it determines the
successor's early date (ties: all tied links drive). Expose flags in the
result and the API.
**Acceptance.** In R-005, A->C, C->E and B->D drive; D->E does not.
Every activity with predecessors has at least one driving link unless a
constraint or the data date drives it, and the result says which.
**Tests.** Unit tests on reference networks; API field present.

### KS-026: One link per type between a pair
**Size:** S · **Depends on:** KS-023
**Scope.** Allow up to four links between the same two activities if their
types differ. Duplicate links of the same type remain errors.
**Acceptance.** An FS and an FF link between A and B are both honoured.
**Tests.** `internal/model` validation; `internal/cpm` behaviour.

### KS-027: Level-of-effort activities
**Size:** L · **Depends on:** KS-023
**Scope.** Implement SPEC 7.3: LOE activities span from their predecessors'
driving dates to their successors' driven dates, take no part in driving,
and their duration is derived.
**Acceptance.** An LOE between the start of A (SS) and the finish of C (FF)
spans exactly that period. LOEs never appear on the longest path. An LOE
whose span is negative is reported and given zero duration.
**Tests.** Unit tests; two reference schedules.

### KS-028: Zero-duration task semantics
**Size:** S · **Depends on:** none
**Scope.** Pin down and test that a `task` with zero duration behaves as a
finish milestone (SPEC 5.6), and that milestones accept only zero duration.
Warn in diagnostics when a task has zero duration.
**Acceptance.** Behaviour matches R-009 with M changed to a zero-duration
task. A warning is produced.
**Tests.** `internal/cpm` unit test; diagnostics test once KS-162 lands.

### KS-029: Relationship edge-case reference schedules
**Size:** M · **Depends on:** KS-023
**Scope.** Write at least ten more hand-worked reference schedules covering
leads larger than predecessor durations, chains of SS with lags, FF into a
start milestone, SF into a finish milestone, and diamonds with mixed types.
**Acceptance.** Each fixture has notes showing the working. All pass.
**Tests.** The fixtures themselves, added to `mustPass`.

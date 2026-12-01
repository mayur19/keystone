# M04: Date constraints

Each constraint task must update the conformance mapping in
`internal/cpm.constraintTask` so that, once done, the constraint no longer
reports not-implemented.

### KS-040: Start no earlier than
**Size:** S · **Depends on:** none
**Scope.** SNET in the forward pass (SPEC 6.1). The constraint date is
start-normalised on the activity calendar.
**Acceptance.** R-040 passes. A SNET date on a weekend moves to Monday
08:00.
**Tests.** R-040 in `mustPass`; unit test for a weekend date.

### KS-041: Finish no earlier than
**Size:** S · **Depends on:** KS-040
**Scope.** FNET (SPEC 6.4).
**Acceptance.** R-045 passes.
**Tests.** R-045 in `mustPass`.

### KS-042: Start no later than
**Size:** S · **Depends on:** none
**Scope.** SNLT in the backward pass (SPEC 6.3), including the LF derived
from the capped LS.
**Acceptance.** R-044 passes, including -16 h on both activities.
**Tests.** R-044 in `mustPass`.

### KS-043: Finish no later than
**Size:** S · **Depends on:** none
**Scope.** FNLT (SPEC 6.2).
**Acceptance.** R-041 passes.
**Tests.** R-041 in `mustPass`.

### KS-044: Mandatory start
**Size:** M · **Depends on:** KS-040, KS-042
**Scope.** MSO fixes ES and LS (SPEC 6.5), overriding logic in both passes.
Logic violations are reported in diagnostics.
**Acceptance.** R-042 passes. The violated A->B link is listed.
**Tests.** R-042 in `mustPass`; diagnostics test once KS-162 lands.

### KS-045: Mandatory finish
**Size:** M · **Depends on:** KS-041, KS-043
**Scope.** MFO fixes EF and LF (SPEC 6.6).
**Acceptance.** R-046 passes.
**Tests.** R-046 in `mustPass`.

### KS-046: As late as possible
**Size:** M · **Depends on:** none
**Scope.** ALAP scheduled dates are the late dates (SPEC 6.7). Successors of
an ALAP activity keep their own early dates computed from its early dates.
**Acceptance.** R-043 passes. Free float of an ALAP activity is zero.
**Tests.** R-043 in `mustPass`; unit test on successor dates.

### KS-047: Secondary constraints
**Size:** M · **Depends on:** KS-040, KS-041, KS-042, KS-043
**Scope.** One optional secondary constraint per activity (SPEC 6.9).
Validation rejects contradictory pairs (for example SNET later than FNLT
minus duration).
**Acceptance.** SNET plus FNLT on the same activity both apply; a
contradictory pair is a validation error naming both.
**Tests.** Unit and validation tests; one reference schedule.

### KS-048: Project must-finish-by date
**Size:** S · **Depends on:** KS-043
**Scope.** A project-level `must_finish_by` that acts as an FNLT on every
open end.
**Acceptance.** A must-finish-by two days before the computed finish gives
-16 h of float along the longest path.
**Tests.** Unit test; file round trip.

### KS-049: Negative float propagation and reference set
**Size:** M · **Depends on:** KS-044, KS-045, KS-048
**Scope.** Verify that negative float propagates through every predecessor
path (SPEC 6.8), including through SS and FF links, and write at least six
reference schedules mixing constraints with all link types.
**Acceptance.** All new fixtures pass with worked notes.
**Tests.** The fixtures, in `mustPass`.

# M14: Longest path, float paths, diagnostics

### KS-160: Longest path
**Size:** M · **Depends on:** KS-025
**Scope.** Trace driving links back from the project finish (SPEC 5.9).
**Acceptance.** In R-012 the longest path is S0, B, E, G, Z (A->C->E ties are also driving).
**Tests.** Unit tests.

### KS-161: Float paths
**Size:** L · **Depends on:** KS-160
**Scope.** Compute up to 20 float paths (SPEC 5.10).
**Acceptance.** Path numbers are deterministic.
**Tests.** Unit tests on reference networks.

### KS-162: Diagnostics report
**Size:** M · **Depends on:** KS-025
**Scope.** SPEC 5.11 diagnostics, in the result and the API.
**Acceptance.** Each diagnostic names the activities and links involved.
**Tests.** Unit tests.

### KS-163: Critical definitions
**Size:** S · **Depends on:** KS-160
**Scope.** Critical by float threshold or by longest path.
**Acceptance.** Both selectable.
**Tests.** Unit tests.

### KS-164: Driving path to an activity
**Size:** M · **Depends on:** KS-025
**Scope.** Trace the driving chain back from any selected activity.
**Acceptance.** Highlighted in the Gantt.
**Tests.** Unit and browser tests.

### KS-165: Schedule log
**Size:** S · **Depends on:** KS-162
**Scope.** Plain-text log of a run: settings, counts, warnings, timings.
**Acceptance.** Downloadable from the API.
**Tests.** Server test.

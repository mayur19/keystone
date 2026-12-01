# M12: Baselines and earned value

### KS-140: Baselines
**Size:** M · **Depends on:** KS-100
**Scope.** Capture, store and select baselines (SPEC 10.1).
**Acceptance.** Up to 10 per project; stored in the project file.
**Tests.** Unit and round-trip tests.

### KS-141: Variances
**Size:** S · **Depends on:** KS-140
**Scope.** Start, finish and duration variances (SPEC 10.2).
**Acceptance.** Values in working days on the activity calendar.
**Tests.** Unit tests.

### KS-142: Cost model
**Size:** M · **Depends on:** none
**Scope.** Budgeted cost per activity and per assignment (rate times units times hours).
**Acceptance.** Totals roll up exactly in cents.
**Tests.** Unit tests.

### KS-143: Earned value
**Size:** L · **Depends on:** KS-141, KS-142, KS-056
**Scope.** PV, EV, AC, SV, CV, SPI, CPI, EAC, ETC, VAC as of the data date (SPEC 10.3).
**Acceptance.** Hand-worked examples match to the cent.
**Tests.** Hand-worked tests.

### KS-144: Roll-up by WBS
**Size:** M · **Depends on:** KS-143, KS-151
**Scope.** Earned value per WBS node.
**Acceptance.** Sums of children equal the parent.
**Tests.** Unit tests.

### KS-145: Baseline bars
**Size:** M · **Depends on:** KS-140, KS-121
**Scope.** Draw the current baseline under each bar.
**Acceptance.** Toggle within one frame.
**Tests.** Browser tests.

### KS-146: Earned value reference cases
**Size:** M · **Depends on:** KS-143
**Scope.** At least eight hand-worked cases.
**Acceptance.** All pass with notes.
**Tests.** Fixtures.

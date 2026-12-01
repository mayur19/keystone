# M10: Gantt rendering

### KS-120: Typed row store
**Size:** M · **Depends on:** KS-107
**Scope.** Keep row data in typed arrays (start, finish, flags) fetched in windows.
**Acceptance.** Memory for 10,000 rows under 5 MB on the client.
**Tests.** Unit test in the browser harness.

### KS-121: Vertical scroll with virtualisation
**Size:** L · **Depends on:** KS-120
**Scope.** Draw only visible rows; smooth wheel and scrollbar scrolling.
**Acceptance.** Frame-time scroll scenario passes (SPEC 12.3).
**Tests.** Remove `fixme` from the scroll scenario.

### KS-122: Horizontal pan and time culling
**Size:** M · **Depends on:** KS-121
**Scope.** Pan the timeline; skip bars outside the visible time range.
**Acceptance.** Pan scenario passes.
**Tests.** Frame-time harness.

### KS-123: Zoom and two-tier headers
**Size:** L · **Depends on:** KS-122
**Scope.** Zoom from hours to years with suitable header tiers.
**Acceptance.** Zoom scenario passes; headers never overlap.
**Tests.** Frame-time harness; screenshot test.

### KS-124: Non-working time shading
**Size:** M · **Depends on:** KS-123
**Scope.** Shade weekends and holidays of the default calendar at day and hour zoom.
**Acceptance.** Shading matches the calendar for a year of dates.
**Tests.** Pixel sampling test.

### KS-125: Dependency lines
**Size:** L · **Depends on:** KS-121
**Scope.** Orthogonal routed lines for visible links; stubs for off-screen rows (SPEC 14.4).
**Acceptance.** Lines never cross bars of their own endpoints; scroll budget still met.
**Tests.** Screenshot tests; frame-time harness.

### KS-126: Configurable grid columns
**Size:** M · **Depends on:** KS-120
**Scope.** Choose, reorder and resize columns.
**Acceptance.** Choice persists across reloads.
**Tests.** Browser tests.

### KS-127: WBS grouping
**Size:** L · **Depends on:** KS-151
**Scope.** Group rows by WBS with expand and collapse and summary bars.
**Acceptance.** Collapsing a group of 2,000 rows stays within the frame budget.
**Tests.** Browser tests.

### KS-128: High-DPI and resize
**Size:** S · **Depends on:** none
**Scope.** Crisp drawing at any device pixel ratio; redraw on resize without flicker.
**Acceptance.** No blurry text at ratio 2.
**Tests.** Screenshot test.

### KS-129: Frame-time harness in the check
**Size:** M · **Depends on:** KS-121, KS-122, KS-123
**Scope.** Run the Playwright scenarios as `make perf-ui` against the generated schedule with no `fixme` left except editing.
**Acceptance.** All scenarios pass on the reference machine.
**Tests.** `tests/perf/gantt-frame.spec.ts`.

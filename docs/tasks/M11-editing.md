# M11: Interactive editing

### KS-130: Selection and keyboard navigation
**Size:** M · **Depends on:** KS-121
**Scope.** Select rows, move with arrows, page keys, home/end.
**Acceptance.** Keyboard scrolling keeps the selection visible.
**Tests.** Browser tests.

### KS-131: Drag to move with live rescheduling
**Size:** L · **Depends on:** KS-095, KS-110
**Scope.** Dragging a bar adds or moves an SNET constraint and reschedules live.
**Acceptance.** Drag scenario passes the frame budget.
**Tests.** Remove `fixme` from the drag scenario.

### KS-132: Drag to change duration
**Size:** M · **Depends on:** KS-131
**Scope.** Drag the bar end.
**Acceptance.** Duration snaps to the zoom level's unit.
**Tests.** Browser tests.

### KS-133: Drag to link
**Size:** M · **Depends on:** KS-131
**Scope.** Drag from one bar to another to create a link; type chosen by which ends are used.
**Acceptance.** Cycles are refused with a message.
**Tests.** Browser tests.

### KS-134: Inline cell editing
**Size:** M · **Depends on:** KS-126, KS-110
**Scope.** Edit name, duration, dates in the grid with validation messages.
**Acceptance.** Invalid input never reaches the server.
**Tests.** Browser tests.

### KS-135: Undo and redo in the client
**Size:** S · **Depends on:** KS-103
**Scope.** Keyboard shortcuts and buttons.
**Acceptance.** Undo restores the previous view position.
**Tests.** Browser tests.

### KS-136: Activity detail panel
**Size:** M · **Depends on:** KS-110
**Scope.** Edit links, constraints, resources and progress for the selected activity.
**Acceptance.** All fields in SPEC 3.4 editable.
**Tests.** Browser tests.

### KS-137: Resource histogram panel
**Size:** L · **Depends on:** KS-072
**Scope.** Histogram under the Gantt sharing its time axis.
**Acceptance.** Over-allocated periods highlighted.
**Tests.** Browser tests; frame-time harness for scrolling with the panel open.

### KS-138: Critical and float highlighting
**Size:** S · **Depends on:** KS-039
**Scope.** Filter or highlight critical, near-critical and longest-path activities.
**Acceptance.** Filters apply within one frame.
**Tests.** Browser tests.

### KS-139: Export the chart
**Size:** M · **Depends on:** KS-125
**Scope.** Export the visible chart as PNG and SVG.
**Acceptance.** SVG matches the canvas within a pixel tolerance.
**Tests.** Browser tests.

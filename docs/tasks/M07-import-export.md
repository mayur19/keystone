# M07: XER and project XML

### KS-080: XER tokenizer
**Size:** M · **Depends on:** none
**Scope.** Parse the tab-separated table format (`%T`, `%F`, `%R`, `%E`) into tables with typed access, handling the declared encoding.
**Acceptance.** Malformed lines report line numbers; a 50 MB file parses in under 2 s.
**Tests.** Tokenizer tests on files written by hand for this project (no third-party samples).

### KS-081: XER calendar decoding
**Size:** L · **Depends on:** KS-080
**Scope.** Decode the nested calendar data field (weekly patterns and exceptions encoded as day serial numbers) into `CalendarDef`.
**Acceptance.** Hand-made samples with holidays and half days decode to the expected intervals.
**Tests.** Decoder unit tests.

### KS-082: XER activities and links
**Size:** L · **Depends on:** KS-081
**Scope.** Map projects, WBS, activities, durations, constraints and relationships with lags.
**Acceptance.** A hand-made sample project imports and schedules to hand-worked dates.
**Tests.** Import test plus a reference schedule built from the import.

### KS-083: XER resources and assignments
**Size:** M · **Depends on:** KS-082
**Scope.** Map resources, limits and assignments.
**Acceptance.** Units and calendars survive import.
**Tests.** Unit tests.

### KS-084: Import report
**Size:** S · **Depends on:** KS-082
**Scope.** Every skipped table, field or value is listed with a reason.
**Acceptance.** Importing a file with an unknown table lists it and still succeeds.
**Tests.** Unit test.

### KS-085: Project XML reader
**Size:** L · **Depends on:** none
**Scope.** Stream-parse the project XML interchange format with `encoding/xml`: tasks, outline levels, links, resources, assignments.
**Acceptance.** A hand-made sample imports with WBS from outline levels.
**Tests.** Reader tests.

### KS-086: Project XML calendars
**Size:** M · **Depends on:** KS-085
**Scope.** Week days, working times and exceptions, including base calendars.
**Acceptance.** Exceptions spanning ranges expand to per-date exceptions.
**Tests.** Unit tests.

### KS-087: Project XML durations and lags
**Size:** M · **Depends on:** KS-085
**Scope.** Parse ISO-8601-style durations and the lag format codes (elapsed, percent).
**Acceptance.** Every lag format in the sample maps to the right Keystone lag.
**Tests.** Table tests.

### KS-088: Project XML export
**Size:** L · **Depends on:** KS-086, KS-087
**Scope.** Write the format so other tools can open Keystone schedules.
**Acceptance.** Export then import gives an equal model for every field both formats share.
**Tests.** Round-trip test on generated schedules.

### KS-089: CSV schedule export
**Size:** S · **Depends on:** none
**Scope.** `GET /api/schedule.csv` with selectable columns.
**Acceptance.** Opens in a spreadsheet with correct quoting.
**Tests.** Server test.

# M09: Commands, undo, persistence, HTTP API

### KS-100: Command model
**Size:** L · **Depends on:** none
**Scope.** Every mutation is a command applied to an immutable project snapshot, producing a new snapshot.
**Acceptance.** Commands are serialisable and replayable.
**Tests.** Unit tests.

### KS-101: Activity commands
**Size:** M · **Depends on:** KS-100
**Scope.** Add, update, delete activities; deleting removes its links.
**Acceptance.** Validation runs on the new snapshot; a rejected command leaves state unchanged.
**Tests.** Unit tests.

### KS-102: Relationship commands
**Size:** M · **Depends on:** KS-100
**Scope.** Add, update, delete links; reject cycles with the cycle path.
**Acceptance.** Cycle error names the path.
**Tests.** Unit tests.

### KS-103: Undo and redo
**Size:** M · **Depends on:** KS-100
**Scope.** Bounded history; redo cleared on a new command.
**Acceptance.** 100 random commands undone then redone restore every snapshot exactly.
**Tests.** Property test.

### KS-104: Autosave journal
**Size:** L · **Depends on:** KS-100
**Scope.** Append commands to a journal; periodic snapshots; recover after a crash.
**Acceptance.** Killing the process mid-write loses at most the last command; startup replays the journal.
**Tests.** Crash test that truncates the journal at every byte offset.

### KS-105: Open, save, new
**Size:** M · **Depends on:** KS-104
**Scope.** API to open a file, save, save as, and create a project.
**Acceptance.** Paths are confined to a configured directory.
**Tests.** Server tests including path traversal attempts.

### KS-106: Several open projects
**Size:** M · **Depends on:** KS-105
**Scope.** Project IDs in API paths.
**Acceptance.** Two projects edited concurrently stay independent.
**Tests.** Server tests with `-race`.

### KS-107: Row windows
**Size:** S · **Depends on:** none
**Scope.** `/api/schedule?offset&limit&fields` (SPEC 11.4).
**Acceptance.** A window of 200 rows of a 10,000-row schedule is under 50 KB.
**Tests.** Server tests.

### KS-108: Versioning and conflicts
**Size:** M · **Depends on:** KS-100
**Scope.** Responses carry a version; mutations with a stale `If-Match` get 409.
**Acceptance.** Concurrent edits are detected.
**Tests.** Server tests.

### KS-109: Request limits
**Size:** S · **Depends on:** none
**Scope.** Body size limits, timeouts, JSON strictness.
**Acceptance.** Oversized bodies get 413.
**Tests.** Server tests.

### KS-110: Mutation endpoints
**Size:** M · **Depends on:** KS-101, KS-102
**Scope.** Wire commands to POST/PATCH/DELETE routes (SPEC 11.1).
**Acceptance.** Each route returns the new version and the schedule delta.
**Tests.** Server tests.

### KS-111: Error contract tests
**Size:** S · **Depends on:** KS-110
**Scope.** Every error path returns the JSON shape of SPEC 11.2.
**Acceptance.** No handler returns plain text.
**Tests.** Table test over routes.

### KS-112: API benchmark
**Size:** S · **Depends on:** KS-107
**Scope.** Measure `api_schedule_roundtrip` end to end.
**Acceptance.** `make bench` reports it.
**Tests.** `cmd/ksbench`.

### KS-113: Change events
**Size:** M · **Depends on:** KS-110
**Scope.** Server-sent events stream schedule deltas to clients.
**Acceptance.** Two browser tabs stay in sync.
**Tests.** Server test with an SSE client.

### KS-114: Baseline API
**Size:** S · **Depends on:** KS-140
**Scope.** Create, list, select and delete baselines.
**Acceptance.** Routes documented in SPEC 11.
**Tests.** Server tests.

### KS-115: Levelling API
**Size:** S · **Depends on:** KS-061
**Scope.** `POST /api/level` with options; returns delays and overloads.
**Acceptance.** Matches the engine output.
**Tests.** Server tests.

### KS-116: Import API
**Size:** S · **Depends on:** KS-082, KS-085
**Scope.** Upload XER or project XML; returns the import report.
**Acceptance.** Large uploads stream to disk.
**Tests.** Server tests.

# M06: Resources and levelling

### KS-060: Resource units arithmetic
**Size:** S · **Depends on:** none
**Scope.** Represent units as integer hundredths everywhere in profiles and levelling (SPEC 9.2).
**Acceptance.** 0.5 + 0.5 equals 1.0 exactly; validation rejects units with more than two decimals.
**Tests.** `internal/level` unit tests.

### KS-061: Serial levelling core
**Size:** XL · **Depends on:** KS-023, KS-062
**Scope.** Serial levelling per SPEC 9.3 and 9.4: place activities in priority order at the earliest feasible slot, moving successors through logic.
**Acceptance.** R-060, R-062, R-064, R-065 pass. Early and late dates are unchanged.
**Tests.** Fixtures in `mustPass`; invariant test that no resource exceeds its limit after levelling a generated schedule.

### KS-062: Resource usage profiles
**Size:** M · **Depends on:** KS-060
**Scope.** Build piecewise-constant usage profiles per resource from scheduled dates on activity calendars.
**Acceptance.** Profile of R-062 before levelling shows 3 units on d1-d2; after, 2 units on d1-d4.
**Tests.** Unit tests; profile of a generated schedule sums to total assigned work.

### KS-063: Configurable priority rules
**Size:** M · **Depends on:** KS-061
**Scope.** Accept an ordered list of rules (priority, es, tf, ls, duration, id, codes) in settings and the API.
**Acceptance.** R-061 passes; reversing tf and es changes R-060's order as worked by hand.
**Tests.** R-061 in `mustPass`; unit tests per rule.

### KS-064: Levelling within float
**Size:** M · **Depends on:** KS-061
**Scope.** SPEC 9.5: never delay past late start; report unresolved overloads.
**Acceptance.** R-063 passes and reports the overload on R.
**Tests.** R-063 in `mustPass`.

### KS-065: Activities with several resources
**Size:** M · **Depends on:** KS-061
**Scope.** An activity is placed only when all its resources fit for the whole duration.
**Acceptance.** Two-resource activity waits for the later of the two availabilities.
**Tests.** Unit tests; one reference schedule.

### KS-066: Activity splitting
**Size:** L · **Depends on:** KS-061
**Scope.** SPEC 9.6: split around peaks with a minimum piece length; total work unchanged.
**Acceptance.** Split pieces never shorter than the minimum; finish is no later than without splitting.
**Tests.** Unit tests; two reference schedules.

### KS-067: Resource calendars in levelling
**Size:** M · **Depends on:** KS-015, KS-061
**Scope.** A resource is available only during its own calendar's working time.
**Acceptance.** Work assigned to a resource on a four-day calendar is not placed on Fridays.
**Tests.** Unit tests.

### KS-068: Levelling delay report
**Size:** M · **Depends on:** KS-061
**Scope.** For each delayed activity report the delay and the resource and activities that caused it.
**Acceptance.** Every delayed activity in R-060 has a cause entry naming R and A.
**Tests.** Unit test; API field.

### KS-069: Over-allocation report
**Size:** S · **Depends on:** KS-064
**Scope.** List remaining over-allocations as resource, period, required and available units.
**Acceptance.** R-063 lists one period on R.
**Tests.** Unit test.

### KS-070: Fast availability queries
**Size:** L · **Depends on:** KS-062
**Scope.** Replace linear profile scans with a segment tree or interval structure supporting earliest-fit queries.
**Acceptance.** Earliest-fit query is O(log n) amortised; levelling of 10,000 activities meets KS-071.
**Tests.** Benchmarks; equivalence test against the simple implementation on random inputs.

### KS-071: Levelling within budget
**Size:** L · **Depends on:** KS-070
**Scope.** Meet `cpm_full_plus_levelling` (2 s) in `tests/perf/budgets.json` on the generated 10,000-activity schedule with 40 resources.
**Acceptance.** `make bench` shows ok for the levelling budget.
**Tests.** `cmd/ksbench`.

### KS-072: Resource histogram API
**Size:** M · **Depends on:** KS-062
**Scope.** `GET /api/resources/{id}/profile?from&to&bucket=day|week` returns usage and limit per bucket.
**Acceptance.** Bucketed sums match the profile exactly.
**Tests.** `internal/server` tests.

### KS-073: Levelling with progress
**Size:** M · **Depends on:** KS-050, KS-061
**Scope.** Complete and in-progress activities are never moved; their usage is fixed in the profile.
**Acceptance.** Remaining work of an in-progress activity is not delayed by levelling.
**Tests.** Unit tests; reference schedule.

### KS-074: Levelling determinism
**Size:** S · **Depends on:** KS-061
**Scope.** Same input gives byte-identical output regardless of map iteration order.
**Acceptance.** Ten runs over a generated schedule produce identical results.
**Tests.** Determinism test.

### KS-075: Levelling reference schedules
**Size:** M · **Depends on:** KS-063, KS-065
**Scope.** At least ten more hand-worked levelling cases.
**Acceptance.** All pass with worked notes.
**Tests.** Fixtures in `mustPass`.

### KS-076: Time-varying resource limits
**Size:** M · **Depends on:** KS-061
**Scope.** Allow `limits: [{from, units}]` so availability changes over time.
**Acceptance.** A limit raised from 1 to 2 on d5 lets two activities overlap from d5.
**Tests.** Unit tests; one reference schedule.

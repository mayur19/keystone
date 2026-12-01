# M13: WBS, codes, filters

### KS-150: WBS tree
**Size:** M · **Depends on:** none
**Scope.** Build the WBS tree from dotted codes; validate gaps and ordering.
**Acceptance.** Missing parents are created implicitly and reported.
**Tests.** Unit tests.

### KS-151: WBS summaries
**Size:** M · **Depends on:** KS-150
**Scope.** Summary dates and float per node (SPEC 7.1).
**Acceptance.** Summary float equals the minimum child float.
**Tests.** Unit tests.

### KS-152: Activity codes
**Size:** M · **Depends on:** none
**Scope.** User-defined code types and values (SPEC 7.2).
**Acceptance.** Codes round-trip through the file format.
**Tests.** Unit tests.

### KS-153: Filters
**Size:** M · **Depends on:** KS-152
**Scope.** Filter expressions over fields and codes in the API.
**Acceptance.** Filtering 10,000 rows under 20 ms.
**Tests.** Server tests; benchmark.

### KS-154: Grouping and sorting
**Size:** M · **Depends on:** KS-153
**Scope.** Group by WBS or code, multi-key sort, in the API.
**Acceptance.** Stable sorts.
**Tests.** Server tests.

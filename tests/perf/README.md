# Performance harness

Two sets of budgets live in [`budgets.json`](budgets.json):

* **Engine budgets** (`budgets_ms`) are measured by `make bench`, which runs
  `cmd/ksbench` on a generated schedule of 10,000 activities. No browser
  is needed.
* **Gantt budgets** (`gantt`) are measured in Chrome by
  [`gantt-frame.spec.ts`](gantt-frame.spec.ts) with Playwright. This part
  is optional and needs Chrome plus `npm install` in this directory.

```sh
make build web          # bin/keystone and web/dist
cd tests/perf
npm install
npx playwright test
```

The frame test records the time between `requestAnimationFrame` callbacks
while it scrolls, pans, zooms and drags with real input events. A scenario
passes when the 95th percentile gap is under budget. At 60 Hz a frame is
16.7 ms, so the scroll budget of 16 ms means "never visibly drops a frame".

Rules:

1. Budgets are set for the reference machine (4 cores, 16 GB, no GPU,
   software rendering). Do not relax a budget to make a test pass; fix the
   code or open a discussion.
2. Scenarios for features that do not exist yet are marked `test.fixme`
   with the task that will enable them.
3. Use the fixed seed in `budgets.json` so every run measures the same
   schedule.

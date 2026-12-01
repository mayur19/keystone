# Contributing to Keystone

Thanks for helping. A few ground rules keep the project healthy:

1. **Pick a task.** Work is tracked in [`docs/tasks`](docs/tasks/README.md).
   Mention the task ID (`KS-nnn`) in your branch name and commit messages.
2. **Spec first.** If behaviour is unclear, settle it in
   [`docs/SPEC.md`](docs/SPEC.md) before writing code.
3. **Reference schedules are worked by hand.** New behaviour should come with
   new fixtures in `tests/reference`, with notes showing how each expected
   value was derived. Never copy expected values from engine output.
4. **No regressions.** Once a reference schedule passes, add it to
   `mustPass` in `internal/conform/conform_test.go`.
5. **Budgets are budgets.** Do not relax `tests/perf/budgets.json` to make a
   change pass.
6. **Standard library only** on the Go side, and no runtime npm
   dependencies in the web client.
7. Run `make check` and `make conform` before opening a pull request.

Commit messages follow `type: summary` with types `feat`, `fix`,
`refactor`, `docs`, `test`, `perf` and `chore`.

By contributing you agree that your work is released under the MIT licence.

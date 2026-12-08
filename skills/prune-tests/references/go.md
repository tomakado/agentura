# Go testing conventions

Sources: [Go wiki TestComments](https://go.dev/wiki/TestComments) (TC),
[Google Go style: decisions](https://google.github.io/styleguide/go/decisions) (GD) and
[best practices](https://google.github.io/styleguide/go/best-practices) (GB),
[TableDrivenTests](https://go.dev/wiki/TableDrivenTests), `go doc testing`, `go help test`.

Check the `go` line in `go.mod` before suggesting an API; `go vet`'s `stdversion`
check (part of `go test`) rejects APIs newer than that line.

| API | Since |
|-----|-------|
| `t.Cleanup` | 1.14 |
| `t.TempDir` | 1.15 |
| `t.Setenv` | 1.17 |
| fuzzing (`testing.F`) | 1.18 |
| per-iteration loop vars (no more `tt := tt`) | 1.22 |
| `t.Context`, `t.Chdir`, `b.Loop` | 1.24 |
| `testing/synctest.Test` / `Wait` | 1.25 |
| `t.ArtifactDir` | 1.26 |

## Naming

- **Exactly one top-level function per unit under test**: `TestFunc` for a
  function, `TestType_Method` for a method. Every case of that unit lives
  inside it, as table rows or `t.Run` subtests. Never use `TestFunc_CaseName`
  siblings (`TestParse_Empty`, `TestParse_Unicode`, `TestDiscount_BadPercent`).
  The `_` in a test name separates type and method, not unit and case.
  Several top-level tests for one unit get merged into one
  ([TC](https://go.dev/wiki/TestComments#table-driven-tests-vs-multiple-test-functions)).
- Subtest names are short, identifier-like and readable after `go test` rewrites
  them (spaces become `_`). Avoid `/` in names, since `-run` uses it as a separator.
  Each subtest must pass when run alone with `-run 'TestX/name'`.
- Failures must identify the case: the `t.Run` name does that for table rows.
  Never identify a row by its index. testify prints expected/actual and a diff
  for structs and slices itself.

## Structure

- Table rows: named struct fields (`{name: ..., in: ..., want: ...}`), loop body
  written once. A slice keeps a stable order. A `map[string]...` gives the names
  for free and randomizes the order.
- Error cases go in the same table, with a `wantErr error` field checked by
  `assert.ErrorIs` (and `require.NoError` for the success rows), as long as
  that's the only difference.
- When cases need genuinely different setup or assertions, don't force one
  table full of `if tc.special` branches. Keep one `TestFunc` and group
  inside it with `t.Run`: `t.Run("valid", ...)` with its table and
  `t.Run("invalid", ...)` with another. Groups and tables live inside the
  unit's function, not beside it.
- Compare whole values (`assert.Equal` on the struct or slice), not field by
  field. Check errors by identity (`assert.ErrorIs` / `assert.ErrorAs`), not
  by their strings. Compare JSON semantically (`assert.JSONEq`), not
  byte-for-byte.
- Never call `require` / `t.Fatal` from a goroutine the test started. It
  doesn't stop the test. Use `assert`, or send the error back to the test
  goroutine.
- Helpers call `t.Helper()` first. They do setup and may `t.Fatal`. Validation
  helpers return an `error` instead of failing the test themselves.
- `package foo_test` (black-box) for testing the public API. `export_test.go` to
  expose internals to it when needed.
- Fixtures and golden files go in `testdata/`. Regenerate goldens with an
  `-update` flag.
- Assertions: **use [testify](https://github.com/stretchr/testify)**.
  - `require` for preconditions: setup, errors that make the rest meaningless,
    nil values you're about to dereference. It stops the test like `t.Fatal`.
  - `assert` for the checks themselves. It continues like `t.Error`.
  - Argument order is `(t, expected, actual)`, the reverse of stdlib's got/want
    messages. Keep it consistent.
  - Use the specific helper over a generic boolean: `require.NoError(t, err)`,
    `assert.ErrorIs(t, err, ErrX)`, `assert.Equal(t, want, got)`,
    `assert.Len(t, xs, n)`, `assert.JSONEq(t, want, got)`, `assert.Empty`.
    Write `assert.Equal(t, 3, len(xs))`, not `assert.True(t, len(xs) == 3)`,
    because the failure message then shows both values.
  - Add a message argument only when the case name and the values don't
    already explain the failure.
  - If the project deliberately uses a different assertion library (gomega,
    gotest.tools, is), keep it and propose the switch in the report instead.
  - If the project uses plain stdlib checks, rewritten tests use testify and `go.mod` gets
    `github.com/stretchr/testify`. That's a new dependency, so list it in the
    report. Don't convert untouched files wholesale just to switch libraries.
    Within one file, don't mix testify with hand-written `if got != want`
    checks.
  - Don't use `testify/suite`. It doesn't support `t.Parallel` and hides setup
    in methods. Plain functions with subtests are the convention.
  - (The Go FAQ and Google style guide argue against assertion libraries.
    This skill follows the testify convention instead.)

## Speed and resources

- `time.Sleep` for synchronization: replace it with real synchronization
  (channels, `sync.WaitGroup`), an injected clock, or `synctest.Test` (1.25+).
  `synctest.Test` runs on a fake clock that only advances when every goroutine
  in its bubble is blocked. A sleep that waits on nothing (no goroutines or I/O
  involved) can simply be deleted.
- `t.TempDir()` instead of `os.TempDir()` + fixed names, or `os.MkdirTemp` +
  manual removal. A fixed path in the global temp dir leaks files and collides
  when packages run in parallel.
- `t.Setenv` / `t.Chdir` instead of mutating the process by hand. They panic
  under `t.Parallel`, which is correct: such tests can't run in parallel.
- `t.Parallel()` only for tests with no shared mutable state (globals, env, cwd,
  fixed file paths). After adding it, run with `-race -count=3 -shuffle=on`.
- Expensive setup shared by many tests: build it once (`sync.Once`, or a
  `TestMain` when it needs teardown) and only when it is read-only. Scope it to
  the tests that need it.
- Slow or external-dependency tests: `if testing.Short() { t.Skip(...) }`, or a
  `//go:build integration` tag, so the default `go test ./...` stays fast.
- Test cache: `go test ./...` caches passing packages. Tests that read env vars
  or files re-run whenever those change. Measure with `-count=1`, or you'll be
  timing cache hits. Don't run `go clean -cache` or `-testcache`: the cache is
  shared by every project on the machine. For a cold-build number, use
  `GOCACHE=$(mktemp -d) go test ./...` and remove that dir afterwards.
- Benchmarks: `for b.Loop() {}` (1.24+) instead of `b.N` loops with
  `ResetTimer`. Never mix the two.
- Measuring: `go test -count=1 -json ./... ` gives a per-test `Elapsed`.
  `go test -count=1 -v ./... 2>&1 | grep -- '--- ' | sort -t'(' -k2 -rn | head`
  gives a quick top list.

## Smells specific to Go

- `tt := tt` on go.mod ≥ 1.22: dead code (`go fix` removes it).
- `context.Background()` in tests on ≥ 1.24: use `t.Context()`.
- `reflect.DeepEqual`, or hand-written `if got != want { t.Errorf(...) }`
  chains: use `assert.Equal`.
- `assert.True(t, a == b)` / `assert.Nil(t, err)`: use `assert.Equal` /
  `require.NoError`, so the failure shows the values.
- `TestFunc_Case` siblings for one unit: merge them into `TestFunc`.
- `defer os.RemoveAll(dir)` after `os.MkdirTemp`: use `t.TempDir()`.
- A `TestMain` doing setup that only some tests need.

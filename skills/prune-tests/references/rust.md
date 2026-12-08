# Rust testing conventions

Sources: [Rust Book ch. 11](https://doc.rust-lang.org/book/ch11-00-testing.html),
[Cargo targets](https://doc.rust-lang.org/cargo/reference/cargo-targets.html),
[Cargo profiles](https://doc.rust-lang.org/cargo/reference/profiles.html),
[rustdoc: doctests](https://doc.rust-lang.org/rustdoc/write-documentation/documentation-tests.html),
matklad's [Delete Cargo Integration Tests](https://matklad.github.io/2021/02/27/delete-cargo-integration-tests.html)
and [How to Test](https://matklad.github.io/2021/05/31/how-to-test.html).

Check `edition` and `rust-version` in `Cargo.toml` before suggesting
edition-specific behavior (merged doctests and `unsafe` `set_var` are 2024).

## Layout and naming

- Unit tests: `#[cfg(test)] mod tests { use super::*; ... }` at the bottom of
  the file. Or put `#[cfg(test)] mod tests;` in the file with the body in
  `foo/tests.rs`, so editing tests doesn't rebuild the non-test lib.
- Integration tests in `tests/` see only the public API. **Every `tests/*.rs`
  file is its own crate and binary**: each one links the library and all
  dependencies again, and the binaries run one after another. Prefer a single
  `tests/it/main.rs` with `mod foo;` modules: Cargo discovers it automatically
  as target `it`, and you run one module with `cargo test --test it foo::`.
  On Cargo itself this was about 3x faster to compile and 5x smaller on disk.
- Shared helpers: one `support` module inside the single test binary. With
  several binaries use `tests/common/mod.rs`, not `tests/common.rs`, which
  becomes an empty test binary of its own. Helpers repeated across binaries
  cause `dead_code` warnings and `#[allow(dead_code)]` noise, which is another
  reason to consolidate.
- Test function names: snake_case, describing behavior
  (`rejects_empty_input`, `parse_duration_errors`), without a `test_` prefix.
  The `#[test]` attribute and the `tests` module already say it's a test.
  Clippy has an opt-in `redundant_test_prefix` lint for this. Drop the prefix
  on every test you touch, unless a lint config or style doc in the repo
  requires it.
- The module path is part of the test name (`parser::tests::rejects_empty`).
  Group with modules so `cargo test parser::` is a useful filter.

## Structure

- Repeated near-identical tests become one table-driven test. Without new
  dependencies, loop over `&[(label, input, want)]` and put `label` in the
  assert message so a failure names its case. If the repo already uses
  `rstest`, use `#[case::name(...)]`. Each case is then its own test that can
  fail and be filtered on its own.
- Return `Result<(), E>` and use `?` instead of chains of `unwrap()` in setup.
- `#[should_panic(expected = "...")]`, never a bare `#[should_panic]`, which
  passes on any panic, including the wrong one.
- `#[ignore = "reason"]`, never a bare `#[ignore]`. A dead ignored test with no
  reason or tracking issue is a candidate for deletion.
- Plain `assert!` / `assert_eq!` with a message when the values alone don't
  explain the failure. Compare whole values (`assert_eq!(parse(x), Ok(want))`)
  rather than `is_ok()` followed by `unwrap()`.
- Snapshot tests (`insta`): review snapshot changes rather than accepting them
  blindly. Snapshots that nobody reads are tautologies.
- `proptest`: commit `proptest-regressions/`, and promote interesting failing
  inputs into ordinary tests.
- Doc examples are tests too. They use `?` rather than `unwrap`, and `no_run`
  or `text` rather than `ignore`.

## Speed, disk and memory

- Measure build and run separately. `cargo test --no-run` times the build, and
  `cargo test --timings` writes a per-unit HTML report. `du -sh target` before
  and after shows the disk cost. For Rust suites the build is usually the cost,
  not the run.
- Too many test binaries is the classic waste: consolidate `tests/*.rs` into
  `tests/it/`. Optionally set `autotests = false` plus an explicit
  `[[test]] name = "it" path = "tests/it/main.rs"` so stray files don't become
  binaries.
- Doctests: before edition 2024, each doc example is a separate compile. On a
  big internal crate with editions ≤ 2021, `[lib] doctest = false` (keeping
  `cargo test --doc` in CI) can be a large win. Edition 2024 merges them.
- Debug info: test builds inherit `[profile.dev]` (`debug = 2`).
  `debug = "line-tables-only"` keeps file:line backtraces and shrinks
  `target/` and link time. Set it on `[profile.dev]`, not only
  `[profile.test]`: if dev and test differ, `cargo build` and `cargo test`
  each compile the library separately. This is a project-wide setting, so
  propose it rather than applying it silently.
- Shared state: tests are threads in one process. Fixed file paths, the
  current directory and env vars are shared, which leads to flakiness or
  `--test-threads=1` workarounds. Use a unique temp dir per test. In edition
  2024 `std::env::set_var` is `unsafe` because it isn't thread-safe, so a
  `set_var` in a test is a bug. Pass configuration explicitly instead.
- Slow tests: `#[ignore = "slow: hits network"]`, or a runtime env-var gate.
  Don't use `cfg` (matklad: never hide slow tests with conditional
  compilation).
- `thread::sleep` for synchronization: replace it with channels or joins, or
  inject a clock.
- cargo-nextest, where the repo already uses it, runs each test in its own
  process (isolation and retries). It doesn't run doctests, so pair it with
  `cargo test --doc`.

## Smells specific to Rust

- `assert!(r.is_err())` where the error variant matters. Use
  `assert_eq!(r, Err(Error::X))` or `assert!(matches!(r, Err(Error::X)))`.
- Tests of derived impls (`Debug` output, `Clone`, `PartialEq` of a derive).
  They test the compiler.
- `#[allow(dead_code)]` scattered over test helpers.
- `unwrap()` chains in setup that hide which step failed.

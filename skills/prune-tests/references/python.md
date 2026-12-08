# Python testing conventions (pytest first)

Sources: [pytest good practices](https://docs.pytest.org/en/stable/explanation/goodpractices.html),
[fixtures](https://docs.pytest.org/en/stable/how-to/fixtures.html),
[parametrize](https://docs.pytest.org/en/stable/how-to/parametrize.html),
[flaky tests](https://docs.pytest.org/en/stable/explanation/flaky.html),
[tmp_path](https://docs.pytest.org/en/stable/how-to/tmp_path.html),
[unittest.mock](https://docs.python.org/3/library/unittest.mock.html).

Check `pytest --version` and `requires-python` first. pytest 9.0+ added
`[tool.pytest]` native TOML config and `strict = true`. Many suites still use
`[tool.pytest.ini_options]`.

## Layout and naming

- `tests/` outside the package, with `src/` layout. Files are `test_*.py`, and
  functions are `test_<behavior>`:
  `test_remove_raises_when_stock_insufficient`, not `test_remove_2`.
- Classes (`class TestStock:`, no `__init__`) only for grouping. A
  `unittest.TestCase` suite can't use fixtures or parametrize. Migrate it only
  if the user wants that, and file by file.
- Shared fixtures go in `conftest.py` at the narrowest directory that needs
  them. Don't import fixtures into test modules.
- With the default `prepend` import mode and no `__init__.py` in `tests/`,
  test file basenames must be unique. Remember this when moving or merging
  files. Don't switch an existing suite to `--import-mode=importlib` if tests
  import each other or import helpers from `tests/`.

## Structure

- Use a plain `assert`. pytest shows the subexpression values on failure.
- Copy-pasted tests that differ only in data become one
  `@pytest.mark.parametrize` test. Give cases readable ids (`ids=[...]` or
  `pytest.param(..., id="lowercase-category")`). That also replaces `for`
  loops inside a test, which hide which case failed and stop at the first one.
  Don't mutate parameter values, because they aren't copied between cases.
- Exceptions: `with pytest.raises(Err, match=r"..."):` wrapping only the
  raising call, which goes last in the block. Replace `try: ...; assert False
  / except Err: pass` with it. Don't use `pytest.raises(Exception)`.
- Floats: `pytest.approx` (pass `abs=` when comparing to 0).
- Fixtures over setup/teardown methods. Prefer `yield` fixtures, one
  state-changing action each, with their own teardown. When a test needs
  several instances, use a factory fixture.
- Markers: register them (`markers = [...]`), and enable `--strict-markers`
  if the project agrees. Unregistered markers are silently ignored typos.
- `xfail(strict=True)` for known bugs, `skip` / `skipif` for unmet conditions.
  A permanent non-strict xfail is a test nobody runs.

## Doubles and isolation

- Patch where the name is looked up (`mymodule.thing`, not `lib.thing`).
  Use `autospec=True` so mocks fail on wrong signatures. Prefer passing
  dependencies explicitly over patching.
- `monkeypatch` for env, attributes and cwd, because it undoes itself.
  `os.environ[...] = ...` in a test leaks into the rest of the suite.
- A test that patches a method and then asserts the patched return value tests
  `unittest.mock`. Delete it.
- Time: `time-machine` (or freezegun if it's already in the repo) or an
  injected clock instead of sleeping. freezegun scans every loaded module, and
  that gets slow in big projects.

## Speed and resources

- Measure first: `pytest --durations=10 --durations-min=0.1`. Collection time
  is `pytest --collect-only -q`. Set `testpaths` so pytest doesn't crawl the
  repo. `norecursedirs` *replaces* the defaults, so extend it, don't
  overwrite it.
- Expensive read-only setup: widen the fixture scope (`module` / `session`).
  For files, use `tmp_path_factory` (session-scoped) instead of `tmp_path`.
  Only share what no test mutates. If tests need to modify it, give them a
  per-test copy.
- Files: `tmp_path` (per test) instead of fixed paths in the cwd or repo.
  pytest keeps the last 3 runs' temp dirs under
  `$TMPDIR/pytest-of-$USER/` (`tmp_path_retention_count`,
  `tmp_path_retention_policy = "failed"` to keep only failures). Never point
  `--basetemp` at a real directory, because pytest wipes it.
- `time.sleep` in tests or fixtures: delete it if nothing asynchronous is going
  on. Otherwise wait on an event or condition, or poll with a timeout.
- Parallel: `pytest-xdist` (`-n auto`) if it's already a dependency or the user
  agrees. Session fixtures run once *per worker*, and tests touching shared
  files, ports or DBs need per-worker isolation (`worker_id`). Use
  `pytest-randomly` / `-p randomly` to expose order dependence.
- DB tests: wrap each test in a transaction and roll it back, instead of
  recreating the schema each time.
- Artifacts a run leaves: `.pytest_cache/` (`-p no:cacheprovider` disables
  it, but also `--lf`/`--ff`), `__pycache__/` (`PYTHONDONTWRITEBYTECODE=1`),
  `.hypothesis/`, and leftover `.coverage.*` (parallel coverage without
  `coverage combine`). These are normal and ignored by git. Mention them if
  they grow large, but the real target is files tests write *outside* these
  places.
- Hypothesis: keep `max_examples` modest in the default profile, and register
  a heavier `ci` profile in `conftest.py`.

## Smells specific to Python

- `assert isinstance(Foo(), Foo)`, `assert obj is not None` right after
  construction: tautologies.
- `try` / `except` / `assert False` instead of `pytest.raises`.
- `for` loop over cases inside a test.
- Autouse fixtures doing expensive work that most tests don't need.
- Function-scoped fixture regenerating a large data file for every test.

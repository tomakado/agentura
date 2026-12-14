# Writing good tests

Read this when writing or changing tests, adding a mock, or adding a test
helper. Two rules carry everything else:

1. Every test names the bug it catches.
2. Every test exercises the real thing.

A test written first and watched failing against real code already satisfies
both, which is most of why test-first works.

## 1. Name the bug

Before writing the body, answer: **what production change should make this test
fail, and is that change a bug or a decision?** A test earns its place by
catching a wrong branch, a missing side effect, a wrong argument, a boundary
case or a broken contract.

**Derive expectations independently.** Use literals and hand-checked fixtures;
a table of cases with literal expected values is the preferred shape. An
expected value computed by the code under test, or by its helpers, passes no
matter what that code does:

```python
# Mirror assertion: the same builder computes both sides, so it's always true
expected = build_query(tag="urgent")
assert build_query(tag="urgent") == expected

# Hand-derived literal
assert build_query(tag="urgent") == 'tag:"urgent"'
```

**No change detectors.** If only intentional changes can fail a test (a
constant's value, exact message wording, private structure, internal call
order), it fires on every redesign and sleeps through bugs. Test the behavior
that depends on the decision: not `MAX_RETRIES == 5`, but "a failing call is
retried five times and the sixth attempt never happens".

**Contracts are behavior; pin them with golden files.** What another process
reads (a wire format, an API response shape, a persisted document's keys, a
rendered prompt, a generated file) is part of the behavior, even though it
looks like "exact text". Pin it in golden files refreshed by an explicit flag
(`-update`, `UPDATE_GOLDEN=1`, snapshot review), so a change is a visible diff
someone approves. Don't also repeat the same text in hand-written assertions.
And when text is the only observable output of a behavior (a caption, a
message the user acts on), assert the part of it that carries the behavior.

**Use non-default data.** A test that passes because the expected value
happens to be `0`, `""`, empty or the first enum value can't tell working code
from code that does nothing. Pick distinct, non-default values.

**Behavior, not text.** Asserting that a script, config or document contains an
exact line proves only that the source is the source. Run the script against
controlled input and assert its output, side effects or exit code.

**Your code, not the platform.** Test the contract your code makes at its
boundaries: the route you register, the query you build, the payload you
produce. The language, the standard library and the framework have their own
tests. Constructors, getters, constants and trivial forwarding earn a test only
when they validate, normalize, default, derive or cause side effects; otherwise
assert the first visible result that depends on them. When upstream behavior
genuinely surprised you, one narrow test naming the assumption is fine.

```
Before writing the test body:
  Name the production change that would make it fail.
    Can't name one             → find an observable behavior to assert
    "The source text changed"  → run it and assert its effects
    Only intentional decisions → change detector; test what depends on them
  Is the expected value derived without the code under test?
    No → replace it with a literal or a hand-checked fixture
```

## 2. Exercise the real thing

Prefer real objects, then fakes (a working in-memory implementation), then
mocks. Don't mock types you don't own; wrap them and fake the wrapper.

**A mock earns no assertions.** An assertion on a mock passes when the mock is
there and fails when it isn't. It says nothing about your code. Assert on the
real component's behavior; if the mock is what you're checking, unmock it or
delete the assertion.

**Mock at the right level.** Before replacing a method, learn every side effect
it has. Mock the slow or external operation underneath, and keep real what the
test depends on. When unsure, run the test against the real implementation
first and watch what actually needs to happen.

For example, mocking a whole `ToolCatalog.load()` also swallows the config
file it writes, which the code under test reads later, so the test passes
against behavior that never happens in production. Mock only the network call
inside it; the config write stays real.

**Make doubles specific.** When arguments, call counts or ordering are part of
the contract, assert them; a fake that accepts anything verifies nothing. Give
each branch (success, error, malformed) its own fixture, so the wrong branch
can't satisfy the expectation.

**Mirror real data completely.** A mocked response has the full structure the
real one has, not just the fields this test reads. Partial mocks pass while
the integration breaks on the field you left out.

**Production code carries production methods only.** Cleanup or inspection
that only tests need lives in test utilities, not as a `reset()` on the
production type. If a method is only ever called from tests, it's in the wrong
place.

**Switch to real components when mocks take over.** When mock setup outgrows
the test logic, or tests break every time the mock changes, write an
integration test with real components instead.

```
Before adding a mock or a test helper:
  List the real method's side effects; keep the ones the test depends on
  real, and mock the slow or external level below them.
  Mock responses mirror the complete real structure.
  A method only tests call goes in test utilities.
  About to assert on the mock itself? Unmock it or delete the assertion.
```

## 3. Ship only the tests the behavior needs

Trivial code and human-facing prose earn no tests. A test written to satisfy a
process or a coverage number costs maintenance forever and catches nothing.

## The mutation check

Before finishing, mutate the new code in your head. For each realistic
mistake, at least one test should fail:

- wrong constant or argument
- wrong branch taken
- missing state change or side effect
- empty or default return
- missing validation for zero, empty, nil, unauthorized or malformed input

A mutation nothing catches marks a behavior as unprotected, or a test as a
tautology. When in doubt, make the mutation for real, run the tests, and undo
it.

## Warning signs

- Setup and assertion share the same object, so equality is guaranteed.
- The test can only fail by crashing.
- It fails on every intentional change and never on an accidental one.
- Expected values are hidden behind loops, builders or helpers.
- It greps source text, or asserts that a removed thing stays removed.
- It would still matter if only the framework were left.
- It exists for coverage and checks no outcome.
- An assertion fails if you remove the mock.
- A method is called only from test files.
- Mock setup is more than half the test, or you can't say why the mock is
  needed.

# Condition-based waiting

Flaky tests often guess at timing with a fixed sleep: long enough on a fast
laptop, too short on a loaded CI runner, and wasted time everywhere else. Wait
for the condition you actually care about instead of a guess about how long it
takes.

Use it when tests contain `sleep` / `setTimeout` / `time.Sleep`, pass
sometimes and fail under load or in parallel, or wait for something
asynchronous. Don't use it when the timing itself is the behavior under test
(debounce, throttle, rate limits); there, use a fake clock if the code accepts
one.

## The pattern

```
# Before: guessing
sleep(50ms)
assert result() is not None

# After: waiting for the condition
wait_for(lambda: result() is not None, "result to be set")
```

A polling helper, if the project or the language doesn't already provide one:

```python
def wait_for(condition, description, timeout=5.0, interval=0.01):
    deadline = time.monotonic() + timeout
    while True:
        value = condition()
        if value:
            return value
        if time.monotonic() > deadline:
            raise TimeoutError(f"timed out after {timeout}s waiting for {description}")
        time.sleep(interval)
```

Before writing one, look for what's already there, which is usually better:

| Stack | Use |
|-------|-----|
| Go | channels, `sync.WaitGroup`, a `done` signal; `require.Eventually` (testify) for polling |
| Rust | join the thread / await the task; channels; `tokio::time::pause()` for timers |
| Python | `threading.Event`, `queue.get(timeout=...)`, `asyncio.wait_for`; the test framework's waiting helpers |
| JS/TS | await the promise or event; `waitFor` from Testing Library; fake timers |
| Browser/E2E | the driver's auto-waiting assertions (Playwright `expect`), never fixed sleeps |

Better than polling is not needing to: make the asynchronous operation return
something you can wait on (a future, a channel, a callback), or inject a clock.

## Asserting that nothing (else) happened

Waiting for "a quiet period" (sleep, then check nothing arrived) is a sleep in
disguise: too short and it misses the late event, too long and it's slow. Make
the absence observable instead:

- **Ordered sentinel**: after the action, send or trigger a marker event that
  is guaranteed to be processed after anything the action could have caused
  (same queue, same channel, same worker). Wait for the sentinel; if nothing
  unwanted arrived before it, nothing will.
- **Gate**: block the code at a known point with a test-controlled gate, assert
  the state, then release it.

## Deadlines and budgets

- Give each waiting test its own deadline, injected or configured, rather than
  relying on the runner's global timeout; the failure then says what was being
  waited for.
- A test that asserts speed ("finishes within 50 ms") flakes on a loaded
  machine or a debug build. Measure CPU time rather than wall time where you
  can, scale the budget for debug builds, or move the check to a benchmark.
  Don't switch the whole suite to optimized builds to make a timing test pass.

## Mistakes

- **No timeout**: the loop hangs forever when the condition never comes true.
  Always time out, with a message saying what was being waited for.
- **Polling too fast**: a 1 ms loop burns CPU and can starve the thing you're
  waiting for. Around 10 ms is fine.
- **Stale data**: reading state once before the loop. Call the getter inside
  the loop.

## When a fixed delay is right

Sometimes the behavior is time-based: "a tool that ticks every 100 ms produced
partial output after two ticks". Then:

1. First wait for the triggering condition (the tool started).
2. Base the delay on known timing, not on a guess.
3. Leave a comment saying why that number.

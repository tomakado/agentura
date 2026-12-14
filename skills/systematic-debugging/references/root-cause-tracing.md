# Root-cause tracing

Bugs often surface deep in the call stack: a command runs in the wrong
directory, a file lands in the wrong place, a database opens with the wrong
path. The instinct is to fix it where the error appears. That treats the
symptom. Trace backwards through the call chain to the original trigger and fix
it there.

Use it when the error happens far from the entry point, the stack trace is
long, or it's unclear where an invalid value came from.

## The process

1. **Observe the symptom.** `git init failed in ~/project/packages/core`.
2. **Find the immediate cause**: the line that directly does it.
   `run("git", "init", cwd=project_dir)`.
3. **Ask what called it, and with what value.**
   ```
   WorktreeManager.create(project_dir, session_id)
     ← Session.init_workspace()
     ← Session.create()
     ← test, via Project.create()
   ```
4. **Keep going up** until the value stops being wrong. Here `project_dir`
   was `""`; an empty `cwd` resolves to the process's current directory, which
   was the source tree.
5. **Find the original trigger.** The test read `context.temp_dir` at module
   level, before the per-test setup had filled it in, so it was still `""`.

Fix at the trigger (here: make `temp_dir` fail loudly when read before setup),
then consider closing the other paths to the same bug
([defense-in-depth.md](defense-in-depth.md)).

## When you can't trace by reading

Add instrumentation right before the suspicious operation, not after it fails:

```python
import os, sys, traceback

def git_init(directory):
    print("DEBUG git_init", repr(directory), "cwd=", os.getcwd(),
          file=sys.stderr)
    traceback.print_stack(file=sys.stderr)
    ...
```

- Write to stderr (or the runner's always-shown output). Loggers are often
  silenced in tests.
- Include the context: the value, the working directory, relevant environment
  variables.
- Capture the stack: `traceback.print_stack()`, `new Error().stack`,
  `debug.PrintStack()`, `std::backtrace::Backtrace::force_capture()`.
- Run, filter for your marker (`... 2>&1 | grep 'DEBUG git_init'`), and look
  at which test or caller shows up, and with which parameters.

Remove the instrumentation once the cause is found.

## Which test causes it?

If a side effect appears during the test run and you don't know which test
produces it, bisect with [../scripts/find-polluter.sh](../scripts/find-polluter.sh).

## The rule

Never stop at the place where the error appears when you can trace one more
level up. Stop where the wrong value is first produced, fix it there, and then
decide whether the layers in between should also reject it.

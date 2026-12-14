# Defense in depth

After fixing a bug caused by invalid data, one check at the source feels
sufficient. But other code paths, a later refactor, or a test double can route
around a single check. When the consequence is bad enough (data loss, writes
outside a sandbox, wrong money), validate at each layer the data passes
through, so the bug becomes structurally impossible rather than just fixed.

Don't apply it to everything: for a cosmetic bug, one check at the source is
plenty. Each extra layer is code to maintain.

## Layers

1. **Entry point**: reject obviously invalid input at the API boundary
   (empty, missing, wrong type, doesn't exist).
   ```python
   def create_project(name, working_dir):
       if not working_dir or not working_dir.strip():
           raise ValueError("working_dir must not be empty")
       if not os.path.isdir(working_dir):
           raise ValueError(f"working_dir is not a directory: {working_dir}")
   ```
2. **Business logic**: the operation checks that the data makes sense for it,
   even if a caller should have checked already.
3. **Environment guard**: refuse dangerous operations in contexts where they're
   never legitimate, e.g. in tests, refuse to `git init` or delete anything
   outside the temp directory.
   ```python
   if os.environ.get("APP_ENV") == "test":
       tmp = os.path.realpath(tempfile.gettempdir())
       if os.path.commonpath([os.path.realpath(directory), tmp]) != tmp:
           raise RuntimeError(f"refusing git init outside tmp in tests: {directory}")
   ```
4. **Diagnostics**: a debug log with the value, the working directory and the
   stack right before the operation, for the case when every check above is
   bypassed.

## Applying it

1. Trace the data flow: where the bad value originates and every place it
   passes through.
2. Decide which of those checkpoints deserve a check, given how bad the
   consequence is.
3. Add the checks, and a test for each one that bypasses the layer above it
   and confirms this layer catches it.

## Example

Bug: an empty `project_dir` made `git init` run in the source tree.

- The test setup produced `""` → `Project.create(name, "")` →
  `WorkspaceManager.create("")` → `git init` in the current directory.
- Fixed at the source (the test fixture), plus: `Project.create` rejects an
  empty or missing directory; `WorkspaceManager` rejects an empty path; the
  `git init` wrapper refuses to run outside the temp dir in tests; a debug log
  with the stack precedes it.
- Each layer turned out to matter: other code paths skipped the entry check,
  and mocks skipped the business check.

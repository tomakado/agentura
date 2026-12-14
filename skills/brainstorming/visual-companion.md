# Visual companion

A local browser tab for showing mockups, diagrams and side-by-side options
during brainstorming. You write HTML files; a small server shows the newest one
in the user's browser and records which options they click. Needs Node.js.

## When to use it

Decide per question, not per session: would the user understand this better by
seeing it than by reading it?

**Browser** when the content itself is visual:

- UI mockups: wireframes, layouts, navigation, components
- diagrams: system components, data flow, state machines, entity relationships
- side-by-side comparisons of layouts, color schemes, design directions
- look and feel: spacing, hierarchy, polish

**Terminal** when the content is words or tables:

- requirements and scope
- conceptual choices between approaches described in words
- trade-off lists and comparison tables
- technical decisions: API shape, data model, architecture choice
- clarifying questions

A question *about* a UI isn't automatically visual. "What kind of wizard do you
want?" is conceptual: terminal. "Which of these wizard layouts feels right?" is
visual: browser.

## Starting

Start it only after the user accepts the offer. Paths below are relative to
this skill's directory.

```bash
bash scripts/start-server.sh --project-dir /path/to/project --open
# {"type":"server-started","port":52341,
#  "url":"http://localhost:52341/?key=ab12…",
#  "screen_dir":"/path/to/project/.agentura/brainstorm/12345-1706000000/content",
#  "state_dir":"/path/to/project/.agentura/brainstorm/12345-1706000000/state"}
```

- The script backgrounds the server itself, so a normal shell call is fine. If
  the environment kills background processes (Windows/Git Bash does; the script
  detects that and runs in the foreground), run it with the shell tool's
  background mode and read `<state_dir>/server-info` on the next turn.
- Save `screen_dir` and `state_dir`.
- `--project-dir` keeps screens in `<project>/.agentura/brainstorm/` so they
  survive restarts and the same port is reused. Tell the user to add
  `.agentura/` to `.gitignore` if it isn't there. Without it, files go to
  `/tmp/brainstorm-*` and are deleted on stop.
- `--open` opens the browser when the first screen is pushed. Still give the
  user the URL; headless and remote setups won't open anything.
- **Give the complete URL, including `?key=…`.** The server rejects requests
  without the session key, so a stray tab or another machine can't read the
  screens or inject clicks. After the first load a cookie remembers it.
- Remote or container setup where localhost isn't reachable:
  `--host 0.0.0.0 --url-host <hostname the user can reach>`.
- The server stops by itself after 4 hours idle (`--idle-timeout-minutes`) or
  when the agent process exits.

## The loop

1. **Check the server is alive**: `<state_dir>/server-info` exists and
   `<state_dir>/server-stopped` doesn't. If it stopped, start it again with the
   same `--project-dir`; it reuses the port and key, so the open tab reconnects
   on its own.
2. **Write a new HTML file** into `screen_dir` with your file-writing tool, not
   a shell heredoc. Semantic names (`layout.html`, `visual-style.html`), never
   reused: iterations are `layout-v2.html`, `layout-v3.html`. The newest file is
   shown; the tab reloads by itself.
3. **Tell the user and end your turn**: the URL (every time, not just the
   first), one line on what's on screen ("three layouts for the home page"),
   and that they can click to pick and answer in the terminal.
4. **Next turn**: read `<state_dir>/events` if it exists. It has their clicks
   as JSON lines; the terminal message is the main feedback, the clicks add
   detail. No file means they didn't click anything.
5. **Iterate or move on.** If the feedback changes the screen, write a new
   version. Move to the next question only once this one is settled.
6. **When the conversation goes back to text**, push a waiting screen so they
   aren't looking at a decided question:
   ```html
   <!-- waiting.html, waiting-2.html, … -->
   <div style="display:flex;align-items:center;justify-content:center;min-height:60vh">
     <p class="subtitle">Continuing in the terminal…</p>
   </div>
   ```

## Writing screens

Write a **fragment** by default: just the content. The server wraps it in a
frame with the theme (light/dark), header, connection status and click
tracking. A file starting with `<!DOCTYPE` or `<html` is served as is (with the
helper script injected), for when you need full control.

```html
<h2>Which layout works better?</h2>
<p class="subtitle">Consider readability and visual hierarchy</p>

<div class="options">
  <div class="option" data-choice="a" onclick="toggleSelect(this)">
    <div class="letter">A</div>
    <div class="content"><h3>Single column</h3><p>Focused reading</p></div>
  </div>
  <div class="option" data-choice="b" onclick="toggleSelect(this)">
    <div class="letter">B</div>
    <div class="content"><h3>Two columns</h3><p>Sidebar navigation</p></div>
  </div>
</div>
```

Any element with `data-choice` reports clicks. Classes the frame provides (see
[scripts/frame-template.html](scripts/frame-template.html) for the CSS):

| Class | For |
|-------|-----|
| `.options` > `.option` (`.letter`, `.content`) | A/B/C choices; add `data-multiselect` to `.options` for several |
| `.cards` > `.card` (`.card-image`, `.card-body`) | visual designs in a grid |
| `.mockup` (`.mockup-header`, `.mockup-body`) | a framed preview |
| `.split` | two things side by side |
| `.pros-cons` > `.pros`, `.cons` | trade-offs |
| `.mock-nav`, `.mock-sidebar`, `.mock-content`, `.mock-button`, `.mock-input`, `.placeholder` | wireframe building blocks |
| `h2`, `h3`, `.subtitle`, `.section`, `.label` | typography |

Events file format:

```jsonl
{"type":"click","choice":"a","text":"A Single column Focused reading","timestamp":1706000101}
{"type":"click","choice":"b","text":"B Two columns Sidebar navigation","timestamp":1706000108}
```

The last click is usually the choice; a trail of clicks can show hesitation
worth asking about. The file is cleared when you push a new screen.

## Tips

- Match fidelity to the question: wireframes for layout, polish only for polish
  questions.
- Put the question on the page ("Which layout feels more professional?"), not
  just "Pick one".
- Two to four options per screen.
- Use real content when it matters; placeholder text hides design problems.

## Stopping

```bash
bash scripts/stop-server.sh <session dir>   # the parent of screen_dir
```

Sessions under `.agentura/brainstorm/` keep their screens for later; `/tmp`
sessions are deleted.

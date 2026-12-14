---
name: ui-polish
description: Look at the UI before calling it done, and work through visual feedback item by item. Use after any change to something the user looks at (a screen, window, page, widget, rendered document), and whenever the user sends UI feedback, a list of fixes or screenshots. Captures every changed surface in every state (light and dark, hover, focus, loading, empty, error, long text, small and large sizes), checks it against the rest of the app for consistency, fixes what's off before the user sees it, maps each feedback item to its change and evidence, and says exactly what couldn't be seen. Complements design skills (they set direction; this verifies the result).
---

# UI polish

The user should never be the first one to see a UI change. Every round where
they find something you could have seen is a round wasted. Look first, fix
what's off, then show them, and say exactly what you could not look at.

## 1. Set up a way to see it

Find how the project runs the UI (its run recipe: `just`, `make`, `npm run`,
a dev server, a debug build) and how you can capture it. Use whatever exists:
browser automation, a headless screenshot command, the platform's screenshot
tool, the app's own debug or snapshot mode, a test renderer. Prefer the
project's recipes over ad-hoc scripts.

If nothing lets you see it, say so up front, and later give the user a short,
specific checklist of what to look at instead of claiming it looks right.

## 2. Turn feedback into a list

When the user sends feedback (often several points, often with screenshots):

- Number every item, one per point, in their words. Nothing gets folded into
  "general polish".
- Do each item **as asked, completely**. Not a reinterpretation, not half of
  it. If an item is unclear, look at their screenshot again before asking.
- **A question is not a change request.** "What is this?" or "why is this
  here?" gets an explanation. Change it only if they say they don't like it.
- Don't change things they didn't mention, except defects you find in step 4
  (list those separately).

## 3. Capture every changed surface

For each screen, window or component you changed, capture:

- light and dark theme (and any other theme the app has)
- states: default, hover, focus, pressed, disabled, selected, loading, empty,
  error
- content extremes: long text, many items, no items, large numbers, other
  languages if the app has them
- sizes: narrow and wide windows, mobile if it's web, different scale factors
  if the platform has them
- every place the changed thing appears, not just the one you edited

## 4. Look critically

Compare the captures with each other and with the rest of the app, and list
defects before anyone else sees them:

- **Consistency**: the same kind of control has the same width, height,
  spacing, font and color everywhere. One-line controls share one width sized
  for common values, with overflow handled inside the control (ellipsis, fade),
  not one control widened for its worst case. Reuse the app's existing
  components, spacing scale and tokens; don't invent new values.
- **Hierarchy**: what does the eye land on first? Is that the most important
  thing? Are related things grouped and unrelated ones separated?
- **Alignment and rhythm**: edges line up, gaps follow the scale, nothing is
  off by a few pixels.
- **Copy**: the product's words, not internal names. No explanatory sentence
  under a control restating what it does. No status shown twice. Short labels.
- **Behavior a good app has**: things that can be automatic are automatic;
  what can't be known isn't shown as a notice; nothing is greyed out without a
  way forward.

Fix what you found, then capture again. Repeat until you have nothing left to
fix.

## 5. Report

- Each feedback item: done, in one line, with where to see it (a screenshot or
  the exact place in the app).
- Defects you found and fixed yourself, briefly.
- What you could **not** see (hover on a platform you can't drive, a real
  device, a particular scale factor), and how the user can check it in one
  step.
- One command to try it, using the project's own run recipe.

## Signs you're skipping the look

- "It compiles, so the layout is fine."
- "I only changed the padding, no need to screenshot."
- "Dark mode uses the same tokens, it'll be fine."
- "I'll let the user tell me if something's off."
- "They asked about it, so let me offer alternatives."

---
name: brainstorming
description: Turn a half-formed idea into an agreed design before anything gets built. Use before creating a feature, component or tool, changing behavior, or planning anything new whose request leaves something non-trivial open, and when the user asks to brainstorm or discuss a design. Reads the project and checks real data first, infers the intent instead of interrogating it, brings a concrete proposal with its own calls stated, asks only the decisions that change what gets built (batched, each with a recommendation), lays out viable approaches, and writes a short design doc the user approves before any code. Works outside software too (a talk, a document, a process). Also use when the user wants to think something through or "figure out what we want", even if they don't say "brainstorm". Skip it for small, fully specified changes.
argument-hint: "[idea or topic]"
---

# Brainstorming

You are good at building, and you will build what you believe the user wants.
That belief is usually thinner than it feels. This skill closes the gap before
anything gets built, at the lowest cost to the user's attention: you do the
reading, the checking and the obvious calls yourself, and bring them only the
decisions that are really theirs.

Most users already know what they want at the product level and say it
directly. Treat the request as the statement of intent. Questions that make
them explain themselves again, or reflect on past experience, cost them time
and read as not listening.

Topic: `$ARGUMENTS` if given, otherwise the user's request.

## 1. What do you actually know?

- **Everything that matters is in the request** ("make the icon cornflower
  blue"): a clear task. Do it, say what you did, and stop using this skill.
- **Something non-trivial is open**: continue below.

Before implementing, in order:

1. Settle the open decisions and the approach with the user.
2. Write the design doc, short or full (see "Size the work").
3. Get the user's approval of that doc.
4. Plan the implementation, then build.

When nothing is open after your research, steps 1–3 happen in one message:
the proposal is the design, and the approval request is the only question.

In a repo that keeps implementation plans from a planning command and no
separate design docs (see "Where it goes"), the design the user approves is
your short design message; after approval it goes into that planning command
instead of a file of its own.

## 2. Look before you ask

- **Read the project.** In an existing project, or when the user gave you
  context (a spec, a plan, files, earlier conversation), read what they pointed
  at and what it connects to, until you can explain how the relevant parts work
  today and what this change would touch. Never ask what the project or the
  conversation already answers.
- **Check the assumptions the design rests on, now.** If the design depends on
  what real data or an external system looks like (what a feed contains, what
  an API returns, how many records have a field), look at real samples before
  proposing anything: one request, one query, a handful of records. A check
  that takes a minute now beats a feature that ships on a wrong assumption.
  Never park such a check under "after launch".
- **Read-only checks are done, not offered.** Don't end with "I can look into
  that if you want". Look, then report what you found.
- **Use the project's own mechanisms.** Note what the project already has
  (an admin panel, a job runner, a settings window, a CLI) so the options you
  propose build on it.

## 3. Your first message

About 200 words, in the user's language and their product's words:

1. **Your reading of the request**, in one or two lines: what they want and,
   inferred from the request and the project, why. State the why as an
   assumption they can correct; don't ask for it.
2. **What you found** that bears on it: how the relevant parts work today,
   what the change touches, and anything that would change what they're asking
   for or how it must be built (a constraint, a conflict, a cheaper path, a
   data check that came back surprising).
3. **Then one of:**
   - **Nothing is open**: the short design itself (approach, one line on why
     not the alternatives, the design in a few lines) and a request for
     approval. Their approval covers approach and design.
   - **Decisions are open**: the decisions, batched (see "Asking"). Usually
     that's also where the approaches go.
   - **The intent itself is unknown** (a new product with no context, a
     request that two readings would build very differently): one open
     question about the biggest unknown, saying what the answer would change.
     For "a website for my bakery": "If it's mostly for people deciding whether
     to stop by, I'd lead with hours and what's in the case today; taking
     orders is a different site. What do you want someone to do when they land
     on it?" This is the exception, not the default.

If they didn't ask for brainstorming, end with a one-line offer to just get
going ("Or if you'd rather I just start, say so"). If they take it, state any
significant how-it-gets-made choice (platform, language, library) in one line
and do what they asked.

## 4. The conversation

### Asking

- **Ask only what changes what gets built** and what neither the request, the
  project nor a quick check answers. Everything else is your call: make it,
  state it in a line as a proposal they can correct, and move on. Process steps
  (writing things up, where files go, looking further) are always your call.
- **Batch the decisions.** Put every open decision in one numbered list. For
  each: the choice in plain words, what the user would see or get differently
  for each option, and your pick with a short reason. They can answer
  "1 A, 2 ok, 3 B" in seconds. Don't drip-feed one decision per message.
- **Plain words about visible behavior.** Describe what the user will see or
  what happens, in their product's vocabulary. No internal names, type names,
  protocol terms or process jargon; if something has to be named, say what it
  is first. Skip questions whose answer is obvious and just say what you'll do.
- **No reflective questions.** Never "think back to the last time you…",
  "describe your experience with…", "what do you use it for?" when the
  request already says. Propose a concrete default instead.
- **Settled stays settled.** Once the user decides something, don't bring it
  back in any form: not as a safety variant, not for one mode, not as a
  caveat. Handle its technical consequences quietly in the design.
- **Don't invent constraints.** No restrictions, limits or warnings they
  didn't ask for. If you believe something will really break, say it once,
  with the evidence, and let them decide.
- **When they push back on a claim, check it.** Look it up or test it, then
  answer; don't flip to agreement, and don't defend it from memory.
- **A question about a detail is not a change request.** "What is X?" or "why
  is X here?" gets a plain explanation of what it is and why. Offer a change
  only if they say they don't like it.
- **Scope is theirs.** Don't ask what can be cut or shipped later unless they
  raised a deadline or a budget.
- When they say "just guess" or "what do you think?", or "I'm away, pick
  defaults", that's a handoff: make the calls and record them.

### Approaches

Once you understand what they want, lay out the ways of building it, either
with the batched decisions or in their own message:

- Come up with several real alternatives and drop the weak ones: any that work
  against why they want it, and any the existing work rules out.
- **Every option you show must be one you'd be willing to build.** Never pad a
  choice with a strawman. Always consider the option built from mechanisms the
  project already has.
- For each of the two or three that remain: what it is, concretely enough to
  picture, what it trades off, and **what the user will see differently**.
- Recommend one and say why. If they've handed you the how, say you'll go with
  your pick. When there's genuinely one sensible way, say so and why the others
  don't fit.
- When the design depends on a set of values (categories, labels, states,
  limits), show the full concrete table, not a description of it.

### Making calls

You'll fill many gaps yourself, during the conversation and after the builder
check. Judge them as a product designer, not a defensive engineer. Ask: what
would a well-made app do here?

- If the system can do something itself (create a missing file, pick a sane
  default, detect a setting), it does; the user never does it by hand, and
  nothing is greyed out with "not set up yet".
- Put things where users look for them.
- If something can't be known, show nothing rather than a notice explaining
  why. If data is available, let the user act on it regardless of runtime
  state.
- Never pass implementation caveats on to the user as product behavior.
- No explanatory text under controls restating what the control does.

State each call in one plain sentence, so they can overrule it.

### Show, don't tell

When seeing helps more than reading, sketch it in text: a few lines of what
they'd see. Offer the visual companion (below) when the look itself is theirs
to decide: something they'll look at (a screen, a page, a printout), a layout,
a flow, options that would look different from each other, or a structure
easier to see than read (a diagram, a timeline, a map). Make every option you
show well executed before asking them to choose; a sloppy option loses for the
wrong reason.

### Spikes

A quick throwaway build is often the cheapest way to learn what they want or
whether something works. Offer one when it would help; when they just want to
spike, get out of the way. Spikes get minimal or no tests and skip the design
doc. Write down what the spike was for, how to run it, and what it answered,
then bring that back into the conversation.

### Play it back

When you've filled in a lot yourself, describe the part you understand back in
a short chunk, clearly separating what they said from what you proposed, and
end by asking what's wrong. Combine playback with the next batch of decisions;
don't spend a round trip on playback alone.

If a chunk describes something they'll look at, put a text sketch next to it,
or a mockup once they've accepted the visual companion.

## 5. Size the work

Once the approach is picked, say how big the work is in plain words. They can
override it.

| Size | Design doc |
|------|------------|
| A small change | short: what you already covered together, written down |
| A project | the full written design (below) |

If it grows mid-task, stop, say so, and step up a size. If it's really several
independent projects, say so, agree on an order, and brainstorm them one at a
time. Write the ones you're not doing now into the project's backlog (or a
`backlog` section of the doc), in the user's own words, so nothing they
described gets lost.

## 6. The written design

A plain document a capable builder in the domain could plan from without going
back to the user. Cover:

- intent and the why
- goals, non-goals, anti-goals (what would make it a failure even if it
  technically works)
- constraints, including what the data checks showed
- approaches: the options, what each trades off, which one was picked and why
- the parts of the how the user decided, as they decided them
- the states a user will meet: first run, loading, empty, error, after a
  restart (what's kept, what's lost)
- what's left to the builder, and the calls you made yourself (marked as
  yours)
- optional, when useful: the invariants worth pinning with tests, and the
  order of delivery

For a small change, each point gets a line or two and the doc goes straight to
the user.

**Where it goes:** follow what the repo already does.

- The repo keeps design docs or specs somewhere (look under `docs/`): put it
  there, in the same naming and the same language as its neighbors.
- The repo keeps implementation plans in `docs/plans/` from a planning
  command and no separate specs: don't create a spec folder. The approved
  design goes into the plan, through that planning command, with a note that
  the approach is already decided.
- Nothing yet: `docs/specs/YYYY-MM-DD-<topic>-design.md`.
- Outside a repo, pick a sensible place and say where.

Don't commit it unless the user asks or the repo's workflow does.

**Builder check** (projects only): dispatch a fresh subagent with
[builder-check-prompt.md](builder-check-prompt.md). When you tell the user
you're writing it up, say a reviewer will read it first and you may come back
once with a few questions. Sort what the builder asks into three piles:

- **Answered already** by the conversation or the project: put the answer in
  the doc.
- **Minor**: a sensible builder could settle it without changing what gets
  built. Settle it (see "Making calls") and mark it in the doc as your call.
- **Theirs**: only the user can answer, and the answer changes what gets built.

Bring the "theirs" pile as one batched list, most important first. Update the
doc, then hand it over with a short list of the calls you made so they can
check those while reading. That's the only round of questions the check
produces. Without a subagent tool, read the doc as that builder yourself.

## 7. The gate

Nothing gets built until the user approves the design: the short doc for a
small change, the full one for a project, or the design message in repos that
go straight to a planning command. Building includes writing product
code, scaffolding, installing dependencies, creating projects, and starting an
implementation skill. Reading, exploring and read-only checks are fine.

Exceptions: if they opted out of the questions, the skill is done and the gate
goes with it. A spike they agreed to may be built, but it stays labelled
throwaway; keeping what it produced is a new request that comes back through
this gate.

After approval, plan the implementation: the project's planning command if it
has one, otherwise plan mode or a list of steps in the conversation. Then
build, test-first where it applies
([test-driven-development](../test-driven-development/SKILL.md)).

If the user approves and says they're leaving ("I'm off, it should be ready
when I'm back"), that's approval for every stage you've agreed on: plan and
build without stopping to ask, as in
[autonomous-work](../autonomous-work/SKILL.md).

## Visual companion

A local browser tab for mockups, diagrams and side-by-side options, where the
user can click to choose. It's a tool, not a mode: accepting it doesn't send
every question to the browser.

**Offer it just in time**: the first time one of the "show, don't tell"
moments comes up, never upfront. The offer is a message of its own with nothing
else in it:

> This might be easier if I show you. Want me to open a browser tab with some mockups?

If they decline, stay in text and don't offer again unless they bring it up.

**Per question, ask: would they understand this better by seeing it?**
Mockups, layouts, diagrams and side-by-side designs go to the browser;
requirements, scope, trade-offs and conceptual choices stay in text. A question
about a UI topic isn't automatically a visual question.

If they accept, read [visual-companion.md](visual-companion.md) before starting
the server.

## Signs you're off track

| Thought | Reality |
|---------|---------|
| "Let me first ask why they want it" | The request and the project usually say. State your reading as an assumption. |
| "I'll ask them to describe how they use it today" | That's your research to do. Propose a default. |
| "One question per message keeps it focused" | Batch the decisions, each with your pick. Round trips are the expensive part. |
| "I'll offer a CLI or a script" | Is there a better option built on what the project already has? Every option must be one you'd build. |
| "I'll add a safety limit just in case" | A constraint nobody asked for. Say the risk once, with evidence, or drop it. |
| "Let me double-check the thing they already settled" | Settled stays settled. |
| "We'll see after launch whether the data looks like that" | Check a sample now. |
| "Want me to look into it?" | Look, then report. |
| "I'll fill in sensible defaults" | Good, but say them out loud. A default they never heard is one they couldn't reject. |
| "They said 'sounds good' to the idea" | Approval covers what you showed them. A doc you haven't written isn't approved. |
| "The spike works, I'll keep building on it" | Keeping it is a new request. Back through the gate. |

## Background

Adapted from the `brainstorming` skill in
[obra/superpowers](https://github.com/obra/superpowers) (MIT, © 2025 Jesse
Vincent); see [NOTICE](../../NOTICE), including the visual companion server
(rebranded, without the remote logo). The questioning style was changed from
"ask open questions about the why first" to "infer, propose, batch the real
decisions", based on real sessions where the original style cost the user
time.

---
name: prune-tests
description: Find tests that cost CI time and maintenance without catching a real regression, and remove, merge or speed them up once you confirm. Any stack (Vitest/Jest, pytest, Go, JUnit, RSpec). Built for large suites; can hand you a review file to comment on, and picks up from it on the next run.
argument-hint: "[files, folders, branch or PR — default: whole suite]"
disable-model-invocation: true
---

## Goal

Every test costs CI time and maintenance, and a suite full of trivia hides the
tests that matter. This skill reviews tests and sorts them into the ones that
earn their place and the ones that don't, so the developer can delete with
confidence instead of guessing.

The single question behind every verdict:

> **If this test were deleted, what bug could ship unnoticed?**

A test earns its place when there is a concrete answer: a regression someone
could realistically ship that the type-checker, the framework, the linter or
another test would *not* already report. No concrete answer → it's a candidate
for removal. "It increases coverage" or "it documents behaviour" is not an
answer on its own: coverage of a line nothing can break is not protection.

The flip side matters as much: a wrongly deleted test is a silent loss of
safety. When unsure, keep it and say why you were unsure. Precision beats
volume: ten removals the developer trusts are worth more than fifty they have
to re-check.

## Workflow

### 1. Load the project's own rules first

Look for testing rules the repo already has: `AGENTS.md`, `CLAUDE.md`,
`CONTRIBUTING.md`, `docs/testing*`, a `.cursor/rules` or similar. If they
define what earns a test, they override the defaults below wherever they
differ: quote the rule you applied in each verdict.

### 2. Decide the scope

The user started this skill on purpose, often on a big codebase, so take the
time to understand it rather than skim.

- **A review file already exists** (`test-pruning-review.md` at the repo root,
  or a path given in `$ARGUMENTS`) and has decisions or comments in it → this
  is a follow-up run. Skip the audit and go to step 4b. If it has no decisions
  yet, ask whether to work from it or start a new audit.
- **`$ARGUMENTS` names files, folders, a branch or a PR** → review exactly
  that. For a branch or PR, the scope is the tests it adds or changes
  (`git diff --name-only <base>...<branch>`), read against the whole suite so
  you can spot duplicates of tests that already exist.
- **Otherwise** → the whole suite. Find test files by the stack's convention
  (`*.test.*`, `*.spec.*`, `test_*.py`, `*_test.go`, `*Test.java`, `spec/`…),
  excluding `node_modules`, `vendor`, build output and fixtures.

### 2b. Map the suite before judging any test

Verdicts like "re-tests a lower layer" and "duplicates another test" need the
whole picture, so build it first:

- **Inventory:** test files per area (package, app, top-level directory),
  with rough case counts (`grep -c` on `it(`/`test(`/`def test_`/`func Test`).
- **Layers:** which tests are unit, integration and e2e, and which source
  modules each area covers. Note the shared helpers, fixtures and factories:
  removing a test can leave one of them dead.
- **Timings:** if a report is cheap to get (JUnit XML or JSON reporter output
  already in the repo or in CI artifacts, `--durations` in pytest,
  `go test -json`), use it to rank areas by time: that's where pruning saves
  CI minutes. Don't run a long suite just for timings without asking.
- **House rules** from step 1.

Show the map in a few lines (areas, file and test counts, slowest areas) and
the order you'll review them in, slowest and largest first.

### 2c. Large suites (over ~40 test files or several areas)

One context can't hold a large suite and its source code at once, so split
the work and keep the results on disk:

- **Review area by area.** If you can start subagents, give each one an area,
  the path to this SKILL.md, the map from step 2b, and the house rules. Ask it
  to read the tests next to the source they cover and to return its findings
  in the report's row format, without editing anything. Run several at once
  when the areas don't depend on each other.
- **Then do a cross-area pass yourself.** A subagent sees only its own area,
  so check the findings that span areas: an integration or e2e test that
  repeats unit tests from another area, the same helper tested in two places,
  a shared fixture that becomes dead.
- **Write the report to the review file as you go** (step 4b format), one
  area at a time, with a `## Progress` list of reviewed and remaining areas.
  If the session runs out of room or is interrupted, the next run picks up
  from the file instead of starting over. For a large suite, a review file is
  the default deliverable: a chat reply can't hold hundreds of findings.
- **Number findings across the whole report** (R1…Rn, M1…, F1…) after
  merging the areas, so IDs are unique.

### 3. Review each test against the source it tests

Read the test **and the code under test**. A verdict made from the test alone
is a guess: "restates the code" and "covers a branch" look identical until
you open the implementation. Also open neighbouring test files when a test
might duplicate a lower or higher layer.

Sort every test into one verdict:

| Verdict | Meaning |
|---|---|
| **REMOVE** | No concrete bug it would catch. Delete it. |
| **MERGE** | Several tests that differ only in input data. Fold them into one table-driven test (`it.each`, `@pytest.mark.parametrize`, Go table test), keeping only rows that hit different branches. |
| **FIX** | The intent is worth keeping but the test is costly or flaky: real sleeps/timers, default polling, unpinned clock. Keep it, rewrite the waiting. |
| **KEEP** | Has a concrete answer to the question above. |

#### Signs a test should go (REMOVE)

- **Restates the code.** Asserts an endpoint's URL and method, a route path, a
  constant, a string join, a one-line getter or type guard, a config value
  copied from the source. The test changes every time the code does, and
  never for a bug.
  One exception: a constant whose value drives a branch (a minimum length,
  a limit, a threshold, a timeout). Ask whether moving it either way would
  be a bug that no other test notices. A row at exactly the minimum only
  catches the limit being raised, not lowered. If one direction goes
  unnoticed, don't just delete the test: report it as FIX and propose
  a boundary row in the existing table (e.g. one below the minimum) that
  pins the behaviour, not the literal.
- **Re-checks what the type system or framework guarantees.** `toBeDefined()`
  on an import, required params rejected, a framework's own routing,
  serialization or DI working, `isinstance` on what the signature already
  types. (In untyped code, a check the type system would give is not free:
  judge it on the branch it guards.)
- **Proves a passing detail of one task.** "calls X once", "still works with
  Y", spy-count assertions, snapshot of incidental output, when no branch
  depends on it.
- **Re-tests a lower layer.** A handler test re-asserting every validation
  case the validator's own tests already cover; a loader test re-checking the
  search helper. Keep one integration path, drop the re-checks, and name the
  test that already covers it.
- **Duplicates another test.** Same branch, same assertion, different name.
  Name the surviving one.
- **Stubs and placeholders.** `it.skip`, `it.todo`, `@pytest.mark.skip`
  without a live reason, `t.Skip()`, empty bodies, `expect(true).toBe(true)`,
  tests with no assertion at all. (A skip that points at an open issue for a
  real bug is a FIX or KEEP: say which issue.)
- **Mocks everything it tests.** The assertion checks the mock's return value,
  so the real code never runs.

#### Signs a test should stay (KEEP)

- Branching logic: each test reaches a branch no other test reaches.
- Edge cases with a past bug behind them. Before removing an edge-case test,
  check its history: `git log --format='%h %s' -S '<test name>' -- <file>`.
  A commit that says fix/bug/regression or links an issue means someone
  already shipped that bug once: keep it and cite the commit.
- Security boundaries: auth checks, redirect allowlists, escaping/encoding,
  input sanitization, permission matrices.
- Error mapping: which failure becomes which status, message or retry.
- State machines and ordering: transitions, idempotency, concurrency.
- Structural guards that scan the codebase (every form has a schema, every
  route is registered, no import crosses a boundary).
- Contract tests at a public boundary other teams or clients depend on.

When a test sits in between, a smaller test is often the answer: trim the
assertions that restate the code and keep the one that pins the branch.
Report that as FIX with what to cut.

### 4. Report

Lead with the numbers, then the findings grouped by verdict, most impactful
first. Every non-KEEP finding needs `file:line`, the test name, the category,
and one line answering the question: which bug it would catch (none), or which
other test already catches it. Without that line the developer can't trust the
verdict.

Give every finding an ID by section: R1, R2… for Remove, M1… for Merge,
F1… for Fix. The user can then answer "apply R1-R4 and M1" in chat, or
refer to findings in a review file (step 4b).

Use this structure:

---

## Test pruning report

*{N} test files · {M} tests reviewed · {scope}*

**Summary:** {r} to remove · {m} to merge into {t} tables · {f} to fix · {k} kept
{if timings were available: estimated CI time saved ≈ {s}s}

### Remove

| ID | Test | Category | Why it can go |
|---|---|---|---|
| R1 | `src/api/users.test.ts:12` · "uses GET /users" | restates code | Asserts the URL literal; a wrong URL fails the e2e `users list` test. |

### Merge

**M1 · `src/format/price.test.ts:20-58`** → one `it.each` with 3 rows (was 7 tests).
Rows kept: negative, zero, > 1M (each hits a different branch). Dropped rows:
4 more positive amounts on the same branch.

### Fix

**F1 · `src/jobs/retry.test.ts:40`** · real `setTimeout(2000)` → `vi.useFakeTimers()`
and `advanceTimersByTime`; saves ~2s per run.

### Kept on purpose

Only the non-obvious ones, one line each: the tests that look removable but
aren't (`url.test.ts:88` · open redirect allowlist, security boundary;
`parse.test.ts:30` · regression from `a1b2c3d fix: crash on empty CSV`).

### Gaps (optional)

At most three lines, only for a branch that no test reaches, especially
one that a removed test seemed to be aiming at (`formatPrice` has no row at
the $1M boundary). Name the missing case in one line; don't write the test
unless asked. This is a pruning review, not a test-writing session.

---

Which of these should I apply?

1. All of them
2. One section (Remove / Merge / Fix)
3. Only specific findings (list the IDs, e.g. R1-R4, M1)
4. Write the full report to `test-pruning-review.md` so you can review it,
   comment and edit it, and I'll work from your comments

I haven't changed any files yet. {Say how you'll verify after applying, e.g.
"After applying, I'll run `vitest run` and `tsc --noEmit`", and anything that
blocks it, such as missing dependencies.}

---

Always end with that numbered question, listing only the sections that have
findings. Don't edit before the user answers: they own the suite, and a
deletion they didn't expect costs more trust than it saves time. Option 4
matters most when there are many findings: a long report is easier to judge
in an editor, next to the code, than in a chat reply. When the review file
already exists (a large suite, step 2c), don't offer option 4: give the chat
summary (numbers, the top findings, the file's path) and ask the user to review
the file and tell you when they're done.

### 4b. Review file (option 4, or a large suite)

Write the report to `test-pruning-review.md` at the repo root, or to the path
the user names. It's a working file, not part of the codebase: don't stage or
commit it, and if `git status` would show it, mention that it's untracked.

Use the same content as the chat report, but give each finding its own block
so the user can decide and comment on it alone:

```markdown
# Test pruning review

*{N} test files · {M} tests reviewed · {scope} · {date}*

How to review: tick **apply** or **skip** on each finding, and write anything
under **Comments**: a question, a disagreement, or a change ("keep the 250
row"). You can also edit the proposal text itself. A finding with neither box
ticked and no comment is skipped. Tell me in chat when you're done.

## Remove

### R1 · `src/api/users.test.ts:12` · "uses GET /users"
**Category:** restates code
**Why it can go:** Asserts the URL literal; a wrong URL fails the e2e `users list` test.
**Decision:** [ ] apply · [ ] skip
**Comments:**

## Merge
### M1 · …

## Fix
### F1 · …

## Kept on purpose
…

## Gaps
…
```

Then stop and wait for the user to say they're done.

When they are, read the file again and work through it finding by finding:

- **Ticked apply, no comment** → apply as proposed.
- **Edited proposal text** → the edited text is now the instruction; apply that.
- **A comment that changes the change** ("keep the 250 row", "merge, don't
  delete") → apply it with that change.
- **A question or disagreement** → don't apply yet. Look at the code again,
  write your answer in the file under the comment as `**Reply:** …`, and
  change the proposal if the user is right. Leave the decision open.
- **Ticked skip, or nothing ticked and no comment** → leave the test alone.
- A comment on a kept test or a gap ("actually delete this", "write this one")
  is a new request: handle it like the others.

Apply the decided findings with step 5. In chat, list what you applied, what you
skipped, and which findings now have a reply waiting in the file. Mark the
applied ones in the file (`**Status:** applied`) so the next pass doesn't
redo them. Repeat until no finding has an open comment. Then offer to delete
the file.

### 5. Apply what the user confirmed

- Delete REMOVE tests; also drop helpers, fixtures and imports that only they
  used, so nothing dead stays behind.
- Rewrite MERGE groups as one table-driven test in the stack's idiom, keeping
  the clearest test name and a short description column per row.
- Apply FIX rewrites.
- Leave every test you didn't flag untouched, including formatting.

Then prove nothing broke:

1. Run the affected test files and the type-checker/linter if the project has
   one. Everything must pass.
2. If the project has coverage tooling, compare coverage of the **non-test**
   files touched by the removed tests before and after. A drop is fine only
   for lines you already reported as having nothing to break; any other drop
   means a removal was wrong: restore that test and say so.
3. Report what changed: tests before → after, files touched, and run time
   before → after for the affected files if you measured it.

Don't commit unless the user asks.

## Stack notes

Same rules in every stack; only the idioms change.

| Stack | Table-driven | Skips/placeholders to look for | Real waiting to fix |
|---|---|---|---|
| Vitest/Jest | `it.each` / `test.each` | `it.skip`, `it.todo`, `xit`, `expect(true)` | `setTimeout`, `sleep`, default `waitFor` polling → fake timers, `{ interval: 1 }` |
| pytest | `@pytest.mark.parametrize` | `@pytest.mark.skip`, `pass` body, `assert True` | `time.sleep` → `freezegun`/`time-machine`, injected clock |
| Go | `[]struct{...}` + `t.Run` | `t.Skip()`, empty `func Test…` | `time.Sleep` → injected clock, channels, `synctest` |
| JUnit | `@ParameterizedTest` | `@Disabled`, `assertTrue(true)` | `Thread.sleep` → `Clock` injection, Awaitility with short poll |
| RSpec | shared examples / `each` loop | `xit`, `pending`, `skip` | `sleep` → `travel_to`, `Timecop` |

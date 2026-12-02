# Test pruning review

*3 test files · 26 tests reviewed · whole suite (Vitest) · 02 Dec 2026*

How to review: tick **apply** or **skip** on each finding, and write anything
under **Comments**: a question, a disagreement, or a change ("keep the 250
row"). You can also edit the proposal text itself. A finding with neither box
ticked and no comment is skipped. Tell me in chat when you're done.

## Remove

### R1 · `src/api/users.test.ts:7` · "is defined"
**Category:** type system guarantees
**Why it can go:** A missing export fails the import and `tsc`, and every other test in the file breaks with it.
**Decision:** [x] apply · [ ] skip
**Comments:**

### R2 · `src/api/users.test.ts:11` · "uses the users URL"
**Category:** restates code
**Why it can go:** Checks the constant against its own literal; only fails when someone edits it on purpose.
**Decision:** [x] apply · [ ] skip
**Comments:**

### R3 · `src/api/users.test.ts:21` · "calls fetch exactly once"
**Category:** spy count, passing detail
**Why it can go:** No branch depends on the call count; "returns the users" runs the same path.
**Decision:** [ ] apply · [x] skip
**Comments:** we are adding retries next month, I want this one to stay as a guard

### R4 · `src/api/users.test.ts:44` · "works"
**Category:** placeholder
**Why it can go:** `expect(true).toBe(true)` never runs any code.
**Decision:** [ ] apply · [ ] skip
**Comments:**

### R5 · `src/api/users.test.ts:42` · `it.todo("handles pagination")`
**Category:** stub
**Why it can go:** No body, no linked issue, and `listUsers` doesn't paginate.
**Decision:** [ ] apply · [ ] skip
**Comments:** pagination is planned for next sprint, is it really worth deleting? doesn't it remind us?

## Merge

### M1 · `src/format/price.test.ts:5-12` → one `it.each`
**Proposal:** One `it.each` with 4 rows: `5` → `"$0.05"`, `-250` → `"-$2.50"`, `123456` → `"$1,234.56"`, `250_000_000` → `"$2.5M"`. Drop `100`, `250`, `999`, `1234`. Keep "rejects fractional cents" as its own test.
**Decision:** [x] apply · [ ] skip
**Comments:** keep the 999 row too, it caught a rounding bug once

## Fix

### F1 · `src/auth/redirect.test.ts:15` · "does not take too long"
**Proposal:** Delete this test entirely; it sleeps 1.5s for real and only re-checks the relative-path branch.
**Decision:** [x] apply · [ ] skip
**Comments:**

## Kept on purpose

- `redirect.test.ts:5-13`: open-redirect allowlist, security boundary; `:8` regression #214.
- `users.test.ts:27/32/37`: happy path and 401/other error mapping.

## Gaps

- `formatPrice` has no row at the $1M boundary (`99_999_999` / `100_000_000`).

# Titles, descriptions, labels and fields

## Title

Concise, and clear without opening the issue. Say the outcome for a feature and the problem for a bug. Aim for 70 characters or fewer. No type prefix: the label says it.

| Instead of | Write |
|---|---|
| Export | Let customers export their orders as CSV |
| Monitoring | Alert us when the API is down or slow |
| Fix email bug | Emails with several recipients expose every address |

## Description

A person reads the first part and understands. An agent reads all of it and can start without this conversation. Drop sections that would be empty; a small issue may need only the first three.

```markdown
## Summary
Two or three plain sentences: what is wrong or missing, and what will be different. No file names or jargon.

## Why
Who benefits, and what happens if we ignore this.

## Origin
Where it came from: the task, PR, review or person, with links. If an agent found it, say so and during which work.

## Current behavior
What happens today, with file paths and symbol names. For a bug: steps, expected and actual result.

## Scope
- What to change.

Out of scope: what not to touch, and where it is tracked.

## Acceptance criteria
- [ ] Results someone can check.

## Open decisions
- Question, options and the recommended one.

## Related
- Follows #12, similar to owner/repo#34.
```

- Prefer paths and symbol names to line numbers, which go out of date.
- Separate what was verified from what is assumed.
- Blockers, parent and milestone are set as native GitHub fields, not only written in the text.

## Labels

Four groups. The color shows the group, so the list is readable at a glance.

| Group | How many | Labels | Color |
|---|---|---|---|
| Type | exactly 1 | `bug`: something is broken | `D73A4A` red |
| | | `feature`: something new for users | `1F6FEB` blue |
| | | `enhancement`: improves something that exists | `A2EEEF` cyan |
| | | `chore`: maintenance, tooling, dependencies | `8C959F` grey |
| | | `documentation`: docs only | `0B3D91` dark blue |
| Area | 1–2 | the part of the system; the repo's own names (`db`, `rest-api`, `i18n`, `backend`…) | `1D9A8A` teal |
| Topic | 0–1 | `topic:<name>`: the product subject (`topic:billing`, `topic:auth`) | `8250DF` purple |
| Status | only when true | `needs-decision`: can't start until someone decides | `FBCA04` yellow |
| | | `idea`: maybe one day, not committed | `FBCA04` yellow |

- **Topic says which issues belong together.** Use the same name in every repo, so `gh search issues --owner <owner> --label "topic:billing"` finds the whole subject. Check the topics in related repos before adding one, and add it only when at least two issues will use it.
- **Reuse before creating.** Run `gh label list -L 100` first. If the repo already has a label with the same meaning (`future idea` for `idea`), use it. Don't rename or delete existing labels: workflows such as `actions/labeler` may apply them by name.
- **When nothing fits, propose a new label.** First decide its group, which gives the color:
  - Another part of the system, or a concern that cuts across it (`security`, `regulatory`): an area. Add it when at least two issues need it.
  - A product subject: a topic.
  - A new type or status: almost never. Propose it only if the developer asks.
- Name labels in lowercase, short, in the repo's style, always with a description so that people and agents use them the same way.
- "Blocked" is a native relation and "backlog" or "in progress" is the Project status. Neither is a label.
- Missing labels and color changes go in the table of proposed changes like any other write. Create with `gh label create <name> --color <hex> --description "<meaning>"`, and recolor with `gh label edit <name> --color <hex>`. Avoid `create --force`, which overwrites an existing label.

## Type and fields

Every issue gets a **type**, matching its type label: `bug` is Bug, `feature` and `enhancement` are Feature, `chore` and `documentation` are Task. If the repo has other types, use the closest one; if it has none, the label is enough.

Fields exist only in organizations that define them. Use their real names and options:

| Field | Who decides | Value |
|---|---|---|
| Priority | Propose it, with a one-line reason | **Urgent**: users are harmed now (data loss, open security hole, main flow broken). **High**: next up, or it blocks other work. **Medium**: worth doing, can wait. **Low**: nice to have |
| Effort | Propose it, from the code it touches | **Low**: one small change. **Medium**: several files or a migration. **High**: several PRs, several repos or unknowns |
| Start and Target date | Only the developer | Never invent a date or derive one from the effort |

- Most issues are Medium or Low. If everything is High, Priority says nothing.
- Leave a field empty when there is no basis for a value, and say so. Don't overwrite a value someone set without showing the old one.
- No fields in the repo: skip them. Don't create `priority:` or `effort:` labels instead.

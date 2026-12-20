---
name: open-pr
description: Wrap up the current dev branch. Updates CHANGELOG.md (under Unreleased, or under a new semver version if a release tag will follow), 
  commits only this task's files, pushes, opens a PR with gh that links the issue, and prints a squash-merge message.
argument-hint: "[issue number]"
disable-model-invocation: true
---

## Goal

Take a finished task on the current branch to an open pull request, with a changelog entry and a squash message 
ready to paste when merging. Work stays on the **current branch**: never create, switch or rebase branches here.

## Workflow

### 1. Understand the task

- `git status`, `git diff` and `git diff --staged` to see what changed.
- `git log --oneline <base>..HEAD` for commits already on the branch, where `<base>` is the default branch (`gh repo view --json defaultBranchRef -q .defaultBranchRef.name`).
- Find the issue number, in this order: the skill argument, a number in the branch name (`feat/123-foo`, `123-foo`, `fix-123`), the conversation. 
  If none is found, ask the developer; a PR without an issue is fine if they say so.
- If on the default branch, stop and tell the developer: this skill does not create branches.

### 2. Update the changelog

Only if `CHANGELOG.md` exists at the repo root. If it doesn't, skip this step and say so; don't create one.

Ask the developer:

> Will these changes be tagged as a release after merge?

- **No** → add the entry under `## [Unreleased]` (create that heading at the top of the entries if missing).
- **Yes** → ask for the version. Suggest the next one from the latest tag
  (`git describe --tags --abbrev=0`) and the change: breaking → major, feature → minor, fix only → patch. 
  Write the entry under `## [x.y.z]`, placed above the previous release.
  If `[Unreleased]` already has entries, ask whether to move them into the new version too.

Follow the file's existing format: section names (Added, Changed, Fixed, Removed…), bullet style, issue/PR link style, 
and link references at the bottom if the file keeps them. Write entries for users of the project, not a list of
commits: one bullet per user-visible change, linking the issue.

### 3. Commit

- Stage only the files that belong to this task, by explicit path (`git add <path>…`), never `git add -A` or `git add .`. Include `CHANGELOG.md`.
- If there are unrelated changes in the working tree, leave them unstaged and list them for the developer.
- Show the list of files about to be committed before committing.
- Message: follow the repo's convention (check `git log`); otherwise a short imperative subject and a body explaining why.
- Never `--no-verify`. If a pre-commit hook fails, fix the cause and create a new commit; don't amend a commit that may already be pushed.

### 4. Push and open the PR

- `git push -u origin HEAD`. Never force-push.
- If a PR already exists for the branch (`gh pr view --json url`), don't open a second one: report its URL and skip to step 5.
- `gh pr create --base <default branch>` with:
  - **Title**: short, describes the change.
  - **Body**: what changed and why, how it was tested, then `Closes #<issue>` on its own line (use `Refs #<issue>` if the PR only partly solves it).
  - Use a PR template if the repo has one (`.github/pull_request_template.md`).
- Report the PR URL.

### 5. Squash message

Output the message to use when squash-merging, in a fenced code block so it copies cleanly:

- First line: a short title (≤ 72 characters), then a blank line.
- Then one or more paragraphs explaining what changed and why.
- **No hard line breaks inside a paragraph**: each paragraph is a single line, separated from the next by one blank line. GitHub and git tools wrap it.
- End with `Closes #<issue>` as its own paragraph when there is an issue.

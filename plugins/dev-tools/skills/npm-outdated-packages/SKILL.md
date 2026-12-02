---
name: npm-outdated-packages
description: Run pnpm outdated (or npm/yarn outdated), fetch GitHub release notes for each outdated package, and produce a risk-assessed update report grouped by HIGH/MEDIUM/LOW risk. Use this skill whenever the user wants to review outdated dependencies, check what changed in package updates, get a safe-to-update list, or mentions "outdated", "pnpm outdated", "check deps", "dependency review", or asks which packages need updating or whether it's safe to upgrade. Invoke proactively before the user updates packages, so they see the risk first.
---

## Goal

Produce a dependency update report: for every outdated package, show the version bump, read the GitHub release notes covering the delta (current → latest), and assign a risk level so the user can decide what to update.

This skill only reviews. It doesn't run or suggest update commands, because the user decides what to update. If they asked to "update packages", say that this is the review step and the updates are theirs to pick.

## Steps

### 1. Get the outdated list

Pick the command from the lockfile, and use JSON output so you don't have to parse a table:

| Lockfile | Command |
|---|---|
| `pnpm-lock.yaml` | `pnpm outdated --format json` (add `-r` in a workspace, i.e. when `pnpm-workspace.yaml` exists) |
| `package-lock.json` | `npm outdated --json --long` (`--long` adds the dependency `type`) |
| `yarn.lock`, Yarn 1 | `yarn outdated --json` |
| `yarn.lock`, Yarn 2+ | No `outdated` command. Read each dependency from `package.json`, its installed version from `node_modules/<pkg>/package.json`, and the latest from the registry (step 3a). Under Plug'n'Play there is no `node_modules`: tell the user and stop. |

All of these exit non-zero when something is outdated; that's normal, parse stdout anyway.

Collect for each package: **name**, **current**, **latest**, **is_dev**, and **deprecated** if the output says so. A package with no current version (pnpm shows it as missing) isn't installed: list it under Notes in the report instead of rating it.

If nothing is outdated, report "All packages are up to date." and stop.

### 2. Determine initial risk level

Compare current and latest with semver:
- **Major bump** (X.y.z → X+n): 🔴 HIGH
- **Minor bump** (x.Y.z → x.Y+n): 🟡 MEDIUM
- **Patch bump** (x.y.Z → x.y.Z+n): 🟢 LOW

Below 1.0, semver lets every minor bump break the API, so shift one tier up: `0.y` minor bumps are 🔴 HIGH, `0.y.z` patch bumps are 🟡 MEDIUM. A latest that's a pre-release (`-beta`, `-rc`) is 🔴 HIGH. A deprecated package is 🔴 HIGH whatever the bump.

### 3. Fetch release notes

Use Bash with `curl` or `gh api`, not WebFetch: WebFetch returns a processed summary of the page and can cut off long JSON. Prefer `gh api` when `gh auth status` succeeds, because it's authenticated (5,000 requests/hour against 60 unauthenticated). Run the lookups for different packages in parallel.

**a. Resolve the repo from the npm registry**

Fetch `https://registry.npmjs.org/{name}/latest`. Use `/latest`, not the bare package URL: the full document lists every version ever published and runs to megabytes (about 16 MB for `typescript`). Encode the `/` in scoped names: `https://registry.npmjs.org/@sveltejs%2Fkit/latest`.

Read `repository`. It is either an object (`{ "url": ..., "directory": ... }`) or a shorthand string (`owner/repo`, `github:owner/repo`). Strip `git+`, `git://`, `ssh://git@`, `https://github.com/` and a trailing `.git` to get `owner/repo`. Keep `repository.directory` if present: it means the package lives in a monorepo, at that path.

If there's no GitHub repo, mark the package "⚪ No release data" and keep its bump-based risk.

**b. Find the releases in range**

Fetch `repos/{owner}/{repo}/releases?per_page=100`. Keep releases whose version is newer than current and at most latest. Tags come in two shapes:
- `v1.2.3` or `1.2.3`: strip the `v` and compare.
- `{package-name}@1.2.3` (monorepos released with changesets, e.g. `@sveltejs/kit@3.4.1`): only tags with this package's own name count. Other packages' tags in the same repo are not its releases.

If the oldest release on the page is still newer than current, fetch the next page (`&page=2`, …), up to 5 pages; past that, summarize what you have and say the range was cut short.

If there are no matching releases, fall back to the changelog: `https://raw.githubusercontent.com/{owner}/{repo}/HEAD/{directory}/CHANGELOG.md`, with `{directory}/` empty when the package isn't in a monorepo. Read only the sections between current and latest. If that 404s too, mark "⚪ No release data".

**c. Summarize the changes**

From the releases in range, write 2–4 bullets covering:
- Breaking changes ("breaking", "BREAKING CHANGE", migration notes)
- Security fixes ("security", "CVE", "vulnerability")
- Notable new features or deprecations

**Risk escalation** — raise the level when:
- The notes describe a breaking change → at least one tier up (LOW → MEDIUM, MEDIUM → HIGH)
- The notes describe a security fix or CVE → at least MEDIUM, and call it out in the bullets, since it's a reason to update rather than wait

### 4. Generate the report

Group by final risk level (HIGH → MEDIUM → LOW). Within each group, list production dependencies before dev dependencies. Mark dev dependencies with `(dev)` after the name.

Use this structure:

---

## Dependency Update Report

*{N} packages outdated · {DD MMM YYYY}*

---

### 🔴 HIGH RISK

These updates likely include breaking changes. Read the release notes carefully before updating.

#### `{package}` · {current} → {latest} · major bump

**What changed:**
- ...
- ...

[View releases ↗](https://github.com/{owner}/{repo}/releases)

---

### 🟡 MEDIUM RISK

Minor version bumps — new features or behavior changes. Generally safe but worth a skim.

#### `{package}` · {current} → {latest} · minor bump

**What changed:**
- ...

[View releases ↗](https://github.com/{owner}/{repo}/releases)

---

### 🟢 LOW RISK

Patch bumps — bug fixes and maintenance. Usually safe to update freely.

| Package | Current | Latest | Notes |
|---------|---------|--------|-------|
| `{package}` | {current} | {latest} | {one-line summary or "bug fixes / maintenance"} |

---

For a package without release data, replace "What changed" (or the Notes cell) with "⚪ No release data" and link the npm page instead: `https://www.npmjs.com/package/{name}`. Name the reason a package was escalated (0.x, pre-release, deprecated, breaking change, security fix) in its first bullet.

End with a **Notes** line only if there's something to say: packages not installed, ranges cut short, or lookups that failed.

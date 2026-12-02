---
name: npm-outdated-packages
description: Run pnpm outdated (or npm/yarn outdated), fetch GitHub release notes for each outdated package, and produce a risk-assessed update report grouped by HIGH/MEDIUM/LOW risk. Use this skill whenever the user wants to review outdated dependencies, check what changed in package updates, get a safe-to-update list, or mentions "outdated", "pnpm outdated", "update packages", "check deps", "dependency review", "upgrade packages", or asks which packages need updating or whether it's safe to update. Invoke proactively when the user is about to update packages or asks about upgrade safety.
---

## Goal

Produce a dependency update report: for every outdated package, show the version bump, fetch the GitHub release notes covering the delta (current → latest), and assign a risk level so the user can decide what to update.

## Steps

### 1. Get the outdated list

Run `pnpm outdated` (or `npm outdated --json` / `yarn outdated` depending on the project's package manager). Parse the output to collect for each package:
- **name** (strip `(dev)` suffix from pnpm output — it's display metadata)
- **current** version
- **latest** version
- **is_dev** (whether it's a dev dependency)

If nothing is outdated, report "All packages are up to date." and stop.

### 2. Determine initial risk level

Compare current and latest versions using semver rules:
- **Patch bump** (x.y.Z → x.y.Z+n): 🟢 LOW
- **Minor bump** (x.Y.z → x.Y+n.z): 🟡 MEDIUM
- **Major bump** (X.y.z → X+n.y.z): 🔴 HIGH

### 3. Fetch release notes from GitHub

Run these lookups in parallel — one WebFetch call per package is fine and much faster than sequential.

**a. Resolve the GitHub repo from the npm registry**

Fetch: `https://registry.npmjs.org/{package-name}`

(For scoped packages like `@tailwindcss/postcss`, URL-encode the `@` as `%40`: `https://registry.npmjs.org/%40tailwindcss%2Fpostcss`)

Look in the response JSON for `repository.url` or `repository`. Strip git protocol prefixes (`git+`, `git://`, `ssh://git@`) and extract just the `owner/repo` slug (e.g., `sveltejs/kit`). Drop any trailing `.git`.

If no GitHub URL is found → mark the package as "⚪ No release data" and group it by bump type.

**b. Fetch releases from the GitHub API**

Fetch: `https://api.github.com/repos/{owner}/{repo}/releases?per_page=50`

Filter to releases whose tag falls in the range (current, latest] — newer than current, at most latest. Tags are usually `v1.2.3` or `1.2.3`. Match by stripping the `v` prefix and comparing semver.

If the releases endpoint returns an empty array, fall back to the raw CHANGELOG:
`https://raw.githubusercontent.com/{owner}/{repo}/main/CHANGELOG.md`
(try `master` if `main` returns 404)

**c. Summarize the changes**

From the filtered releases, extract 2–4 bullets covering:
- Breaking changes (look for "breaking", "BREAKING CHANGE", migration notes)
- Security fixes ("security", "CVE", "vulnerability")
- Notable new features or deprecations

For monorepo packages (e.g., `@sveltejs/kit` lives inside `sveltejs/kit`), releases cover the whole monorepo — note this briefly.

**Risk escalation** — upgrade the initial level when:
- Release notes mention "breaking" or "BREAKING CHANGE" → escalate at least one tier (LOW → MEDIUM, MEDIUM → HIGH)
- Release notes mention "security" or a CVE → escalate to at least MEDIUM

### 4. Generate the report

Group by final risk level (HIGH → MEDIUM → LOW). Within each group, list production dependencies before dev dependencies.

Use this structure exactly:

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

[View releases ↗]({https://github.com/owner/repo/releases})

---

### 🟡 MEDIUM RISK

Minor version bumps — new features or behavior changes. Generally safe but worth a skim.

#### `{package}` · {current} → {latest} · minor bump

**What changed:**
- ...

[View releases ↗]({github releases url})

---

### 🟢 LOW RISK

Patch bumps — bug fixes and maintenance. Usually safe to update freely.

| Package | Current | Latest | Notes |
|---------|---------|--------|-------|
| `{package}` | {current} | {latest} | {one-line summary or "bug fixes / maintenance"} |

---

*Packages with no GitHub releases data are noted inline.*

---

## Notes

- This is a **review-only** skill. Do not suggest or run `pnpm update` commands — the user decides what to update.
- Run the npm registry + GitHub API lookups in parallel across all packages to save time.
- The GitHub public API allows ~60 unauthenticated requests/hour. For typical projects (< 30 packages) this is never a concern.
- If `pnpm outdated` exits with a non-zero code, that's normal (it exits 1 when packages are outdated) — parse stdout regardless.

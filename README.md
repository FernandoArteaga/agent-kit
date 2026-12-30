# agent-kit

Personal skills and workflows for coding agents. The repo is a Claude Code
marketplace (`fernando`) holding several plugins, one per theme, each installed
on its own.

## Plugins

| Plugin | What it's for |
|---|---|
| `dev-tools` | Software development: dependencies, code and tooling. |
| `web-design` | Web interfaces: research, UI variants, polish, stress tests and mobile fixes. |

## Install

```
/plugin marketplace add FernandoArteaga/agent-kit
/plugin install dev-tools@fernando
```

`web-design` has skills that trigger on their own, so install it per project:

```
claude plugin install web-design@fernando --scope project
```

While developing, add the local checkout instead:

```
/plugin marketplace add ~/Developer/FernandoArteaga/agent-kit
```

Skills are namespaced by the plugin name, e.g. `/dev-tools:npm-outdated-packages`.

## Reload after local changes

Installs run from a cached copy, so edits in the checkout don't show up until
the plugin is updated:

1. Bump `version` in `plugins/<plugin>/.claude-plugin/plugin.json`.
2. Refresh the marketplace and update the plugin:

   ```
   claude plugin marketplace update fernando
   claude plugin update dev-tools@fernando
   ```

3. Restart Claude Code to load the new version.

To test edits without reinstalling, start a session that loads the plugin
folder directly (picks up changes on each restart, no version bump needed):

```
claude --plugin-dir ~/Developer/FernandoArteaga/agent-kit/plugins/dev-tools
```

## Skills

### dev-tools

| Skill | What it does |
|---|---|
| `gh-issues` | Answers "what's next?" and "what is #123?", and organizes, plans and creates GitHub issues with the `gh` CLI. Checks for an existing issue before creating one, and shows every change for one OK. |
| `npm-outdated-packages` | Lists outdated npm/pnpm/yarn packages, reads their release notes and groups updates by risk. |
| `open-pr` | Run it yourself: `/dev-tools:open-pr [issue number]`. Wraps up the current branch: updates `CHANGELOG.md` (Unreleased or a new version), commits only the task's files, pushes, opens a PR linked to the issue and prints a squash message. |
| `prune-tests` | Run it yourself: `/dev-tools:prune-tests [files, folder, branch or PR]`. Audits a test suite, flags tests that cost CI time without catching a real regression, and removes or merges them once you confirm. For large suites it writes a review file you comment on. |

### web-design

Unmodified copies from [emilkowalski/skills](https://github.com/emilkowalski/skills)
(MIT). Source commit and update steps: [SOURCE.md](plugins/web-design/SOURCE.md).

| Skill | What it does |
|---|---|
| `break-ui` | Feeds a component realistic worst-case data (long names, missing fields, empty lists) and reports what breaks. |
| `emil-design-eng` | Guides the polish of buttons, hovers, transitions and other interface details. |
| `fix-layout-shift` | Finds content that moves while a page loads or updates, and fixes the cause. |
| `mobile-native` | Fixes what makes a web app feel wrong on a phone: sticky hovers, `100vh`, input zoom, the notch. |
| `prototype` | Run it yourself: `/web-design:prototype <UI piece>`. Builds several different versions behind a picker, then keeps the one you choose. |
| `ui-research` | Studies how the best interfaces solve a UI question and ends with one recommendation. |

## Layout

```
.claude-plugin/
  marketplace.json         # lists the plugins under plugins/
plugins/<plugin>/
  .claude-plugin/plugin.json
  skills/<name>/SKILL.md
```

To add a plugin, create `plugins/<plugin>/` with its own `plugin.json` and add
an entry to `marketplace.json`. Add `agents/`, `commands/`, `hooks/hooks.json`
or `.mcp.json` inside a plugin's folder when needed.

## Checks

```
claude plugin validate .                    # marketplace
claude plugin validate plugins/dev-tools    # one plugin
pre-commit install                          # once per clone
```

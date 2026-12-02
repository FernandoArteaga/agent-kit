# agent-kit

Personal skills and workflows for coding agents, packaged as a Claude Code
plugin. The repo is also its own marketplace (`fernando`).

## Install

```
/plugin marketplace add FernandoArteaga/agent-kit
/plugin install agent-kit@fernando
```

While developing, add the local checkout instead:

```
/plugin marketplace add ~/Developer/FernandoArteaga/agent-kit
```

Skills are namespaced by the plugin name, e.g. `/agent-kit:npm-outdated-packages`.

## Skills

| Skill | What it does |
|---|---|
| `npm-outdated-packages` | Lists outdated npm/pnpm/yarn packages, reads their release notes and groups updates by risk. |

## Layout

```
.claude-plugin/
  plugin.json        # plugin manifest
  marketplace.json   # makes this repo installable as a marketplace
skills/<name>/SKILL.md
```

Add `agents/`, `commands/`, `hooks/hooks.json` or `.mcp.json` at the repo root
when needed. Bump `version` in `plugin.json` on each release so installs pick up
the update.

## Checks

```
claude plugin validate .
pre-commit install   # once per clone
```

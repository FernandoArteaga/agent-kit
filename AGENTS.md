# Agent guide: agent-kit

Marketplace (`fernando`) holding several Claude Code plugins, one per theme
(e.g. `dev-tools`; later `devops`, `paper-translation`).

## Rules

- One plugin per folder: `plugins/<plugin>/`, with its manifest at
  `plugins/<plugin>/.claude-plugin/plugin.json` and an entry in
  `.claude-plugin/marketplace.json` (`source: ./plugins/<plugin>`).
- One skill per folder: `plugins/<plugin>/skills/<name>/SKILL.md`, with `name`
  matching the folder. Optional evals go in `skills/<name>/evals/`.
- Keep the plugin and skill tables in `README.md` in step with `plugins/`.
- Bump `version` in the plugin's `plugin.json` for every change that should
  reach installed copies; installs run from a cached copy, not this checkout.
- Run `claude plugin validate .` (marketplace) and
  `claude plugin validate plugins/<plugin>` after editing manifests.
- Commits go through pre-commit (gitleaks + JSON/YAML checks + plugin
  validation). Never bypass it with `--no-verify`. No secrets, tokens or
  personal data in skills.

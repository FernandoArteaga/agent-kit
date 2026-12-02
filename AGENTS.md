# Agent guide: agent-kit

Claude Code plugin (`agent-kit`) and marketplace (`fernando`) in one repo.

## Rules

- One skill per folder: `skills/<name>/SKILL.md`, with `name` matching the
  folder. Optional evals go in `skills/<name>/evals/`.
- Keep the skill table in `README.md` in step with `skills/`.
- Bump `version` in `.claude-plugin/plugin.json` for every change that should
  reach installed copies; installs run from a cached copy, not this checkout.
- Run `claude plugin validate .` after editing manifests.
- Commits go through pre-commit (gitleaks + JSON/YAML checks). Never bypass it
  with `--no-verify`. No secrets, tokens or personal data in skills.

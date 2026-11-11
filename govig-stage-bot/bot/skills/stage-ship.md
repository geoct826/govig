# Stage ship pipeline

Use this skill when someone asks to build a feature and put it on App Engine stage.

## Goal

Change the govig checkout, prove it locally, then deploy only to stage. Never deploy prod. Project and URL come from the `deploy_stage` tool result (`config/stage.env`).

## Steps

1. Restate the request in one short sentence and list the files you expect to touch.
2. Implement the smallest change that satisfies the request in the govig workspace.
3. Call `run_local_tests` with suite `all` (runs `govig`, `feature`, `tsc`, and `vitest` / `npm test`). Do not deploy until all four pass.
4. If tests fail, fix the root cause and re-run suite `all`. Do not deploy.
5. When all suites pass, call `deploy_stage` with a short summary. That tool parks for human approval.
6. After deploy succeeds, reply with the stage URL from the tool result and what changed.

## Rules

- Prefer existing govig patterns (`docs/`, `AGENTS.md` / Ponytail).
- Do not invent new GCP projects or env names.
- Do not run `govig deploy prod`.
- Do not print secrets from `env/`.

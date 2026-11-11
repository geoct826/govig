# Deploy

Cloud deploys are `govig deploy stage` and `govig deploy prod` only. Bare `govig deploy` prints usage and exits. Neither command bootstraps an admin.

## Commands

```bash
govig deploy stage
govig deploy prod
```

Each command loads `config/<env>.env`, builds the Vite app with that file’s public keys (`VITE_*`, `PUBLIC_BASE_URL`), requires JWT keys under `env/<env>/`, writes an injected `app.yaml` and an ignore file that uploads only `env/<env>/`, then runs `gcloud app deploy` for `app.yaml`, `queue.yaml`, and `cron.yaml` with `--project` from `GCP_PROJECT`.

`govig build` still builds with `config/prod.env` only.

## GCP_PROJECT

`GCP_PROJECT` is required in `config/stage.env` and `config/prod.env`. An empty value fails and names the file. The project id is not hardcoded in the `govig` binary. Operators fill the value before the first deploy to that env.

## Secrets

Deploy requires `env/<env>/private.key` and `env/<env>/public.key`. The ignore file uploads that env directory and skips `env/dev/` and the other deploy env. Config file layout and key meanings are `docs/config.md`.

## Prerequisites

- `gcloud` on `PATH`, authenticated for the target project
- An App Engine app already created on that project
- Operator-filled `PUBLIC_BASE_URL`, `CORS_ORIGINS`, and `GCP_PROJECT` in `config/<env>.env`
- Matching secrets under `env/<env>/`

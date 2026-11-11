# Runtime config

Non-secret settings that change by environment live in committed `config/<env>.env`. Secrets and JWT keys live in gitignored `env/<env>/`. One `app.yaml` holds handlers and prod fallbacks; `govig` injects the matching config when it starts or deploys.

## Layout

| Path | Git | Role |
| --- | --- | --- |
| `config/dev.env` | committed | Origin, CORS, and file paths for local `govig dev` |
| `config/stage.env` | committed | Same for `govig deploy stage`, including `GCP_PROJECT` |
| `config/prod.env` | committed | Same for `govig deploy prod`, including `GCP_PROJECT` |
| `env/dev/` | ignored | JWT keys, `task_queue_secret`, `bootstrap_secret`, `smtp2go_api_key`, `ga_api_secret` for local |
| `env/stage/` | ignored | Same for stage (uploaded only on stage deploy) |
| `env/prod/` | ignored | Same for production except bootstrap (uploaded only on prod deploy) |
| `app.yaml` `env_variables` | committed | Prod fallbacks if inject is skipped |

## Keys

| Variable | Meaning |
| --- | --- |
| `PUBLIC_BASE_URL` | Site origin, no trailing slash (mail links, logs, JWT issuer) |
| `CORS_ORIGINS` | Comma-separated allowlist, or `*` |
| `JWT_PRIVATE_KEY_PATH` / `JWT_PUBLIC_KEY_PATH` | PEM paths under `env/<env>/` |
| `TASK_QUEUE_SECRET_FILE` | Single-line task secret path |
| `BOOTSTRAP_SECRET_FILE` | Local-only admin bootstrap secret path (`docs/authorization.md`) |
| `SMTP2GO_API_KEY_FILE` | SMTP2GO API key path |
| `GA_MEASUREMENT_ID` | GA4 stream id (`G-…`). Empty disables browser and Measurement Protocol tracking |
| `GA_API_SECRET_FILE` | Measurement Protocol API secret path |
| `GOOGLE_ADS_ID` | Google Ads id (`AW-…`). Empty = off |
| `GOOGLE_ADS_CONVERSIONS` | `event:label` pairs for Ads conversions. Empty = no conversion hits |
| `GOOGLE_SITE_VERIFICATION` | Search Console HTML-tag token. Empty = no meta |
| `GCP_PROJECT` | App Engine project id for `govig deploy stage\|prod`. Required in stage/prod config. Empty fails. Not used by the running app |
| `OBJECT_BUCKET` | GCS bucket for object put/delete (`docs/storage.md`). Empty = storage off |

Platform numbers (access token TTL, refresh session, page size) stay in `variables/limits.go`. Account rate/password limits stay in `feature/account/store/limits.go`. Analytics behavior is `docs/analytics.md`. Deploy command details are `docs/deploy.md`.

## Commands

- `govig dev` loads `config/dev.env`, overlays any of those keys already set in the shell, passes them to `dev_appserver` as `--env_var`, sets `VITE_GA_MEASUREMENT_ID`, `VITE_GOOGLE_ADS_ID`, `VITE_GOOGLE_ADS_CONVERSIONS`, and `VITE_GOOGLE_SITE_VERIFICATION` from the matching config keys for the Vite process, and ensures `env/dev/` (creates local task-queue and bootstrap secrets if missing; copies from legacy `env/` or `secrets/` when present).
- `govig build` loads `config/prod.env` the same way and sets those `VITE_*` keys for `npm run build`.
- `govig deploy stage` and `govig deploy prod` each load that env’s config, require `GCP_PROJECT` and `env/<env>/` JWT keys, and upload only that env’s secrets. See `docs/deploy.md`.

## Local JWT keys

`main` loads `JWT_PRIVATE_KEY_PATH` and `JWT_PUBLIC_KEY_PATH` before serving. A missing or unreadable key logs `jwt.keys` at CRITICAL and exits; the instance does not start with lazy load on first sign-in.

```bash
mkdir -p env/dev env/stage env/prod
openssl genrsa -out env/dev/private.key 2048
openssl rsa -in env/dev/private.key -pubout -out env/dev/public.key
chmod 600 env/dev/private.key
cp env/dev/private.key env/dev/public.key env/stage/
cp env/dev/private.key env/dev/public.key env/prod/
# Use different stage and prod keys before a real deploy.
```

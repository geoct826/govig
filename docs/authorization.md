# Authorization habits

As-built rules for agents and humans adding API surface. Read this before a new root field, a new scope model, or a cross-user mutation. Account’s current gates and levels are `docs/account-flow.md`. Scope catalog wiring is `docs/feature.md`. Task delivery trust is `docs/task-queue.md`. GraphQL `extensions.code` matches log events via `service.Fail` — `docs/api-errors.md`.

## Same PR checklist

1. **Classify every new root field** in `feature/root_auth.go` (`RootPublic`, `RootOptional`, or `RootUser`) in the same change that adds it to a domain `schema.graphql`. Unknown fields require a user at the gate; `go test ./feature` fails if the composed schema and the registry diverge.
2. **Export scope model names** in that domain’s `scopes.go` (`var Scopes`) before the first `require` / `requireSelfOr` / `scopeAllows` / `allowsSelfOr` call for that model. Run `go generate ./feature` (or leave `govig dev` running) so `feature.ScopeModels` and `model.SetKnownScopeModels` pick them up. Do not hand-edit a central allowlist in `main`.
3. **Pick one authz helper** and keep the pattern:
   - Self-only (no other `userId`, no scope): `requireUser`
   - Self or another user with a scope: `requireSelfOr` (self skips scope; another target uses `require`)
   - Always needs a scope (invite, directory, scopeCreate): `require`
   - Soft-hide a field: `allowsSelfOr` / `scopeAllows`
4. **Do not invent a third signed-in check.** Do not hand-roll `GetUserId == "" → invalid token` in new resolvers. Client-visible auth failures use `service.Fail` so log `event` and `extensions.code` stay one string (`docs/api-errors.md`).

Keep scope and ownership checks in resolvers, including nested fields. A public root field can still require proof in its resolver. For example, refresh and sign-out check the refresh cookie or an explicit refresh token even when the access JWT has expired.

## Person levels (account today)

| Level | Meaning |
| --- | --- |
| `person` PermRead | `persons` directory (email included by design); Accounts admin page at `/govig/accounts` (sidebar Admin section) |
| `person` PermWrite | `personInvite` only; Invite on Accounts |
| `person` PermAdmin | Cross-user `personUpdate`, `emailChange`, `passwordForget(userId)`; those actions on Accounts when the row has a `userId` |
| `device` PermAdmin | Device mint-limit override status/set/clear; Devices admin at `/govig/device` |

## Page levels (CMS)

| Level | Meaning |
| --- | --- |
| `page` PermWrite | Open `/govig/content`, list pages and blocks, create/update pages, and create/update/delete blocks |
| `page` PermAdmin | Delete a page (blocked while blocks remain) |

## Job levels

| Level | Meaning |
| --- | --- |
| `job` PermRead | View `/govig/jobs`, including observed attempts and outcomes |
| `job` PermAdmin | Queue a manual retry when the job type and status allow it |

See [Job history and retry](jobs.md).

Self paths for name, email, and forget need no person scope. Session wipe for another user needs `session` PermAdmin. Granting scopes needs `scope` PermAdmin (`scopeCreate`); Accounts shows Set scope when the caller has that level and the row has a `userId`.

## First super admin (bootstrap)

`scopeCreate` already requires `scope` PermAdmin, so the first grant cannot come from GraphQL. Prefer the CLI (not run on `govig deploy`):

```bash
# Local: govig dev must be running (writes into its App Engine file Datastore)
govig bootstrap-admin --email=you@example.com

# Deployed GCP project (Application Default Credentials; unset the emulator host)
unset DATASTORE_EMULATOR_HOST
govig bootstrap-admin --email=you@example.com --project=YOUR_GCP_PROJECT
```

`--email` is required. The command generates a strong password, prints it once, creates a validated person+user when missing, and ensures `person` PermAdmin, `scope` PermAdmin, `device` PermAdmin, and `job` PermAdmin. It does not grant `page` scopes; use `scopeCreate` (or Accounts Set scope) for Content admin. Re-running for the same email does not reset the password; it only ensures those scopes. `--password-reset` sets a new password, prints it once, and deletes that user’s refresh sessions.

**Local:** without `--project`, the CLI POSTs to `http://localhost:8080/_local/bootstrap-admin` with `X-Govig-Bootstrap-Secret` from `env/dev/bootstrap_secret` (`BOOTSTRAP_SECRET_FILE` / `BOOTSTRAP_SECRET`). `govig dev` creates that file with a default when missing. The handler is 404 when the secret is empty, so production stays closed unless someone sets the secret. Override API base with `GOVIG_API_URL` if needed.

**Production:** `--project` uses ADC and the Cloud Datastore client. If `DATASTORE_EMULATOR_HOST` is set together with `--project`, writes still go to the emulator (a warning is printed).

Manual Datastore puts remain a fallback: kind `Scope`, key id `helper.FNVHash(userId + "-" + model)`, properties `UserId`, `Model`, `Permission`. Clear `scope:user:` + userId in memcache or wait out `cache.DefaultTTL`.

`ScopesGetFromUserId` loads those keys with `GetMulti` once the wire catalog is set. It does not query by `UserId` (that query can miss a fresh write on the local App Engine datastore and then cache the miss).

After that, the holder uses `scopeCreate` for everyone else. Trust who holds `scope` Admin.

## Task secret

Push and cron trust (headers, `TASK_QUEUE_SECRET_FILE`, local defaults) live in `docs/task-queue.md` and `docs/cron.md`. Secret file layout is `docs/config.md`. Local `govig dev` also creates `env/dev/bootstrap_secret` for admin bootstrap above; do not set a bootstrap secret in prod.

## When this writeup changes

Update it in the same change when root-gate classes, helper names, person or page level meaning, or bootstrap CLI behavior change.

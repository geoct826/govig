# Cron

App Engine Cron hits mounted task paths on a schedule. `cron.yaml` sits next to `app.yaml`. `govig deploy stage|prod` uploads `app.yaml`, `queue.yaml`, and `cron.yaml` for that env. The local `dev_appserver` reads `cron.yaml` the same way. Deploy details: `docs/deploy.md`.

## Trust

Cron sets `X-Appengine-Cron: true` and strips that header from outside requests. Handlers that may run from cron call `service.FromTask` (`FromQueue` or `FromCron`). Cron does not carry `X-Govig-Task-Secret`; the cron header alone is the trust signal. Push-queue deliveries still use `FromQueue` (queue name + secret when configured).

## Current jobs

| Schedule | URL | Handler |
| --- | --- | --- |
| every 24 hours | `/tasks/expire-tokens` | Deletes expired refresh `Session` rows (and their access grants) and expired `EmailVerification` rows (including OTP and signup proof). Drops any `TaskName` still on the email queue for those verification rows. |

Each run deletes up to 200 sessions and 200 verification rows. Leftovers wait for the next run. The handler logs `account.expired_cleaned` with the counts. A Datastore or `DeleteTask` error returns 500. Cron has no retry policy configured in `cron.yaml`. The job history records a failed cron invocation, which an operator can retry through the default queue.

Each expiry cleanup invocation appears in [Job history](jobs.md). A job administrator can retry a failed invocation through the default queue.

## Adding a cron job

1. Mount a `/tasks/<name>` handler that uses `service.FromTask` (or `FromCron` if cron-only).
2. For tracked work, set `AllowCron` on the handler’s `JobType`.
3. Add a row to `cron.yaml` with `url` and `schedule`.
4. Document it here and in `docs/logging.md` if it emits a new event.

Do not put secrets in the cron URL. Cron uses GET; do not require POST.

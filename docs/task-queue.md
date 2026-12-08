# Task queue

The queues are built. `service.Enqueue` adds a POST task to the queue the caller names. `service.DeleteTask` removes one from that same queue and ignores a missing or finished name. Account mail uses the `email` queue (table at the end of this writeup). `default` stays for work that is not mail.

Push tasks use `google.golang.org/appengine/v2/taskqueue`. `govig dev` runs them from `queue.yaml`, which `dev_appserver` reads next to `app.yaml`. `govig deploy stage|prod` uploads `app.yaml` and `queue.yaml` for that env. That upload publishes the queue through the Cloud Tasks admin API. The Go app still adds tasks with the App Engine API. A goroutine after the handler returns is not a task: App Engine standard can stop it with the request, and nothing retries it.

`default` and `email` each run at `5/s` with a bucket of `5`. A failed task runs once and is then retried five times, waiting 10s, 20s, 40s, 80s, and 160s. `task_age_limit` is unset. With both limits set, the dev server keeps retrying until both are exhausted. Add another queue only when a task needs a different rate or retry. Schedules live in `cron.yaml` (`docs/cron.md`). Tracked job types appear in [Job history](jobs.md).

## Pieces

| Path | Role |
| --- | --- |
| `queue.yaml` | Queues `default` and `email`, with rate, bucket, and retry parameters. |
| `service/jobs.go` | `MountJob`, observed delivery outcomes, and manual retry policy. |
| `service/task.go` | `Enqueue`, `DeleteTask`, `FromQueue`, `FromCron`, and `FromTask`. |
| `feature/<name>/task/` | One file per task. Each file owns its path, payload, and handler. Shared unexported helpers may sit beside those files. Delivery tracking is `service/jobs.go`, not a separate runner. |
| `feature/<name>/tasks.go` | `Mount` registers that domain's task paths. `feature/wire_gen.go` calls every `Mount`. |
| `cron.yaml` | Scheduled GETs to task paths. See `docs/cron.md`. |
| `cmd/govig/main.go` | `govig deploy stage|prod` passes `app.yaml`, `queue.yaml`, and `cron.yaml` for that env. |

`app.yaml` sends the task namespace to Go. An unregistered task path returns 404, so the queue can report and retry the failed delivery.

`Enqueue` takes the request context, a queue name, a path `/tasks/<name>`, a task name, and `url.Values`. For tracked work, an empty name makes Govig assign one before enqueue so delivery can be correlated with history. For other work, the queue assigns it. An empty queue name returns an error and adds nothing. It uses the App Engine context from `GetGAEContext`, adds one POST task with `taskqueue.Add`, and returns that error. A path that is not a single task name under `/tasks/` returns an error and adds nothing. The caller enqueues before it returns. The payload stays small: ids, addresses, and for a mail task the link base. Not a rendered mail body. Account mail passes `service.QueueEmail`. `DeleteTask` uses that same queue, because a task name exists on one queue.

`FromQueue` is true when `X-AppEngine-QueueName` is non-empty and, when a task secret is configured, the request also carries that value in `X-Govig-Task-Secret`. The secret is the trimmed contents of `TASK_QUEUE_SECRET_FILE` (default `env/prod/task_queue_secret`; local uses `env/dev/` via `config/dev.env`). `Enqueue` adds the header when that secret is non-empty. App Engine sets the queue-name header on a push delivery and strips it from outside requests. The shared secret still stops a forged queue-name header on hosts that do not strip it. `govig dev` creates `env/dev/task_queue_secret` with a local default when the file is missing. `govig deploy stage|prod` uploads that env’s `env/<env>/` (not `env/dev/`); put a long random value in `env/stage/task_queue_secret` and `env/prod/task_queue_secret` before cloud use. An empty or missing secret keeps the queue-name check only. `TASK_QUEUE_SECRET` in the environment overrides the file when set (tests). A handler that fails `FromQueue` writes 403 and does not run the work. Paths are `docs/config.md`. Deploy details: `docs/deploy.md`.

`FromCron` is true when `X-Appengine-Cron` is `true` (App Engine Cron strips that header from outside requests). `FromTask` is `FromQueue` or `FromCron`. Handlers that cron may hit use `FromTask`. Cron does not send the task secret.

The handler is wrapped with `service.Middleware`, same as `/graphql`, so `GetGAEContext`, `GetPublicBaseURL`, and the logger exist. That middleware writes the request log in `docs/logging.md`. The task line's `queue` is `X-AppEngine-QueueName`, and its client IP is the queue's, not the caller's. A task that sends a link puts the site origin in the payload as `base` (`GetPublicBaseURL`). That value is `PUBLIC_BASE_URL` when set, and otherwise the scheme and host of the request that enqueues. The task builds the link from `base`. If `base` is missing, the task uses its own request host. The task request's IP is not the caller's IP.

The handler writes 200 when the work is done or should not be retried. It writes 500 when a later attempt could succeed. The queue retries only a non-2xx response, up to the retry limit in `queue.yaml`.

## Adding a task

1. Add `feature/<domain>/task/<name>.go` with a path `/tasks/<name>` and a handler.
2. Register the path in the domain’s `Mount`. Use `service.MountJob` for tracked work. It includes middleware and takes a `JobType` with the queue and retry limit. Supply a `Retry` policy when the job supports manual retry. Use `service.Middleware` for a plain handler. Keep the handler’s `FromQueue` or `FromTask` check. See [Job history](jobs.md) and [Feature registration](feature.md).
3. Call `Enqueue` with the queue name from the request that decides the work is needed, and return to the client after `Enqueue` returns. Mail uses `service.QueueEmail`.
4. Add one test that a request without `X-AppEngine-QueueName` gets 403 and does not run the work.
5. A task that sends a link includes `base` from the enqueuing request.

Do not log tokens or task secrets. Do not take a second rate-limit hit inside the task. A second delivery is the handler's job. `Enqueue` does not dedupe.

The dev server’s admin page and the Cloud console list work still in a queue. `/govig/jobs` retains the observed history for registered job types after the queue removes the task.

## Mail task contract

Account mail tasks share one mint / send / release pattern. Per-task writeups only record deltas (who gets mail, purpose, path).

1. **Enqueue early.** The mutation returns `accepted` after `Enqueue` (or logs enqueue failure and still returns `accepted` when that is the contract). The handler sends through `helper.EmailSender`, which uses the Bird HTTP API in production.
2. **Task name.** `{prefix}-{fnv64(normalizedEmail)}-{UTC timestamp to milliseconds}`. Stored on the verification row as `TaskName`.
3. **Mint.** New `EmailVerification` row with purpose, hashed token, `PendingToken` (raw), `TaskName`, expiry. Leave other live rows of that purpose in place until send succeeds. If a live row already has this task’s `PendingToken` + name, resend that token (queue retry) — do not mint another.
4. **Send.** `helper.LinkMail` with subject/sentence from `feature/account/store/mailCopy.go`. Host from payload `base` (`GetPublicBaseURL`), else the task request host. OTP and notice emails send plain text and HTML without a verification link.
5. **After Bird accepts.** Clear `PendingToken`, delete other rows of that purpose, `DeleteTask` on the **`email`** queue for names on those rows (missing task ignored). Return 200 even if a clear/delete fails (log it). A 500 after a successful send can mint a replacement and drop the mailed link — avoid that.
6. **Send failure.** Leave rows, return 500 so the queue retries the same pending token.
7. **When the link is used.** After the account change saves, `DeleteTask` for names on those rows (email queue), then delete the rows.
8. **Locks.** Five wrong secrets in 30 minutes for that person+purpose: task returns 200 and does not mint. New mail does not reset the count.
9. **No second rate limit** inside the task. Tokens are never logged.

## Account mail tasks

| Doc | Path | Enqueued by | Name prefix |
| --- | --- | --- | --- |
| `docs/forget-password-task.md` | `/tasks/forget-password-email` | `passwordForget` | `forgetPassword-` |
| `docs/register-task.md` | `/tasks/register-email` | `personRegister` | `register-` |
| `docs/resend-task.md` | `/tasks/resend-email` | `emailVerificationResend` | `resend-` |
| `docs/otp-task.md` | `/tasks/otp-email` | `sessionCodeRequest` | `otp-` |
| `docs/invite-task.md` | `/tasks/invite-email` | `personInvite` | `invite-` |
| `docs/email-change-task.md` | `/tasks/email-change` | `emailChange` | `emailChange-` (current address) |
| (same) | `/tasks/email-changed` | `emailChangeVerify` | `emailChanged-` (old address; notice only, no token row) |

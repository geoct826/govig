# Job history and retry

`/govig/jobs` lists recorded executions newest first. Expand **Attempts** to see the observed delivery count, timestamps, outcome, job ID, and links between original and retry job IDs. Use **Refresh** to load changes. `govig bootstrap-admin` grants `job` Admin. Give other operators `job` Read for history or `job` Admin for retry, through the Accounts scope editor.

Govig continues to run background work through the App Engine queues. `service.MountJob` registers a handler and its tracking policy. `service.Enqueue` records work when the task path and queue match a registered type. `service.MountJob` includes request middleware. The handler still owns the delivery trust check. The wrapper also records trusted deliveries of work queued before tracking was enabled. Types that allow cron record each cron invocation. The history stores sanitized outcome codes, timestamps, internal IDs, and up to 16 attempts per job. It does not store queue payloads, mail text, OTPs, reset links, or raw errors. Account mail rows store the address the message is sent to in `label`. Email-change confirmation shows the new address. The notice to the previous inbox shows that old address. The code, mail body, and reset link stay out. Expire-tokens leaves `label` empty. Older rows recorded before that field have no address.

## Outcomes

Account mail handlers register with `MaySkip` and call `service.MarkJobMailOutcome` through the shared send helper to record provider acceptance. A successful HTTP response without that marker records a skip.

- **Queued** and **running** show the last observed handoff or execution.
- **Awaiting automatic retry** means the handler failed and the delivery count is below the type's configured retry limit.
- **Failed** means the handler reported an error on the last observed allowed attempt. For cron, it means that invocation failed.
- **Succeeded** means work completed. For mail it means the provider accepted the send, with no inbox delivery guarantee.
- **Skipped** covers deliberate no-ops and queued work cancelled by an existing task flow. **Enqueue failed** records an error returned by the queue API.

The recorded limit for `default` and `email` matches the five retries in `queue.yaml`. Keep the job type's `RetryLimit` in sync when changing the queue. The dashboard tracks deliveries that reach Govig. A queue failure before dispatch or a process termination can leave the last observed status queued or running. Use queue and application logs to investigate those cases. [App Engine task retry headers](https://docs.cloud.google.com/appengine/docs/standard/services/taskqueue/push/creating-handlers#reading_request_headers)

## Manual retry

Each job type can opt in by providing a `Retry` policy that builds a fresh payload from trusted state and rejects work that is no longer safe. A nil policy keeps retry unavailable. Only a failed job can be retried. One Datastore transaction links the original to its new queued job and records the requesting operator. An already-linked original cannot queue another retry, even if two operators act at once. If a retry fails during execution, inspect and retry that new job.

**Expired-token cleanup** is the first enabled type. It scans the current expiry window, so retry can continue a partially completed cleanup. **Account emails** keep their existing automatic retry behavior. For a fresh OTP, reset link, or verification email, use the existing account flow.

If the retry enqueue call errors, the child shows **Enqueue failed**. The original stays linked because an enqueue error can leave acceptance uncertain. If the task later arrives, its observed execution updates that child. Existing task delivery continues if history storage is temporarily unavailable. Records created before this feature are not backfilled.

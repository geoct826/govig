# Logging

Each log line is one JSON object. On App Engine the line goes through the App Engine log API, which leaves a JSON message as-is. Off App Engine, including `go test`, the same line is written to stderr. Cloud Logging reads the special fields below into the log entry and indexes the rest as `jsonPayload`. Log Explorer queries those keys. No log-based index has to be declared in `index.yaml`.

`service.Middleware` writes one `http.request` line after every request except CORS `OPTIONS`. That covers `/graphql`, task paths, and page routes the Go app serves. Files served from `app.yaml` do not pass through it. The line has `httpRequest` (method, URL, status, latency, size, user agent, client IP) plus `method`, `path`, `status`, `auth`, `clientIp`, `userId`, `sessionId`, `tranId`, and the trace fields. A `/graphql` line also has `operation` and, when the response has an `errors` array, `graphqlError` and `errorMessages`.

`severity` is `ERROR` when the status is 500 or higher, and `WARNING` when the status is 400 or higher, `auth` is `invalid`, or the GraphQL response has errors. Otherwise it is `INFO`.

`auth` is the credential on the request: `anonymous`, `user`, or `invalid`. `userId` is the account, including one the handler resolved during a failed sign-in. `NoteUser` and `NoteSession` record an id learned inside the handler so the request line carries it. A bearer user id is recorded in middleware.

`X-Cloud-Trace-Context` is copied to `traceId`. When `GOOGLE_CLOUD_PROJECT` or `GCLOUD_PROJECT` is set, `logging.googleapis.com/trace` is `projects/<project>/traces/<traceId>`, which is what Log Explorer uses to open the trace. The span is the header's decimal span as 16 hex digits. App Engine sets the project env and the trace header.

`logging.googleapis.com/labels` holds the low-cardinality tags: `component` (`govig`), `event`, and when present `auth`, `operation`, and `queue`. The same values are on the JSON body. `queue` is `X-AppEngine-QueueName`, so a task line is not mistaken for the caller's IP. The task request's IP is the queue's, not the user's.

`tranId` is the id for this request. The same value is on the request line and on lines written while the request runs.

## Writing a line

`service.Logger` writes `event` `app` at `INFO`. Use it for ordinary steps. `service.Event` sets the severity and a stable `event` name. Use it for a failure or a security signal. A failure that still returns success, such as a mail error after the handler has decided to answer 200, must use `Event` at `ERROR` with `event` `app.error`. The request line stays `INFO` in that case, and `app.error` is what a severity filter finds.

Client-visible GraphQL failures should use `service.Fail`, which logs that same `event` and returns `extensions.code` equal to it. See `docs/api-errors.md`.

Common events

| event | When |
| --- | --- |
| `auth.error` | Not a log event. GraphQL cover code from `FailOpaque` when the client must not see the real cause; the log line still uses the specific `auth.*` below |
| `auth.invalid` | Bearer missing its identity, or a handler called with no user |
| `auth.device_mint_limited` | New device registration exceeded the per-IP limit |
| `auth.otp_limited` | OTP request exceeded the per-email minute or per-device hour limit |
| `account.device_minted` | The API created a device record |
| `account.device_mint_override` | An admin set or cleared the device mint-limit override |
| `auth.device_unknown` | The device ID supplied for an OTP request has no device record |
| `auth.refresh` | A usable refresh cookie |
| `auth.refresh_invalid` | Refresh cookie rejected |
| `auth.refresh_missing` | Refresh or sign-out with no cookie |
| `auth.refresh_stale` | Refresh cookie older than the current session |
| `auth.session_invalid` | Session id is not a session key |
| `auth.password_incorrect` | Password check failed for a known account |
| `auth.email_not_found` | Sign-in address has no account |
| `auth.login_limited` | Sign-in or a profile password change blocked by the login limit |
| `auth.rate_limited` | Mail or invite blocked by the limit |
| `auth.forbidden` | Caller lacks the scope, or a task URL was called from outside the queue |
| `auth.token_rejected` | Register, invite, reset, or change link is missing, expired, used, or the wrong purpose. The token is not in the line |
| `auth.verification_locked` | Too many wrong secrets, so the link or a new mail is refused |
| `auth.unverified` | Password matched an unverified account, or a reset was attempted for one |
| `auth.invite_exists` | Invite for an address that already has a user. The request stays `accepted` and does not enqueue. The task writes 200 and sends nothing |
| `auth.invite_used` | Invite link for an address that already has a user |
| `auth.resend_skipped` | Resend task for an address that is not an unverified user. The task writes 200 and sends nothing |
| `auth.email_invalid` | Address failed normalization. Forgot-password still returns `accepted` |
| `auth.email_taken` | Email change found another person on the requested address, or the address claim is already held. The task writes 200 and sends nothing. Confirm returns `invalid token` and leaves that person |
| `account.enqueued` | An account flow, including OTP request, queued the mail task |
| `account.expired_cleaned` | Expire-tokens cron/task deleted expired sessions and/or email verification rows |
| `account.task_skipped` | A mail task stopped before a send and will not retry |
| `account.person_missing` | Signed-in user has no person row, or a mail task's person row is gone |
| `account.input_invalid` | Bad client input: empty name, reuse of the current password, email already on the person, scope create missing user id or model, model not in `feature.ScopeModels`, permission outside 0–3, or forget-password with neither email nor user id |
| `app.error` | A Go error from a handler or task |
| `app.invalid` | Rejected client input that is not an auth failure. A bad cursor on persons, pages, or jobs. A missing page, block, or job. A page or block that fails validation. A job id retry cannot use |
| `job.not_retryable` | Retry of a job whose type or status does not allow a manual retry |
| `analytics.secret` | The Measurement Protocol secret could not be read |
| `analytics.encode` | The Measurement Protocol body could not be encoded |
| `analytics.request` | The Measurement Protocol request could not be built |
| `analytics.send` | The Measurement Protocol request failed, or the collector returned status 300 or higher |
| `jwt.keys` | JWT keys failed to load at startup; `main` exits after this line |

`event` is a stable name, not a user id or a raw error. New security signals get a new `auth.*` name rather than a new sentence at `event` `app`.

## Left out of the line

Passwords, tokens, cookies, the `Authorization` header, reset and invite links, GraphQL variables, and the query text are not logged. The operation name is logged only when it is a GraphQL name. The request URL has no query string. Mail lines still name the address and the subject in `message`. Do not put a secret in an error string: that string is logged.

GraphQL error text is taken from the first 64KB of the response. A large payload can hide an error that starts past that.

## Log Explorer

```
jsonPayload.event="http.request"
jsonPayload.tranId="..."
jsonPayload.userId="..."
jsonPayload.clientIp="..."
jsonPayload.auth="invalid"
jsonPayload.event="auth.password_incorrect"
labels.operation="SessionLogin"
jsonPayload.queue="default"
severity>=WARNING
httpRequest.status>=500
jsonPayload.graphqlError=true
trace="projects/PROJECT/traces/TRACE_ID"
```

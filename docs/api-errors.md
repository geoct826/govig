# API errors

Client-facing GraphQL failures use a human `message` and a machine `extensions.code`. For most failures, the code is the same string as the structured log `event`. Opaque auth paths are the exception: the log keeps the specific `auth.*` event while GraphQL returns cover code `auth.error`.

```json
{
  "errors": [{
    "message": "action not allowed",
    "extensions": { "code": "auth.forbidden" }
  }]
}
```

The GraphQL gate (`service.GraphQLAuth`) and resolvers that return `service.Fail` / `service.FailOpaque` emit this shape. Plain `errors.New` still works but has no code until migrated.

## Where codes live

| Kind | Where | Examples |
| --- | --- | --- |
| Platform | `service` consts (`EventAuthInvalid`, …) and the `app.invalid` literal | `auth.invalid`, `auth.forbidden`, `auth.error`, `app.error`, `app.invalid` |
| Feature | consts in that feature package (`feature/account`, …) and the jobs literal `job.not_retryable` | `auth.password_incorrect`, `account.input_invalid`, `job.not_retryable`, … |

The full security/account event list remains `docs/logging.md`. Prefer `service.Fail` so log `event` and `extensions.code` stay one string. Use `FailOpaque` only when the client must not learn the real cause.

## Go

```go
return service.Fail(&c, "WARNING", service.EventAuthForbidden, "action not allowed")

// Login logs the real event and returns the auth.error code.
return service.FailOpaque(&c, "WARNING", EventPasswordIncorrect, "email/password not found")

// Feature-specific (visible cause):
const EventPasswordIncorrect = "auth.password_incorrect"
return service.Fail(&c, "WARNING", EventPasswordIncorrect, "password incorrect")
```

`Fail` calls `Event` with `event=code`, then returns `*service.APIError` so graphql-go fills `extensions.code`.

`FailOpaque` calls `Event` with the real log event and returns `extensions.code` = `auth.error` (`service.EventAuthError`). Login uses message `email/password not found`. Link/token failures (and register-verify wrong password) use message `invalid token` via `failInvalidToken`. OTP verification uses the same cover code with message `invalid code`. Opaque failures log the specific cause (`auth.email_not_found`, `auth.token_rejected`, `auth.password_incorrect`, `auth.verification_locked`, `auth.email_taken`, `auth.invite_used`, `auth.unverified`, …). Missing/invalid bearer still uses `Fail` with `auth.invalid` so the client can refresh.

Account resolvers and `requireUser` / `require` use `Fail` (or `FailOpaque` on those opaque paths). Prefer them over `Event` + `errors.New` for client-visible paths.

`app.invalid` is a visible warning for rejected input that is not an auth failure. Persons, pages, and jobs return it for a bad cursor. Pages also return it when a page or block is missing or fails validation. Jobs return it for a job id retry cannot use, including a missing job. A retry the job type or status does not allow returns `job.not_retryable`. The log event is the same string.

## Client

[`src/lib/graphql-error.ts`](../src/lib/graphql-error.ts): `requestError` shows `message`; `errorCode` reads `extensions.code`. Branch on code only when the UI must (e.g. redirect on `auth.invalid`). Do not branch login UX on codes under `auth.error` — the cover is intentional.

## Adding a code

1. Choose the log event string (document it in `docs/logging.md` if new).
2. Put a const in `service` (shared) or the feature package.
3. Return `service.Fail(&c, severity, code, message)` when the client may see that code; use `FailOpaque` when the GraphQL code must stay `auth.error`.
4. Do not add a parallel client-only enum beyond `auth.error`.

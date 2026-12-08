# Register task

`personRegister` enqueues `/tasks/register-email` on `email`. Shared mint / send / release: `docs/task-queue.md` (Mail task contract). Product branches (new / unverified / verified / live invite) are `docs/account-flow.md`.

## Request

Validates address, names, and password before enqueue. An `accepted` call hashes the password (bcrypt 12) first, including mail-limit skips, so timing stays even. Name prefix `register-{hash}-{time}`. Enqueue failure logged; response still `accepted`.

## Who receives mail

Driven by the person the task re-reads: unverified user → confirm (`/govig/account/verify`); validated user → already-exists note (no token); no user + live invite → fresh invite (`/govig/account/invite`). Otherwise 200 and no send.

## When used

`emailVerify` / `personRegisterRestart` delete register-row tasks then rows. `inviteAccept` does the same for invite rows (including reject-when-user-exists).

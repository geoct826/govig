# Forget password task

`passwordForget` enqueues `/tasks/forget-password-email` on `email`. Shared mint / send / release: `docs/task-queue.md` (Mail task contract).

## Request

By email: normalize; invalid still returns `accepted` and does not enqueue. By `userId`: self or person `PermAdmin`; missing person → `accepted`, no enqueue. Mail limit via `allowAccountMail`. Enqueue name `forgetPassword-{hash}-{time}`. Enqueue failure is logged; response stays `accepted`. No token in the mutation.

## Who receives mail

Person + user + validated only. Unverified accounts use resend, not this path. Before mint, re-read the person; if `Person.Email` no longer matches the payload, 200 and no mint (covers in-flight forget during email change).

## When used

`passwordReset` replaces the password, deletes every refresh session, opens one new session, then deletes `email`-queue tasks named on reset rows and those rows. Unverified accounts cannot finish through this link.

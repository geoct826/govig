# Resend task

`emailVerificationResend` enqueues `/tasks/resend-email` on `email`. Shared mint / send / release: `docs/task-queue.md` (Mail task contract).

## Request

Invalid address is an error (not enqueued). Mail-limit skip → `accepted`, no enqueue. Name `resend-{hash}-{time}`. Does not look up the person in the mutation.

## Who receives mail

Person + user + still unverified only. Already validated → 200, `auth.resend_skipped` (not the register already-exists note). Purpose `register`, link `/govig/account/verify`.

## When used

Same as register: `emailVerify` and `personRegisterRestart` clear register rows and their task names (including resend names).

# Email change task

`emailChange` enqueues `/tasks/email-change` on `email`. Confirm enqueues `/tasks/email-changed` (notice only). Shared mint / send / release for the change link: `docs/task-queue.md` (Mail task contract). Product surface: `docs/account-flow.md`.

## Request

Access token + caller’s password; another `userId` needs person `PermAdmin`. Payload: current `email`, requested `next`, `base`. Name `emailChange-{hash}-{time}` from the **current** address. Mail limit is on `next` + IP (not invite-user bucket). Free / taken / limit-skip all look like `accepted`.

## Who receives the link

Link goes to `next` (handler sets `pendingMail.email` from `next` every run). Requires validated person + user + different well-formed `next`. Another person already on `next` → 200, `auth.email_taken`. Purpose `change`, path `/govig/account/change`, 24h, `NextEmail` on the row.

## Confirm

`emailChangeLink` is a dead/live check only. `emailChangeVerify` takes the link and the **account owner’s** password. Success: `PersonSaveEmail` to `NextEmail`, enqueue notice to old inbox, delete change rows/tasks and open resets, wipe refresh sessions, open one new session. Notice enqueue failure is logged; address change and session still stand. Person id unchanged.

## Notice

`/tasks/email-changed` does not mint a token or take a rate-limit hit. Name `emailChanged-{hash}-{time}` from `old`. Sends `MailEmailChanged` to `old` when the person now has email `next`; otherwise 200 and no send.

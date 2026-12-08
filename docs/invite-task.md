# Invite task

`personInvite` enqueues `/tasks/invite-email` on `email`. Shared mint / send / release: `docs/task-queue.md` (Mail task contract).

## Request

Needs access token and person `PermWrite`. Invalid address is an error. Mail + inviter limits; existing user → `accepted`, `auth.invite_exists`, no enqueue. May create a person row with no name/password. Name `invite-{hash}-{time}`. Inviter never sees the token.

## Who receives mail

Person exists and no user yet. User appeared after enqueue → 200, `auth.invite_exists`. Purpose `invite`, link `/govig/account/invite`. Register against a live invite can mint another invite row (`MailInvitePending`); the first accepted send drops the other.

## When used

`inviteAccept` deletes invite-row tasks then rows (including reject-when-user-exists).

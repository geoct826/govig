# OTP task

This task runs on the API. The Expo product app calls `sessionCodeRequest`.

`sessionCodeRequest` enqueues `/tasks/otp-email` on `email`. Shared mint / send / release: `docs/task-queue.md` (Mail task contract), with a **6-digit code** instead of a link token. Product flow: `docs/account-flow.md`.

## Request

Requires a valid `X-Govig-Device-Id` (mint via `deviceRegister` first). Validates the address before enqueue. At most one OTP per email per minute (`otp-email`) and at most ten per device per hour (`otp-device` in `store/limits.go`); exceeding either OTP-specific limit returns a GraphQL warning (`auth.otp_limited`, “Too many code request. Please try again in a minute”) and does not enqueue. Over the shared mail-email / mail-ip hour buckets returns `accepted` and does not enqueue. `mail-ip` is a coarse backstop (50/hour) so shared buildings rely on device limits first. Creates an unverified person with empty names when the address is new. Task name `otp-{hash}-{time}`. Enqueue failure logged; response still `accepted`. `/govig/jobs` shows that address on the `otp-email` row and does not show the code.

If a well-formed device ID has no record, the API returns `auth.device_unknown` before charging OTP limits. Expo calls `deviceRegister` to replace the ID and retries the code request once.

## Who receives mail

The person for that address. The task mints a 6-digit OTP (`PurposeOTP`, 15 minutes), emails the code in the body (no deep link), then clears `PendingToken` and other OTP rows for that person.

## When used

`sessionCodeVerify` consumes the matching code in one transaction. It then cancels named tasks, clears the remaining OTP rows, and clears the `otp-email` minute rate counter for that address so a later sign-in is not blocked by the prior send. Wrong codes use the same attempt lock as other verification purposes.

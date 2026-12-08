# Account flow

As-built product flows for Account (high level). Patterns for new domains, auth gates, and tasks live in `docs/feature.md`, `docs/authorization.md`, and `docs/task-queue.md`.

Account is an **API** domain. The **Expo product app** and **Vite Govig admin** both call it. Customer account screens live in Expo when `EXPO_ACCOUNT=on`. Set `EXPO_ACCOUNT=off` to hide those Expo screens. Vite sign-in does not change. Vite hosts operator Accounts at `/govig/accounts` and password account overlays.

Vite sign-in is email + password. Expo sign-in and signup are email + one-time code (no password). Both clients share one Person / User list. Password hashes live in optional `Shibboleth`; Expo OTP accounts may have none and cannot use Vite `sessionLogin` until a password is set (for example `govig bootstrap-admin`). Person id is 16 random bytes (hex); user id is the same; it does not change when email changes. A session starts only after mailbox proof. Limits: `feature/account/store/limits.go` and `variables/limits.go`. Access grant cache: `docs/cache.md`. Config: `docs/config.md`. Schema wiring: `docs/feature.md`.

## App OTP (passwordless)

Expo persists a server-minted opaque device id (`deviceRegister`, header `X-Govig-Device-Id`). Minting is capped per client IP (`device-mint-ip`, default 20/hour). Admins with `device` PermAdmin can temporarily raise that limit at `/govig/device` (memcache override, 4-hour TTL). See `docs/cache.md`.

`sessionCodeRequest` is public by email and returns `accepted`. It requires a registered device id. Under the OTP minute limit (1/email), the OTP device hour limit (10/device), and the shared mail hour limits it ensures a person row exists (new addresses get an unverified person with empty names and no password) and enqueues `/tasks/otp-email`. The task mails a 6-digit code (`PurposeOTP`, 15 minutes). See `docs/otp-task.md`. Over either OTP-specific limit it returns warning `auth.otp_limited` (“Too many code request. Please try again in a minute”). Over the shared mail hour limits, or enqueue failure, the call still returns `accepted`.

`sessionCodeVerify` takes email and code. A wrong, expired, missing, or locked code returns `invalid code` and does not open a session. The API verifies and consumes the matching OTP in one Datastore transaction. Only the request that commits can proceed. After commit, it clears the remaining OTP rows and the `otp-email` minute rate counter. When the person is validated and has first and last name, it opens a session (creating a passwordless User if missing) and associates it with the request device when the device record can be updated. Otherwise it returns `needsName` and a short-lived `signupToken` (`PurposeSignup`, 30 minutes).

The Expo register screen calls public `signupTokenStatus` before showing the name form. A stale or missing token prompts the user to start sign-in again. A connection error offers a retry. Status checks are non-consuming and limited to 60 per client IP per hour. The signup proof and email stay in the account flow’s memory and do not appear in route URLs.

`personCodeComplete` takes that signup token plus first and last name. It marks the person validated, saves the names, provisions a User with no `Shibboleth` if needed, clears signup rows, and opens a session.

Expo screens: `/account/sign-in` (email) → `/account/code` → `/account/register` (name when `needsName`). `/account/profile` shows name/email and signed-in devices (`sessions` / `sessionRevoke`). Sign-out (nav or profile) calls `sessionDelete(refreshToken: …)` or `sessionRevoke(sessionId)` then clears local storage when the current session ends.

## Register (Vite password path)

`personRegister` is public. It takes email, first name, last name, and password, and returns only `accepted`. There is no username. A valid address under the mail limit enqueues `/tasks/register-email`. The task sends the mail. See `docs/register-task.md`.

- New address: save the person unverified and the password hash, delete a leftover invite, then enqueue. The task creates the register link.
- Unverified user: enqueue the register link and keep the stored password. If the hash is missing, save the password from this call. The previous register link stays valid until that send is accepted.
- Verified user: enqueue a note that an account already exists.
- Live invite and no user: enqueue a fresh invite link. Do not save a name, username, or password. The previous invite link stays valid until that send is accepted.

An invalid address, name, or password is returned as an error and is not enqueued. A call that returns `accepted` hashes the password at bcrypt cost 12 first. A new address stores that hash, and so does an unverified account whose hash is missing. A verified account, an unverified account that already has a hash, a live invite, and a mail-limit skip discard it. Over the mail limit, the call returns `accepted` and does not enqueue.

`emailVerification` takes the register token and returns whether that link can still be used. A missing, expired, used, or wrong token returns false. The check does not count a guess and does not delete the row.

`emailVerify` takes the register link and that same password. It marks the person verified, deletes queued tasks named on the register rows, deletes those rows, and opens a session. A wrong password counts as a bad secret and does not consume the link until the fifth failure.

`emailVerificationResend` returns `accepted` and enqueues `/tasks/resend-email`. The task sends a new register link when a user exists and the person is still unverified, including after the old link expired. An invalid address is returned as an error and is not enqueued. The previous register link stays valid until that send is accepted. See `docs/resend-task.md`.

`personRegisterRestart` takes the register token and returns `accepted` after it deletes that unfinished registration: the person, the user, the password hash, any refresh sessions, the queued register tasks, and the register rows. The address can register again. A missing, expired, used, or wrong token is `invalid token`. A token for an invite or a reset does not match. A verified person is left in place and the call returns `invalid token`. The check uses the same token open as `emailVerify`, so a wrong secret counts toward the register attempt lock.

`sessionLogin` takes email and password. Unknown address, wrong password, a missing password row, and an unverified account all return `email/password not found`. A correct password on an unverified account does not count as a failed guess and does not open a session. A live register link produces a mail to use the confirmation already in the inbox. An expired or missing link produces a mail that the confirmation expired. That sign-in does not replace the stored link.

## Invite

`personInvite` takes only an email. It requires an access token and person `PermWrite`, and returns only `accepted`. An existing user gets no mail and no second account. Otherwise it saves a person row when one is missing and enqueues `/tasks/invite-email`. The task sends or rotates an invite link. The previous invite link stays valid until that send is accepted. An invalid address is returned as an error and is not enqueued. The inviter never sees the token. See `docs/invite-task.md`.

`inviteAccept` takes the invite link, first name, last name, and password. It marks the address verified, deletes queued tasks named on the invite rows, deletes those rows, and opens a session.

## Password reset

`passwordForget` is public by email and returns `accepted`. It enqueues `/tasks/forget-password-email`. The task creates the reset token and sends the mail. The previous reset link stays valid until that send is accepted. An unverified address gets no mail. An invalid address returns `accepted` and is not enqueued. With `userId` instead of email, the caller must be that user or have person `PermAdmin`; the mail goes to that person’s stored address. See `docs/forget-password-task.md`.

`passwordReset` replaces the password, deletes every refresh session, and opens one new session. An unverified account cannot finish through this link. After the new password is saved, it deletes the queued tasks named on the reset rows, then deletes those rows. A task that has not written a row yet is left in the queue.

## Links

One `EmailVerification` row holds a hashed token (or hashed 6-digit OTP), person id, purpose (`register`, `invite`, `reset`, `change`, `otp`, or `signup`), expiry, and attempt count. Purposes do not cross (reset cannot register, etc.). Pending send fields and mint/release: `docs/task-queue.md`. A change row also holds `NextEmail`.

Mailed URLs are `/govig/account/verify#token=…`, `/govig/account/invite#token=…`, `/govig/account/reset#token=…`, and `/govig/account/change#token=…`. Old email links under `/account` still open the matching form. The fragment stays in the browser. OTP mail has no link; the body includes the code. Subjects and sentences are `feature/account/store/mailCopy.go`. Each message is HTML plus a plain-text alternative from `helper/templates`. The HTML uses the same subject and sentence, a button when there is a link, and the URL in text. A footer says the message is from Govig. Register and email change last 24 hours, invite 7 days, reset 30 minutes, OTP 15 minutes, signup proof 30 minutes. Five wrong secrets in 30 minutes lock that person and purpose. A new mail does not reset the count. An expired link or code is rejected and does not count as a guess. Email change checks the requester’s password on `emailChange`, then the account owner’s password on `emailChangeVerify`.

## Passwords and mail

Email is trimmed and lowercased before it is stored or looked up. A password must be at most 72 bytes and score at least 60 on the entropy check. Password hashes use bcrypt cost 12. A hash failure is returned and nothing is stored. There is no breach-list lookup. Session-cookie hashes stay at bcrypt cost 10 over SHA-256 of the session id (the raw id can exceed bcrypt’s 72-byte limit when the RFC3339 stamp has a time-zone offset).

The person id is the Datastore key. `Email` is a property, and Datastore does not make a property unique. Kind `EmailAddress` uses the normalized address as its key and stores the person id. `PersonSave` claims that key in the same transaction as a new person. A name update keeps the address already stored. `PersonSaveEmail` releases the previous key and claims the new one in the same transaction as the address change. A claim held by someone else fails the save, so the second writer does not keep a person row. `PersonDelete` releases the key in the same transaction. `PersonEmailCheck` reads the claim. A person saved before the claim existed is still found by the `Email` property until the next save writes the key. Two such rows can still share an address until one of them is saved.

Public address calls share a mail limit. Over the limit, or if the counter cannot be written, the call returns `accepted` and sends nothing. Login fails closed the same way. The client IP is `X-Appengine-User-IP`, or the host part of the connection’s remote address when that header is empty.

Root-field classes and scope helpers for new API surface are `docs/authorization.md`. Account’s person / session / scope levels are summarized there; this writeup covers the product flows.

## Sessions

Refresh cookie is HttpOnly, Secure, SameSite strict, path `/graphql`. Secure stays on for local `http://localhost` (browsers treat localhost as a secure context); do not clear that flag for dev. Session-opening mutations also return `refreshToken` (and `accessToken`) in the GraphQL body. Vite stores that refresh token in `sessionStorage` under `govig_refresh_token` and sends it on `sessionRefresh` and `sessionDelete`. The refresh cookie stays; the body token is the backup when the cookie is missing. Expo stores the same key in `localStorage` (SecureStore on native) and omits cookies. `sessionRefresh(refreshToken: String)` and `sessionDelete(refreshToken: String)` accept an optional refresh JWT; when set, it is used instead of the cookie. Access token is in the response body (carries session id; TTL in `variables/limits.go`). Ordinary requests verify the JWT, then the memcache access grant (`docs/cache.md`) — not Datastore. Sign-out of one device drops that session and its grant only. Memcache miss → `invalid token`; the client runs `sessionRefresh` (cookie and/or body token), stores the new access and refresh tokens, and retries. Parallel callers share one in-flight refresh so a rotated secret is not raced into a stale refresh that would `clearSession`. Empty refresh result → `clearSession`. Datastore error on refresh leaves the access token so the client can retry.

New sessions add a random suffix to the stored session ID so simultaneous sign-ins keep independent rows. Existing IDs still work. Refresh lasts from creation (not extended on rotate); session cap and access TTL are in `variables/limits.go`. Next sign-in drops the oldest when over the cap.

| Cookie | Row | Cookie after the check |
| --- | --- | --- |
| Current secret, session live | Kept | Rotated |
| Older secret, session still live | Kept | Cleared |
| Missing, expired, or secret mismatch | Deleted | Cleared |
| Datastore error | Kept | Kept (refresh fails; client may retry) |

`sessionDelete` signs out the session identified by the refresh credential. `sessionRevoke` uses bearer auth and checks that the requested session belongs to the caller. `sessionsDelete` clears every session for the caller, or for another user with session `PermAdmin`, and clears the cookie when the caller is the target.

`persons` needs person `PermRead` (email and `validated` included by design). Accounts admin UI: `/govig/accounts`. Levels and bootstrap: `docs/authorization.md`. Wiring: `docs/feature.md`.

`personUpdate` changes first and last name (self, or another `userId` with person `PermAdmin`). Email stays fixed. Person `PermWrite` is only for `personInvite`.

`passwordChange` (signed-in) takes current + new password and an optional wipe of other sessions; clears open password resets. Wrong current password counts toward the login limit.

## Contract

Account fields are `feature/account/schema.graphql`; platform `health` is `graphql/schema.graphql`. How slices wire and how the Vite client is generated: `docs/feature.md`. Hand-written result types are not the contract. `personCreate`, `sessionCreate`, and sign-out through `sessionRefresh` are not in the schema.

## Front end

The Expo product app is in `apps/mobile` (Expo Router + Tamagui). Those screens render when `EXPO_ACCOUNT=on`. `EXPO_ACCOUNT=off` sends `/account` and `/app` to Home and does not restore a product session. OTP routes open as a Stack modal: `/account/sign-in` → `sessionCodeRequest`; `/account/code` → `sessionCodeVerify`; `/account/register` → `personCodeComplete` when `needsName`. Access token stays in memory; refresh token is `expo-secure-store` on native and `localStorage` (`govig_refresh_token`) on web. `urql` `authExchange` calls `sessionRefresh(refreshToken: …)` and uses `replaceTokens` without notifying; `openSession` / `clearSession` bump a session generation for Person cache isolation. Fetch uses `credentials: "omit"` so Expo web does not send the Vite admin cookie. See `docs/product-app.md`.

Vite account screens are React components in `feature/account/forms/`. `feature/account/mount.tsx` registers the shell page and the dialog. `/govig/account` (`feature/account/page.tsx`) is feature documentation for registration, sign-in, invites, passwords, email changes, sessions, and Accounts admin (`nav: false`, so it stays off the public rail). Expo renders the published CMS `home` slug at `/`. See [Public docs](public-docs.md) and [Pages CMS](pages.md). `/govig/accounts` (`feature/account/admin/accounts-page.tsx`) is the Accounts admin directory (invite, edit, email, password reset, scopes by level). Register, sign in, forgot password, verify, resend confirmation, invite accept, reset, profile, change email, and change password open as dialogs over the page you were on. The address stays `/govig/account/register`, `/govig/account/login`, `/govig/account/forgot`, `/govig/account/verify`, `/govig/account/resend`, `/govig/account/invite`, `/govig/account/reset`, `/govig/account/profile`, `/govig/account/change-email`, `/govig/account/change-password`, or `/govig/account/change`. Direct links display the dialog over `/govig/account`. Dismissal returns to the remembered page or `/govig`. Escape and the backdrop also dismiss the dialog. See `docs/navigation.md`. In dev, Vite proxies `/graphql` to the API. A built app is served by `spaHandler`, which returns `dist/app/index.html` for these paths, so the fragment never reaches the server.

The Vite access token stays in a JavaScript variable in `src/lib/session.ts`. The refresh token stays in `sessionStorage` under `govig_refresh_token`. The `SessionRefresh` document lives in `src/operations.ts`. The client calls it with that refresh token, omits the bearer, and runs it when the access token is missing or expired. A successful refresh stores both new tokens and does not notify. A session-opening success stores both. A failed refresh waits 5 seconds before another attempt. Parallel callers share one in-flight refresh.

`feature/account/header.tsx` exports `Header`. When `person` resolves, it shows the first and last name and that link opens `/govig/account/profile`. A signed-out call returns null rather than an error, and the header shows Sign in and Register. A new session or a saved name asks for `person` again. Sign-out drops the name in this tab, and the sign-out channel drops it in other tabs of this browser.

| Path | Component | Call | What the screen does |
| --- | --- | --- | --- |
| `/govig/account` | `AccountPage` | | Product overview of the account flow: register, sign in, invite, password, email change, sessions, and mailed links. |
| `/govig/accounts` | `AccountsPage` | `persons`, plus invite/update/email/forget/scope by level | Sidebar Admin section. Person `PermRead` to open. Invite at Write. Edit opens the profile dialog when `userId` is set. Scope edits go through `/govig/account/edit-scope` from that dialog when the caller has scope `PermAdmin`. |
| `/govig/account/register` | `RegisterForm` | `personRegister` | Email, first name, last name, password, and confirm password. A mismatch is shown and not submitted. Success shows “Check your inbox.” Links to sign in and resend. |
| `/govig/account/login` | `SignInForm` | `sessionLogin` | Email and password. A failure stays `email/password not found`. Success opens the requested admin page or `/govig`. Links to register and forgot password. |
| `/govig/account/verify` | `VerifyForm` | `emailVerification`, then `emailVerify` or `personRegisterRestart` | A false check shows “This link is no longer valid.” and links to sign in and resend. A true check asks for the registration password. Confirming closes the dialog. Start over sends the same token, and a success opens `/govig/account/register`. |
| `/govig/account/invite` | `InviteAcceptForm` | `inviteAccept` | First name, last name, password. Token from the fragment. No username. |
| `/govig/account/resend` | `ResendForm` | `emailVerificationResend` | Email. Same accepted message as register. |
| `/govig/account/forgot` | `ForgotPasswordForm` | `passwordForget` | Email. After accepted, the field and button are replaced with “If you have a valid email on file, a reset link was sent to your email.” |
| `/govig/account/reset` | `ResetPasswordForm` | `passwordReset` | New password. Token from the fragment. Success says the password is updated and other devices are signed out. |
| `/govig/account/profile` | `ProfileForm` | `person`, then `personUpdate` | Own profile: email, links to `/govig/account/change-email` and `/govig/account/change-password`, name edit, sign out. From Accounts, Edit opens `/govig/account/profile#userId=…` for another person (name, change email, password reset, link to edit scopes by permission). |
| `/govig/account/change-password` | `ChangePasswordForm` | `person`, then `passwordChange` | Shown after `person` returns. No person shows Sign in. Current password, new password, confirmation, and a checkbox to log out existing sessions. |
| `/govig/account/change-email` | `ChangeEmailForm` | `person`, then `emailChange` | Own email, or `#userId=` from an admin profile edit. No person shows Sign in. New address plus the caller’s password. Accepted shows “Check your inbox.” |
| `/govig/account/edit-scope` | `EditScopeForm` | `scopeCreate` | Admin only, from profile `#userId=`. Set model and permission for that person. Needs the Accounts stash. |
| `/govig/account/change` | `ChangeForm` | `emailChangeLink`, then `emailChangeVerify` | Account password. A false check shows “This link is no longer valid.” Success opens a session and shows that the email is updated and other devices are signed out. Links to forgot password and profile. |
| Profile | `SignOutButton` | `sessionDelete(refreshToken)` | After a true result, `clearSession` drops this tab’s access token and `sessionStorage` refresh token, posts `sign-out` on `BroadcastChannel` `govig-sign-out` so other tabs clear theirs, and closes the dialog. |

`link-token.tsx` reads `#token=` on `/govig/account/verify`, `/govig/account/invite`, `/govig/account/reset`, and `/govig/account/change` when the module loads, keeps the value in memory, and removes the fragment from the address. A missing token shows “This link is missing a token.” and does not submit. On `/govig/account/verify` and `/govig/account/change`, a token the check rejects shows “This link is no longer valid.” Expired, used, and invalid tokens share that line.

Register and resend share `AcceptedNotice`. The copy does not change with the server outcome. Forgot password uses its own line after a send, and that line does not say whether the address exists. A GraphQL error is shown from the error message, so a bad sign-in stays `email/password not found`.

Sign-out calls `clearSession`, which posts `sign-out` on a `BroadcastChannel` named `govig-sign-out`. Other tabs in this browser drop their access token and `sessionStorage` refresh token, then re-query the header. That is a browser API, not a Govig call. Another device does not hear it; the server already dropped that session’s memcache grant, so its access token fails until refresh, and refresh fails without a live session. Password change with “log out existing sessions” does not broadcast; this tab stores the new access token and refresh token only.

`emailChange` needs an access token, the caller’s password, and the new address (another `userId` needs person `PermAdmin`). Wrong password counts on the caller’s login limit. Same address is `that is already your email`. Otherwise `accepted`; free, taken, and mail-limit skip look the same. Enqueue failure is logged and still `accepted`. Task: `docs/email-change-task.md`.

`emailChangeVerify` is public: change link plus the account owner’s password. Wrong password locks after five tries and does not consume the link. Success stores the new email (person id unchanged), notices the old inbox, drops change/account/reset rows and every refresh session, and opens one new session. Notice enqueue failure is logged; the address change and session still stand.

## Where the code lives

| Path | Role |
| --- | --- |
| `feature/account/schema.graphql` | Account schema slice both sides compile against |
| `graphql/schema.graphql` | Platform schema (`health` on `Query` and `Mutation`) |
| `feature/account/personMutation.go` | Register, invite, resend, forgot password, profile update, email change |
| `feature/account/sessionMutation.go` | Sign-in, verify, invite accept, reset, profile password change, email-change confirm, refresh, sign-out |
| `feature/account/otpMutation.go` | Expo OTP request, verify, and passwordless signup complete |
| `feature/account/signup_token_status.go` | Public signup-token status for the Expo name form |
| `feature/account/task/otp_email.go` | OTP mail task (`/tasks/otp-email`) |
| `feature/account/account.go` | Mail and login limits, accepted result, passwordless User provision |
| `feature/account/store/mailCopy.go` | Subjects and sentences for account mail |
| `feature/account/store/emailVerification.go` | Register, invite, reset, email-change, OTP, and signup tokens |
| `apps/mobile/src/lib/session.ts` | Expo access/refresh token store |
| `apps/mobile/src/lib/client.ts` | Expo `urql` client with body-token refresh |
| `apps/mobile/app/account/` | Expo OTP modal screens |
| `feature/account/store/shibboleth.go` | Password hashes |
| `feature/account/store/limits.go` | Login, mail, invite, verification, and password limits |
| `variables/limits.go` | Access-token TTL, refresh-session lifetime and cap, page size |
| `feature/account/mount.tsx` | Registers `/govig/account`, the account dialog, and the dialog paths |
| `feature/account/page.tsx` | Account shell page component |
| `feature/account/admin-page.tsx` | Registers Accounts admin at `/govig/accounts` |
| `feature/account/admin/` | Accounts admin UI and GraphQL documents |
| `feature/account/forms/` | Account dialogs, copy, and GraphQL documents |
| `src/operations.ts` | Platform documents, including `SessionRefresh` |
| `src/lib/client.ts` | GraphQL client. Calls `sessionRefresh(refreshToken)` when the access token is missing or expired, or when a request returns GraphQL `invalid token` while a bearer is present. A rejected refresh clears the session and broadcasts to other tabs. |
| `src/lib/session.ts` | In-memory access token, `sessionStorage` refresh token, and sign-out channel |

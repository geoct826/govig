package store

import "time"

// Login failures. A successful login clears the email counter.
var (
	LoginEmailAction = "login-email"
	LoginEmailLimit  = 5
	LoginEmailWindow = 15 * time.Minute

	LoginIPAction = "login-ip"
	LoginIPLimit  = 30
	LoginIPWindow = 15 * time.Minute
)

// Register, resend, forgot-password, invite, and email change share the email and IP buckets.
var (
	MailEmailAction = "mail-email"
	MailEmailLimit  = 3
	MailEmailWindow = time.Hour

	MailIPAction = "mail-ip"
	MailIPLimit  = 10
	MailIPWindow = time.Hour

	InviteUserAction = "invite-user"
	InviteUserLimit  = 20
	InviteUserWindow = time.Hour
)

// Wrong secrets for one person and one purpose. A new mail does not reset this.
var (
	VerificationAttemptAction = "verification-attempt"
	VerificationAttemptLimit  = 5
	VerificationAttemptWindow = 30 * time.Minute
)

// Password rules. bcrypt only uses the first 72 bytes.
var (
	PasswordMaxBytes   = 72
	PasswordMinEntropy = 60.0
	PasswordBcryptCost = 12
)

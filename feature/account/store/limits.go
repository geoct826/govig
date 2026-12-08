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
	MailIPLimit  = 50
	MailIPWindow = time.Hour

	InviteUserAction = "invite-user"
	InviteUserLimit  = 20
	InviteUserWindow = time.Hour
)

// Expo OTP request (sessionCodeRequest). At most one code per email per minute;
// the shared mail-email / mail-ip buckets still apply after this passes.
var (
	OTPEmailAction = "otp-email"
	OTPEmailLimit  = 1
	OTPEmailWindow = time.Minute

	OTPDeviceAction = "otp-device"
	OTPDeviceLimit  = 10
	OTPDeviceWindow = time.Hour
)

// New device mint (deviceRegister) per client IP. Override via memcache for
// building onboarding; see cache.GetDeviceMintLimitOverride.
var (
	DeviceMintIPAction     = "device-mint-ip"
	DeviceMintIPLimit      = 20
	DeviceMintIPWindow     = time.Hour
	DeviceMintOverrideMax  = 500
)

// Wrong secrets for one person and one purpose. A new mail does not reset this.
var (
	VerificationAttemptAction = "verification-attempt"
	VerificationAttemptLimit  = 5
	VerificationAttemptWindow = 30 * time.Minute
)

// Public signup-token status checks per client IP.
var (
	SignupTokenStatusIPAction = "signup-token-status-ip"
	SignupTokenStatusIPLimit  = 60
	SignupTokenStatusIPWindow = time.Hour
)

// Password rules. bcrypt only uses the first 72 bytes.
var (
	PasswordMaxBytes   = 72
	PasswordMinEntropy = 60.0
	PasswordBcryptCost = 12
)

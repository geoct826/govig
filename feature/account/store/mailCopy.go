package store

// AccountMail is the subject and sentence for one account-flow message.
// Path is empty when the message has no link.
type AccountMail struct {
	Subject string
	Intro   string
	Path    string
}

var (
	MailConfirm = AccountMail{
		Subject: "Confirm your email",
		Intro:   "Use this link to confirm your email and enter the password you set. It expires in 24 hours.",
		Path:    "/govig/account/verify",
	}
	MailInvite = AccountMail{
		Subject: "You're invited",
		Intro:   "Use this link to create your account. It expires in 7 days.",
		Path:    "/govig/account/invite",
	}
	MailInvitePending = AccountMail{
		Subject: "You're invited",
		Intro:   "This address already has an invite. Use this link to finish creating your account. It expires in 7 days.",
		Path:    "/govig/account/invite",
	}
	MailReset = AccountMail{
		Subject: "Reset your password",
		Intro:   "Use this link to choose a new password. It expires in 30 minutes.",
		Path:    "/govig/account/reset",
	}
	MailAccountExists = AccountMail{
		Subject: "You already have an account",
		Intro:   "An account for this email already exists. Sign in, or reset your password if you forgot it.",
	}
	MailConfirmWaiting = AccountMail{
		Subject: "Confirm your email",
		Intro:   "Sign-in is waiting on email confirmation. Open the confirmation message already in this inbox and enter the password you set.",
	}
	MailConfirmExpired = AccountMail{
		Subject: "Confirmation link expired",
		Intro:   "Your confirmation link has expired. Register again or request a new confirmation link, and enter the password you set.",
	}
	MailEmailChange = AccountMail{
		Subject: "Confirm your new email",
		Intro:   "Use this link to confirm this email for your account. Enter your current password. It expires in 24 hours.",
		Path:    "/govig/account/change",
	}
	MailOTP = AccountMail{
		Subject: "Your sign-in code",
		Intro:   "Enter this one-time code in the app. It expires in 15 minutes.",
	}
)

func MailOTPWithCode(code string) AccountMail {
	return AccountMail{
		Subject: MailOTP.Subject,
		Intro:   MailOTP.Intro + " Code: " + code + ".",
	}
}

func MailEmailChanged(next string) AccountMail {
	return AccountMail{
		Subject: "Your email was changed",
		Intro:   "The email for your account is now " + next + ". Sign in with that address.",
	}
}

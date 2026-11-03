const signIn = "Sign in"
const register = "Register"
const forgotPassword = "Forgot password"
const resendConfirmation = "Resend confirmation"
const profile = "Profile"
const changeEmail = "Change email"
const changePassword = "Change password"
const confirmEmail = "Confirm email"
const confirmEmailPending = "This page finishes registration."
const acceptInvite = "Accept invite"
const resetPassword = "Reset password"
const yourNameAndEmail = "Your name and email."

export const accountCopy = {
  dialog: "Account",
  close: "Close",
  signOut: "Sign out",
  email: "Email",
  password: "Password",
  newPassword: "New password",
  confirmPassword: "Confirm password",
  confirmNewPassword: "Confirm new password",
  passwordMismatch: "Those passwords do not match.",
  firstName: "First name",
  lastName: "Last name",
  missingToken: "This link is missing a token.",
  accepted: "Check your inbox.",
  contacting: "Contacting the API…",
  saved: "Saved.",
  checkingLink: "Checking this link.",
  linkInvalid: "This link is no longer valid.",
  signedIn: "Signed in.",
  passwordUpdated: "Your password is updated. Other devices are signed out.",
  passwordSaved: "Your password is updated.",
  signIn: {
    title: signIn,
    description: "Use the email and password for your account.",
    submit: signIn,
  },
  register: {
    title: register,
    description: "Create an account with your email.",
    submit: register,
  },
  forgot: {
    title: forgotPassword,
    description: "Ask for a reset link.",
    submit: "Send reset link",
    sent: "If you have a valid email on file, a reset link was sent to your email.",
  },
  resend: {
    title: resendConfirmation,
    description: "Ask for another registration link.",
    submit: "Resend",
  },
  verify: {
    title: confirmEmail,
    pending: confirmEmailPending,
    description: "Enter the password you chose when you registered.",
    submit: "Confirm",
    restartHint: "Forgot that password? Starting over deletes this unfinished registration.",
    restart: "Start over",
  },
  invite: {
    title: acceptInvite,
    missing: "This page creates your account from an invite.",
    description: "Choose the name and password for this account.",
    submit: "Create account",
  },
  reset: {
    title: resetPassword,
    missing: "This page sets a new password.",
    description: "Choose a new password.",
    submit: resetPassword,
  },
  profile: {
    title: profile,
    description: yourNameAndEmail,
    submit: "Save",
    link: profile,
    changeEmail,
    changePassword,
    editScope: "Edit scopes",
    sendPasswordReset: "Send password reset",
    resetAccepted: "Reset accepted.",
    adminMissing: "Open this person from Accounts.",
    accounts: "Accounts",
  },
  editScope: {
    title: "Edit scopes",
    submit: "Set scope",
    none: "No scopes",
  },
  changePassword: {
    title: changePassword,
    submit: "Update password",
    signedOut: "Sign in to change your password.",
    signOutSessions: "Log out all existing sessions",
  },
  changeEmail: {
    title: changeEmail,
    description: "Enter your password, then confirm the new address from that inbox.",
    submit: "Send",
    signedOut: "Sign in to change your email.",
  },
  change: {
    title: changeEmail,
    missing: "This page confirms a new email.",
    description: "Enter the account password to confirm this address.",
    submit: "Confirm email",
    password: "Current password",
    confirmed: "Your email is updated. Other devices are signed out.",
  },
  links: {
    signIn,
    register,
    forgotPassword,
    resendConfirmation,
  },
}

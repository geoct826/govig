import { useEffect, useRef, type ReactNode } from "react"

import { navigate, usePathname } from "@/lib/navigate"
import { isAdminPath, overlayReturnPath } from "@/lib/overlay-page"
import { clearAdminPerson } from "./admin-target"
import { accountCopy } from "./copy"
import { ChangeEmailForm } from "./change-email-form"
import { ChangeForm } from "./change-form"
import { ChangePasswordForm } from "./change-password-form"
import { EditScopeForm } from "./edit-scope-form"
import { ForgotPasswordForm } from "./forgot-password-form"
import { InviteAcceptForm } from "./invite-accept-form"
import { ProfileForm } from "./profile-form"
import { RegisterForm } from "./register-form"
import { ResendForm } from "./resend-form"
import { ResetPasswordForm } from "./reset-password-form"
import { SignInForm } from "./sign-in-form"
import { VerifyForm } from "./verify-form"

const forms: Record<string, (onClose: () => void) => ReactNode> = {
  "/govig/account/register": (onClose) => <RegisterForm onClose={onClose} />,
  "/govig/account/login": (onClose) => <SignInForm onClose={onClose} onSuccess={completeSignIn} />,
  "/govig/account/forgot": (onClose) => <ForgotPasswordForm onClose={onClose} />,
  "/govig/account/verify": (onClose) => <VerifyForm onClose={onClose} />,
  "/govig/account/resend": (onClose) => <ResendForm onClose={onClose} />,
  "/govig/account/invite": (onClose) => <InviteAcceptForm onClose={onClose} />,
  "/govig/account/reset": (onClose) => <ResetPasswordForm onClose={onClose} />,
  "/govig/account/profile": (onClose) => <ProfileForm onClose={onClose} />,
  "/govig/account/change-email": (onClose) => <ChangeEmailForm onClose={onClose} />,
  "/govig/account/change-password": (onClose) => <ChangePasswordForm onClose={onClose} />,
  "/govig/account/edit-scope": (onClose) => <EditScopeForm onClose={onClose} />,
  "/govig/account/change": (onClose) => <ChangeForm onClose={onClose} />,
}

export const accountFormPaths = Object.keys(forms)

function closeDialog() {
  clearAdminPerson()
  navigate(overlayReturnPath())
}

function completeSignIn() {
  clearAdminPerson()
  const path = overlayReturnPath()
  navigate(isAdminPath(path) ? path : "/govig", { replace: true })
}

function AccountDialog({ children }: { children: ReactNode }) {
  const ref = useRef<HTMLDialogElement>(null)

  useEffect(() => {
    const dialog = ref.current
    if (!dialog || dialog.open) return
    dialog.showModal()
    return () => {
      if (dialog.open) dialog.close()
    }
  }, [])

  return (
    <dialog
      ref={ref}
      aria-label={accountCopy.dialog}
      className="m-auto w-[calc(100%-2rem)] max-w-md border-0 bg-transparent p-0 backdrop:bg-foreground/45"
      onCancel={(event) => {
        event.preventDefault()
        closeDialog()
      }}
      onClick={(event) => {
        if (event.target === event.currentTarget) closeDialog()
      }}
    >
      {children}
    </dialog>
  )
}

export function AccountModal() {
  const pathname = usePathname()
  const form = forms[pathname]
  if (!form) return null
  return <AccountDialog>{form(closeDialog)}</AccountDialog>
}

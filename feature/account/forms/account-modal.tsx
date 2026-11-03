import { useEffect, useRef, type ReactNode } from "react"

import { navigate, usePathname } from "@/lib/navigate"
import { overlayReturnPath } from "@/lib/overlay-page"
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
  "/register": (onClose) => <RegisterForm onClose={onClose} />,
  "/sign-in": (onClose) => <SignInForm onClose={onClose} />,
  "/forgot": (onClose) => <ForgotPasswordForm onClose={onClose} />,
  "/verify": (onClose) => <VerifyForm onClose={onClose} />,
  "/resend": (onClose) => <ResendForm onClose={onClose} />,
  "/invite": (onClose) => <InviteAcceptForm onClose={onClose} />,
  "/reset": (onClose) => <ResetPasswordForm onClose={onClose} />,
  "/profile": (onClose) => <ProfileForm onClose={onClose} />,
  "/change-email": (onClose) => <ChangeEmailForm onClose={onClose} />,
  "/change-password": (onClose) => <ChangePasswordForm onClose={onClose} />,
  "/edit-scope": (onClose) => <EditScopeForm onClose={onClose} />,
  "/change": (onClose) => <ChangeForm onClose={onClose} />,
}

export const accountFormPaths = Object.keys(forms)

function closeDialog() {
  clearAdminPerson()
  navigate(overlayReturnPath())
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

import { useState } from "react"
import { useMutation, useQuery } from "urql"

import {
  AccountCard,
  AccountForm,
  AccountLinks,
  formValues,
} from "./account-form"
import { accountCopy } from "./copy"
import { PasswordField } from "./fields"
import { FormMessage } from "@/components/ui/form-message"
import { requestError } from "@/lib/graphql-error"
import { openAccessSession } from "@/lib/session"
import { passwordChange, personQuery } from "./operations"

export function ChangePasswordForm({ onClose }: { onClose?: () => void }) {
  const [person] = useQuery({ query: personQuery })
  const [result, change] = useMutation(passwordChange)
  const [mismatch, setMismatch] = useState(false)
  const [signedOutSessions, setSignedOutSessions] = useState(false)
  const saved = result.data !== undefined && result.error == null

  if (person.fetching) {
    return (
      <AccountCard title={accountCopy.changePassword.title} onClose={onClose}>
        <FormMessage tone="muted">{accountCopy.contacting}</FormMessage>
      </AccountCard>
    )
  }
  if (person.error) {
    return (
      <AccountCard title={accountCopy.changePassword.title} onClose={onClose}>
        <FormMessage tone="error">{requestError(person.error)}</FormMessage>
      </AccountCard>
    )
  }
  if (!person.data?.person) {
    return (
      <AccountCard
        title={accountCopy.changePassword.title}
        description={accountCopy.changePassword.signedOut}
        onClose={onClose}
      >
        <AccountLinks
          links={[{ href: "/govig/account/login", label: accountCopy.links.signIn }]}
        />
      </AccountCard>
    )
  }

  if (saved) {
    return (
      <AccountCard title={accountCopy.changePassword.title} onClose={onClose}>
        <FormMessage>
          {signedOutSessions
            ? accountCopy.passwordUpdated
            : accountCopy.passwordSaved}
        </FormMessage>
      </AccountCard>
    )
  }

  return (
    <AccountForm
      title={accountCopy.changePassword.title}
      error={
        mismatch
          ? accountCopy.passwordMismatch
          : requestError(result.error)
      }
      pending={result.fetching}
      submitLabel={accountCopy.changePassword.submit}
      onClose={onClose}
      onSubmit={(event) => {
        const value = formValues(event)
        if (value("password") !== value("confirm")) {
          setMismatch(true)
          return
        }
        setMismatch(false)
        const signOut = value("signOut") === "on"
        setSignedOutSessions(signOut)
        void change({
          input: {
            current: value("current"),
            password: value("password"),
            signOut,
          },
        }).then((res) => {
          if (signOut) {
            const session = res.data?.passwordChange
            openAccessSession(session?.accessToken, session?.refreshToken)
          }
        })
      }}
    >
      <PasswordField
        label={accountCopy.change.password}
        name="current"
        autoComplete="current-password"
      />
      <PasswordField
        label={accountCopy.newPassword}
        autoComplete="new-password"
      />
      <PasswordField
        label={accountCopy.confirmNewPassword}
        name="confirm"
        autoComplete="new-password"
      />
      <label className="flex items-center gap-2 text-sm">
        <input name="signOut" type="checkbox" />
        {accountCopy.changePassword.signOutSessions}
      </label>
    </AccountForm>
  )
}

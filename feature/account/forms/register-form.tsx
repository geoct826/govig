import { useState } from "react"
import { useMutation } from "urql"

import {
  AcceptedNotice,
  AccountForm,
  AccountLinks,
  formValues,
} from "./account-form"
import { accountCopy } from "./copy"
import {
  EmailField,
  NameFields,
  PasswordField,
} from "./fields"
import { requestError } from "@/lib/graphql-error"
import { personRegister } from "./operations"

export function RegisterForm({ onClose }: { onClose?: () => void }) {
  const [result, register] = useMutation(personRegister)
  const [mismatch, setMismatch] = useState(false)

  return (
    <AccountForm
      title={accountCopy.register.title}
      description={accountCopy.register.description}
      error={
        mismatch ? accountCopy.passwordMismatch : requestError(result.error)
      }
      pending={result.fetching}
      submitLabel={accountCopy.register.submit}
      onClose={onClose}
      onSubmit={(event) => {
        const value = formValues(event)
        if (value("password") !== value("confirm")) {
          setMismatch(true)
          return
        }
        setMismatch(false)
        void register({
          input: {
            email: value("email"),
            firstName: value("firstName"),
            lastName: value("lastName"),
            password: value("password"),
          },
        })
      }}
      footer={
        <AccountLinks
          links={[
            { href: "/govig/account/login", label: accountCopy.links.signIn },
            { href: "/govig/account/resend", label: accountCopy.links.resendConfirmation },
          ]}
        />
      }
    >
      <EmailField />
      <NameFields />
      <PasswordField autoComplete="new-password" />
      <PasswordField
        label={accountCopy.confirmPassword}
        name="confirm"
        autoComplete="new-password"
      />
      {result.data?.personRegister.accepted ? <AcceptedNotice /> : null}
    </AccountForm>
  )
}

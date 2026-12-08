import type { ReactNode } from "react"
import { useMutation, useQuery } from "urql"

import {
  AccountCard,
  AccountForm,
  AccountLinks,
  formValues,
} from "./account-form"
import { accountCopy } from "./copy"
import { PasswordField } from "./fields"
import { linkToken, MissingToken } from "./link-token"
import { Button } from "@/components/ui/button"
import { FormMessage } from "@/components/ui/form-message"
import { requestError } from "@/lib/graphql-error"
import { navigate } from "@/lib/navigate"
import { openAccessSession } from "@/lib/session"
import { emailVerification, emailVerify, personRegisterRestart } from "./operations"

function VerifyNotice({
  onClose,
  children,
}: {
  onClose?: () => void
  children: ReactNode
}) {
  return (
    <AccountCard
      title={accountCopy.verify.title}
      description={accountCopy.verify.pending}
      onClose={onClose}
    >
      {children}
    </AccountCard>
  )
}

export function VerifyForm({ onClose }: { onClose?: () => void }) {
  const [check] = useQuery({
    query: emailVerification,
    variables: { token: linkToken },
    pause: !linkToken,
  })
  const [result, verify] = useMutation(emailVerify)
  const [restart, startOver] = useMutation(personRegisterRestart)

  if (!linkToken) {
    return (
      <MissingToken
        title={accountCopy.verify.title}
        description={accountCopy.verify.pending}
        onClose={onClose}
      />
    )
  }

  if (check.data?.emailVerification === false) {
    return (
      <VerifyNotice onClose={onClose}>
        <FormMessage tone="error">{accountCopy.linkInvalid}</FormMessage>
        <AccountLinks
          links={[
            { href: "/govig/account/login", label: accountCopy.links.signIn },
            { href: "/govig/account/resend", label: accountCopy.links.resendConfirmation },
          ]}
        />
      </VerifyNotice>
    )
  }

  if (check.data?.emailVerification !== true) {
    return (
      <VerifyNotice onClose={onClose}>
        <FormMessage tone="muted">
          {requestError(check.error) || accountCopy.checkingLink}
        </FormMessage>
      </VerifyNotice>
    )
  }

  return (
    <AccountForm
      title={accountCopy.verify.title}
      description={accountCopy.verify.description}
      error={requestError(result.error) || requestError(restart.error)}
      pending={result.fetching || restart.fetching}
      submitLabel={accountCopy.verify.submit}
      onClose={onClose}
      footer={
        <div className="flex flex-col gap-2">
          <FormMessage tone="muted">{accountCopy.verify.restartHint}</FormMessage>
          <Button
            type="button"
            variant="outline"
            disabled={result.fetching || restart.fetching}
            onClick={() => {
              void startOver({ input: { token: linkToken } }).then((res) => {
                if (res.data?.personRegisterRestart.accepted) {
                  navigate("/govig/account/register")
                }
              })
            }}
          >
            {accountCopy.verify.restart}
          </Button>
        </div>
      }
      onSubmit={(event) => {
        const value = formValues(event)
        void verify({
          input: { token: linkToken, password: value("password") },
        }).then((res) => {
          const session = res.data?.emailVerify
          if (openAccessSession(session?.accessToken, session?.refreshToken)) {
            onClose?.()
          }
        })
      }}
    >
      <PasswordField autoComplete="current-password" />
    </AccountForm>
  )
}

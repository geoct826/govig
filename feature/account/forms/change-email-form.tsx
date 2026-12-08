import { useState } from "react"
import { useMutation, useQuery } from "urql"

import {
  AcceptedNotice,
  AccountCard,
  AccountForm,
  AccountLinks,
  formValues,
} from "./account-form"
import { captureAdminUserId, peekAdminPerson } from "./admin-target"
import { accountCopy } from "./copy"
import { EmailField, PasswordField } from "./fields"
import { FormMessage } from "@/components/ui/form-message"
import { requestError } from "@/lib/graphql-error"
import { emailChange, personQuery } from "./operations"

export function ChangeEmailForm({ onClose }: { onClose?: () => void }) {
  const adminUserId = useState(() =>
    captureAdminUserId(window.location.pathname)
  )[0]
  const adminTarget = adminUserId ? peekAdminPerson() : null
  const [person] = useQuery({
    query: personQuery,
    pause: Boolean(adminUserId),
  })
  const [result, change] = useMutation(emailChange)

  if (adminUserId) {
    if (!adminTarget || adminTarget.userId !== adminUserId) {
      return (
        <AccountCard
          title={accountCopy.changeEmail.title}
          onClose={onClose}
        >
          <FormMessage tone="error">
            {accountCopy.profile.adminMissing}
          </FormMessage>
          <AccountLinks
            links={[{ href: "/govig/accounts", label: accountCopy.profile.accounts }]}
          />
        </AccountCard>
      )
    }
    return (
      <AccountForm
        title={accountCopy.changeEmail.title}
        description={adminTarget.email}
        error={requestError(result.error)}
        pending={result.fetching}
        submitLabel={accountCopy.changeEmail.submit}
        onClose={onClose}
        onSubmit={(event) => {
          const value = formValues(event)
          void change({
            input: {
              email: value("email"),
              password: value("password"),
              userId: adminUserId,
            },
          })
        }}
      >
        <EmailField />
        <PasswordField
          label={accountCopy.change.password}
          autoComplete="current-password"
        />
        {result.data?.emailChange.accepted ? <AcceptedNotice /> : null}
      </AccountForm>
    )
  }

  if (person.fetching) {
    return (
      <AccountCard
        title={accountCopy.changeEmail.title}
        description={accountCopy.changeEmail.description}
        onClose={onClose}
      >
        <FormMessage tone="muted">{accountCopy.contacting}</FormMessage>
      </AccountCard>
    )
  }
  if (person.error) {
    return (
      <AccountCard
        title={accountCopy.changeEmail.title}
        description={accountCopy.changeEmail.description}
        onClose={onClose}
      >
        <FormMessage tone="error">{requestError(person.error)}</FormMessage>
      </AccountCard>
    )
  }
  if (!person.data?.person) {
    return (
      <AccountCard
        title={accountCopy.changeEmail.title}
        description={accountCopy.changeEmail.signedOut}
        onClose={onClose}
      >
        <AccountLinks
          links={[{ href: "/govig/account/login", label: accountCopy.links.signIn }]}
        />
      </AccountCard>
    )
  }

  return (
    <AccountForm
      title={accountCopy.changeEmail.title}
      description={accountCopy.changeEmail.description}
      error={requestError(result.error)}
      pending={result.fetching}
      submitLabel={accountCopy.changeEmail.submit}
      onClose={onClose}
      onSubmit={(event) => {
        const value = formValues(event)
        void change({
          input: { email: value("email"), password: value("password") },
        })
      }}
    >
      <EmailField />
      <PasswordField
        label={accountCopy.change.password}
        autoComplete="current-password"
      />
      {result.data?.emailChange.accepted ? <AcceptedNotice /> : null}
    </AccountForm>
  )
}

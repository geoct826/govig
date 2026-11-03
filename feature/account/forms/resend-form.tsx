import { useMutation } from "urql"

import {
  AcceptedNotice,
  AccountForm,
  formValues,
} from "./account-form"
import { accountCopy } from "./copy"
import { EmailField } from "./fields"
import { requestError } from "@/lib/graphql-error"
import { emailVerificationResend } from "./operations"

export function ResendForm({ onClose }: { onClose?: () => void }) {
  const [result, resend] = useMutation(emailVerificationResend)

  return (
    <AccountForm
      title={accountCopy.resend.title}
      description={accountCopy.resend.description}
      error={requestError(result.error)}
      pending={result.fetching}
      submitLabel={accountCopy.resend.submit}
      onClose={onClose}
      onSubmit={(event) => {
        const value = formValues(event)
        void resend({ input: { email: value("email") } })
      }}
    >
      <EmailField />
      {result.data?.emailVerificationResend.accepted ? (
        <AcceptedNotice />
      ) : null}
    </AccountForm>
  )
}

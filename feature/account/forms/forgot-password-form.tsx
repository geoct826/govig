import { useMutation } from "urql"

import {
  AccountCard,
  AccountForm,
  formValues,
} from "./account-form"
import { accountCopy } from "./copy"
import { EmailField } from "./fields"
import { requestError } from "@/lib/graphql-error"
import { passwordForget } from "./operations"

export function ForgotPasswordForm({ onClose }: { onClose?: () => void }) {
  const [result, forget] = useMutation(passwordForget)

  if (result.data?.passwordForget.accepted) {
    return (
      <AccountCard
        title={accountCopy.forgot.title}
        description={accountCopy.forgot.sent}
        onClose={onClose}
      />
    )
  }

  return (
    <AccountForm
      title={accountCopy.forgot.title}
      description={accountCopy.forgot.description}
      error={requestError(result.error)}
      pending={result.fetching}
      submitLabel={accountCopy.forgot.submit}
      onClose={onClose}
      onSubmit={(event) => {
        const value = formValues(event)
        void forget({ input: { email: value("email") } })
      }}
    >
      <EmailField />
    </AccountForm>
  )
}

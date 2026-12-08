import { useMutation } from "urql"

import { accountCopy } from "./copy"
import { Button } from "@/components/ui/button"
import { FormMessage } from "@/components/ui/form-message"
import { requestError } from "@/lib/graphql-error"
import { clearSession, getRefreshToken } from "@/lib/session"
import { sessionDelete } from "./operations"

export function SignOutButton({ onClose }: { onClose?: () => void }) {
  const [result, signOut] = useMutation(sessionDelete)
  const error = requestError(result.error)

  return (
    <div className="flex flex-col gap-2">
      <Button
        type="button"
        variant="outline"
        disabled={result.fetching}
        onClick={() => {
          void signOut({ refreshToken: getRefreshToken() }).then((res) => {
            if (res.error || res.data?.sessionDelete !== true) return
            // Drops this tab's token and posts govig-sign-out for other tabs.
            clearSession()
            onClose?.()
          })
        }}
      >
        {accountCopy.signOut}
      </Button>
      {error ? <FormMessage tone="error">{error}</FormMessage> : null}
    </div>
  )
}

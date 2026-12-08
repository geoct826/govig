import { AccountCard } from "./account-form"
import { accountCopy } from "./copy"
import { FormMessage } from "@/components/ui/form-message"

const linkPaths = new Set(["/govig/account/verify", "/govig/account/invite", "/govig/account/reset", "/govig/account/change"])

function captureLinkToken() {
  if (!linkPaths.has(window.location.pathname)) {
    return ""
  }
  const params = new URLSearchParams(window.location.hash.replace(/^#/, ""))
  const token = params.get("token") ?? ""
  if (window.location.hash) {
    window.history.replaceState(null, "", window.location.pathname + window.location.search)
  }
  return token
}

export const linkToken = captureLinkToken()

export function MissingToken({
  title,
  description,
  onClose,
}: {
  title: string
  description: string
  onClose?: () => void
}) {
  return (
    <AccountCard title={title} description={description} onClose={onClose}>
      <FormMessage tone="error">{accountCopy.missingToken}</FormMessage>
    </AccountCard>
  )
}

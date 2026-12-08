import {
  Redirect,
  Slot,
  useFocusEffect,
  useSegments,
  useUnstableGlobalHref,
  type Href,
} from "expo-router"
import { useCallback } from "react"
import { Paragraph, Spinner, YStack } from "tamagui"

import { accountEnabled } from "@/lib/account-enabled"
import { openProtectedSignIn } from "@/lib/account-nav"
import { useProductSession } from "@/lib/product-session"
import { AccountAction } from "@/ui/account-panel"

export default function SignedInLayout() {
  if (!accountEnabled()) return <Redirect href="/" />
  return <SignedInGate />
}

function SignedInGate() {
  const { status, generation, restore } = useProductSession()
  const href = useUnstableGlobalHref()
  const isProductRoute = useSegments()[0] === "(signed-in)"

  useFocusEffect(
    useCallback(() => {
      if (status === "signed-out" && isProductRoute)
        openProtectedSignIn(href as Href)
    }, [href, isProductRoute, status])
  )

  if (status === "signed-in") return <Slot key={generation} />

  return (
    <YStack
      flex={1}
      alignItems="center"
      justifyContent="center"
      padding={20}
      gap={12}
      backgroundColor="#fff"
    >
      {status === "unavailable" ? (
        <>
          <Paragraph role="alert" color="#16183b">
            Could not reconnect to your account.
          </Paragraph>
          <AccountAction onPress={() => void restore()}>
            Try again
          </AccountAction>
        </>
      ) : (
        <Spinner
          color="#4635b5"
          aria-label={
            status === "signing-out" ? "Signing out" : "Checking session"
          }
        />
      )}
    </YStack>
  )
}

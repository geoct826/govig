import { Redirect } from "expo-router"
import { Spinner } from "tamagui"

import { useProductSession } from "@/lib/product-session"
import { AccountAction, AccountPanel } from "@/ui/account-panel"
import { ProductProfile } from "@/ui/product-profile"

export default function ProfileScreen() {
  const { status, generation, restore } = useProductSession()
  if (status === "signed-out") return <Redirect href="/account/sign-in" />

  return (
    <AccountPanel
      title="Profile"
      description={
        status === "unavailable"
          ? "Could not reconnect to your account."
          : undefined
      }
    >
      {status === "signed-in" ? (
        <ProductProfile key={generation} />
      ) : status === "unavailable" ? (
        <AccountAction onPress={() => void restore()}>Try again</AccountAction>
      ) : (
        <Spinner
          color="#4635b5"
          aria-label={
            status === "signing-out" ? "Signing out" : "Checking session"
          }
        />
      )}
    </AccountPanel>
  )
}

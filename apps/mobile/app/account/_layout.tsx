import { Redirect, Stack, useFocusEffect } from "expo-router"
import { useCallback, useState } from "react"

import { accountEnabled } from "@/lib/account-enabled"
import { AccountFlow } from "@/lib/account-flow"
import { resetAccountNavigation } from "@/lib/account-nav"

export default function AccountLayout() {
  if (!accountEnabled()) return <Redirect href="/" />
  return <AccountScreens />
}

function AccountScreens() {
  const [email, setEmail] = useState("")
  const [signupToken, setSignupToken] = useState("")
  useFocusEffect(useCallback(() => resetAccountNavigation, []))

  return (
    <AccountFlow.Provider
      value={{ email, setEmail, signupToken, setSignupToken }}
    >
      <Stack screenOptions={{ headerShown: false }} />
    </AccountFlow.Provider>
  )
}

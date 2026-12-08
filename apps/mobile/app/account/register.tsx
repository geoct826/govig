import { router, useNavigation } from "expo-router"
import { useEffect, useRef, useState } from "react"
import { Platform } from "react-native"
import { Spinner } from "tamagui"
import { useMutation, useQuery } from "urql"

import { useAccountFlow } from "@/lib/account-flow"
import { finishAccountSignIn } from "@/lib/account-nav"
import { openSession } from "@/lib/session"
import {
  personCodeCompleteMutation,
  signupTokenStatusQuery,
} from "@/operations"
import {
  AccountAction,
  AccountError,
  AccountField,
  AccountLink,
  AccountPanel,
} from "@/ui/account-panel"

const nameMaxLength = 100

export default function RegisterScreen() {
  const navigation = useNavigation()
  const { signupToken, setSignupToken } = useAccountFlow()
  const [firstName, setFirstName] = useState("")
  const [lastName, setLastName] = useState("")
  const [error, setError] = useState("")
  const [expired, setExpired] = useState(false)
  const [state, complete] = useMutation(personCodeCompleteMutation)
  const submitting = useRef(false)
  const [status, checkStatus] = useQuery({
    query: signupTokenStatusQuery,
    variables: { token: signupToken },
    pause: !signupToken || expired,
    requestPolicy: "network-only",
  })
  const row = status.data?.signupTokenStatus

  useEffect(() => {
    if (expired || !row?.valid || !row.expiresAt) return
    const end = Date.parse(row.expiresAt)
    if (!Number.isFinite(end)) return
    const timer = setTimeout(
      () => setExpired(true),
      Math.max(0, end - Date.now())
    )
    return () => clearTimeout(timer)
  }, [expired, row])

  useEffect(() => {
    if (Platform.OS !== "web" || !signupToken || expired) return
    const refresh = () => {
      if (document.visibilityState === "visible")
        checkStatus({ requestPolicy: "network-only" })
    }
    window.addEventListener("focus", refresh)
    document.addEventListener("visibilitychange", refresh)
    return () => {
      window.removeEventListener("focus", refresh)
      document.removeEventListener("visibilitychange", refresh)
    }
  }, [signupToken, expired, checkStatus])

  function startOver() {
    setSignupToken("")
    router.dismissTo("/account/sign-in")
  }

  async function onSubmit() {
    const first = firstName.trim()
    const last = lastName.trim()
    if (submitting.current || !first || !last || expired || !row?.valid) return
    submitting.current = true
    try {
      setError("")
      const result = await complete({
        input: { signupToken, firstName: first, lastName: last },
      })
      if (!navigation.isFocused()) return
      const session = result.data?.personCodeComplete
      const message = result.error?.graphQLErrors[0]?.message || ""
      if (message === "invalid token") {
        setExpired(true)
        submitting.current = false
        return
      }
      if (result.error || !session?.accessToken || !session.refreshToken) {
        setError(message || "Could not finish signing up. Try again.")
        submitting.current = false
        return
      }
      await openSession(session.accessToken, session.refreshToken)
      if (navigation.isFocused()) finishAccountSignIn()
      // Stay locked after success.
    } catch {
      submitting.current = false
    }
  }

  if (!signupToken || expired || (row && !row.valid)) {
    return (
      <AccountPanel
        title="Start sign-in again"
        description="Request a new code to continue setting up your account."
      >
        <AccountAction onPress={startOver}>Sign in again</AccountAction>
      </AccountPanel>
    )
  }

  if (status.error) {
    return (
      <AccountPanel
        title="Couldn’t check your code"
        description="Retry the check to continue setting up your account."
      >
        <AccountAction
          disabled={status.fetching}
          onPress={() => checkStatus({ requestPolicy: "network-only" })}
        >
          Try again
        </AccountAction>
        <AccountLink onPress={startOver}>Start over</AccountLink>
      </AccountPanel>
    )
  }

  if (!row) {
    return (
      <AccountPanel title="Checking your code">
        <Spinner color="#4635b5" />
      </AccountPanel>
    )
  }

  return (
    <AccountPanel
      title="Finish signing up"
      description="Add your name to complete your Govig account."
    >
      <AccountField
        id="first-name"
        label="First name"
        autoCapitalize="words"
        autoComplete="given-name"
        maxLength={nameMaxLength}
        value={firstName}
        onChangeText={setFirstName}
        readOnly={state.fetching}
      />
      <AccountField
        id="last-name"
        label="Last name"
        autoCapitalize="words"
        autoComplete="family-name"
        maxLength={nameMaxLength}
        value={lastName}
        onChangeText={setLastName}
        readOnly={state.fetching}
        returnKeyType="done"
        onSubmitEditing={() => void onSubmit()}
      />
      <AccountError>{error}</AccountError>
      <AccountAction
        disabled={state.fetching || !firstName.trim() || !lastName.trim()}
        onPress={() => void onSubmit()}
      >
        {state.fetching ? "Saving…" : "Create account"}
      </AccountAction>
      <AccountLink onPress={startOver}>Start over</AccountLink>
    </AccountPanel>
  )
}

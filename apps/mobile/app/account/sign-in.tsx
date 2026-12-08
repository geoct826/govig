import { router, useFocusEffect, useNavigation } from "expo-router"
import { useCallback, useRef, useState } from "react"
import { useMutation } from "urql"

import { useAccountFlow } from "@/lib/account-flow"
import { isOtpRateLimitedError, otpRequestErrorMessage } from "@/lib/otp-code"
import { sessionCodeRequestMutation } from "@/operations"
import {
  AccountAction,
  AccountError,
  AccountField,
  AccountLink,
  AccountPanel,
} from "@/ui/account-panel"

export default function SignInScreen() {
  const navigation = useNavigation()
  const { email, setEmail, setSignupToken } = useAccountFlow()
  const [error, setError] = useState("")
  const [busy, setBusy] = useState(false)
  const [state, requestCode] = useMutation(sessionCodeRequestMutation)
  const submitting = useRef(false)
  const emailRef = useRef(email)
  const resumeEmail = useRef(email)
  // Pushed from the code screen ("Change email") — allow cancel back.
  const changingEmail = (navigation.getState()?.index ?? 0) > 0
  const [baselineEmail, setBaselineEmail] = useState("")
  const emailUnchanged =
    changingEmail &&
    email.trim().toLowerCase() === baselineEmail.trim().toLowerCase()
  const sendDisabled = busy || state.fetching || emailUnchanged

  useFocusEffect(
    useCallback(() => {
      const current = emailRef.current
      resumeEmail.current = current
      setBaselineEmail(current)
      submitting.current = false
      setBusy(false)
      setError("")
    }, [])
  )

  function changeEmail(value: string) {
    emailRef.current = value
    setEmail(value)
  }

  function continueToCode(trimmed: string) {
    changeEmail(trimmed)
    setSignupToken("")
    if (changingEmail) {
      router.dismissTo("/account/code")
      return
    }
    router.push("/account/code")
  }

  function onCancel() {
    changeEmail(resumeEmail.current)
    setError("")
    router.back()
  }

  async function onSubmit() {
    if (submitting.current || emailUnchanged) return
    const trimmed = email.trim()
    if (!trimmed) {
      setError("Enter your email address.")
      return
    }
    submitting.current = true
    setBusy(true)
    setError("")
    try {
      const result = await requestCode({ input: { email: trimmed } })
      if (!navigation.isFocused()) return
      // Rate-limited means a code was just sent for this address — continue
      // on the verify screen instead of showing an error here.
      if (isOtpRateLimitedError(result.error)) {
        continueToCode(trimmed)
        return
      }
      if (result.error || !result.data?.sessionCodeRequest?.accepted) {
        setError(otpRequestErrorMessage(result.error))
        submitting.current = false
        setBusy(false)
        return
      }
      continueToCode(trimmed)
      // Stay locked after success so Enter / double-tap cannot enqueue again
      // while this screen is still mounted under the modal stack.
    } catch {
      submitting.current = false
      setBusy(false)
    }
  }

  return (
    <AccountPanel
      title={changingEmail ? "Change email" : "Sign in"}
      description={
        changingEmail
          ? "Enter a different email to get a new one-time code, or cancel to return to verification."
          : "Enter your email address to get a one-time code. The same code flow creates an account if you’re new."
      }
    >
      <AccountField
        id="email"
        label="Email address"
        autoCapitalize="none"
        autoCorrect={false}
        keyboardType="email-address"
        autoComplete="email"
        value={email}
        onChangeText={changeEmail}
        readOnly={busy || state.fetching}
        returnKeyType="go"
        onSubmitEditing={() => void onSubmit()}
      />
      <AccountError>{error}</AccountError>
      <AccountAction disabled={sendDisabled} onPress={() => void onSubmit()}>
        {busy || state.fetching ? "Requesting…" : "Send code"}
      </AccountAction>
      {changingEmail ? (
        <AccountLink disabled={busy || state.fetching} onPress={onCancel}>
          Back to code
        </AccountLink>
      ) : null}
    </AccountPanel>
  )
}

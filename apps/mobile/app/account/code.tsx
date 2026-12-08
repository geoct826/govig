import { Redirect, router, useNavigation } from "expo-router"
import { useEffect, useRef, useState } from "react"
import { Paragraph, XStack } from "tamagui"
import { useMutation } from "urql"

import { useAccountFlow } from "@/lib/account-flow"
import { finishAccountSignIn } from "@/lib/account-nav"
import {
  OTP_RESEND_COOLDOWN_MS,
  isOtpRateLimitedError,
  otpRequestErrorMessage,
  resendWaitSeconds,
  sanitizeOtpCodeInput,
} from "@/lib/otp-code"
import { openSession } from "@/lib/session"
import {
  sessionCodeRequestMutation,
  sessionCodeVerifyMutation,
} from "@/operations"
import {
  AccountAction,
  AccountError,
  AccountField,
  AccountLink,
  AccountPanel,
} from "@/ui/account-panel"

export default function CodeScreen() {
  const { email } = useAccountFlow()
  if (!email) return <Redirect href="/account/sign-in" />
  return <CodeForm key={email} email={email} />
}

function CodeForm({ email }: { email: string }) {
  const navigation = useNavigation()
  const { setSignupToken } = useAccountFlow()
  const [code, setCode] = useState("")
  const [error, setError] = useState("")
  const [notice, setNotice] = useState("")
  const [verifyLocked, setVerifyLocked] = useState(false)
  // Sign-in just requested a code; match the backend 1/minute OTP limit.
  const [resendReadyAt, setResendReadyAt] = useState(
    () => Date.now() + OTP_RESEND_COOLDOWN_MS
  )
  const [waitSec, setWaitSec] = useState(
    Math.ceil(OTP_RESEND_COOLDOWN_MS / 1000)
  )
  const [verifyState, verify] = useMutation(sessionCodeVerifyMutation)
  const [resendState, resend] = useMutation(sessionCodeRequestMutation)
  const verifying = useRef(false)
  const resending = useRef(false)
  const verifyBusy = verifyLocked || verifyState.fetching
  const resendBusy = resendState.fetching
  const resendCooling = waitSec > 0

  useEffect(() => {
    function tick() {
      setWaitSec(resendWaitSeconds(resendReadyAt))
    }
    tick()
    if (resendWaitSeconds(resendReadyAt) <= 0) return
    const id = setInterval(tick, 250)
    return () => clearInterval(id)
  }, [resendReadyAt])

  async function onSubmit() {
    if (verifying.current) return
    if (code.length !== 6) {
      setError("Enter the six-digit code.")
      return
    }
    verifying.current = true
    setVerifyLocked(true)
    setError("")
    setNotice("")
    try {
      const result = await verify({ input: { email, code } })
      if (!navigation.isFocused()) return
      const detail = result.data?.sessionCodeVerify
      if (result.error || !detail) {
        setError(
          result.error?.graphQLErrors[0]?.message === "invalid code"
            ? "That code is invalid or has expired."
            : "Could not verify the code. Try again."
        )
        verifying.current = false
        setVerifyLocked(false)
        return
      }
      if (detail.needsName && detail.signupToken) {
        setSignupToken(detail.signupToken)
        router.replace("/account/register")
        return
      }
      const session = detail.session
      if (!session?.accessToken || !session.refreshToken) {
        setError("Could not sign in. Try again.")
        verifying.current = false
        setVerifyLocked(false)
        return
      }
      await openSession(session.accessToken, session.refreshToken)
      if (navigation.isFocused()) finishAccountSignIn()
      // Stay locked after success so a second tap cannot re-verify.
    } catch {
      verifying.current = false
      setVerifyLocked(false)
    }
  }

  async function onResend() {
    if (
      resending.current ||
      verifyBusy ||
      resendWaitSeconds(resendReadyAt) > 0
    ) {
      return
    }
    resending.current = true
    setError("")
    setNotice("")
    try {
      const result = await resend({ input: { email } })
      if (!navigation.isFocused()) return
      if (result.error || !result.data?.sessionCodeRequest?.accepted) {
        setError(
          otpRequestErrorMessage(
            result.error,
            "Could not request another code. Try again."
          )
        )
        if (isOtpRateLimitedError(result.error)) {
          setResendReadyAt(Date.now() + OTP_RESEND_COOLDOWN_MS)
        }
        return
      }
      setCode("")
      setNotice("New code requested. Check your inbox.")
      setResendReadyAt(Date.now() + OTP_RESEND_COOLDOWN_MS)
    } finally {
      resending.current = false
    }
  }

  const resendLabel = resendBusy
    ? "Requesting…"
    : resendCooling
      ? `Resend in ${waitSec}s`
      : "Resend code"

  return (
    <AccountPanel
      title="Check your email"
      description={`Enter the six-digit code for ${email}.`}
    >
      <AccountField
        id="code"
        label="Verification code"
        keyboardType="number-pad"
        inputMode="numeric"
        autoComplete="one-time-code"
        value={code}
        onChangeText={(text) => setCode(sanitizeOtpCodeInput(text))}
        fontSize={22}
        textAlign="center"
        letterSpacing={5}
        readOnly={verifyBusy}
        returnKeyType="go"
        onSubmitEditing={() => void onSubmit()}
      />
      <AccountError>{error}</AccountError>
      {notice ? (
        <Paragraph role="status" aria-live="polite" color="#275f50">
          {notice}
        </Paragraph>
      ) : null}
      <AccountAction disabled={verifyBusy} onPress={() => void onSubmit()}>
        {verifyBusy ? "Checking…" : "Verify code"}
      </AccountAction>
      <XStack justifyContent="space-between" flexWrap="wrap" gap={6}>
        <AccountLink
          disabled={verifyBusy || resendBusy || resendCooling}
          onPress={() => void onResend()}
        >
          {resendLabel}
        </AccountLink>
        <AccountLink onPress={() => router.push("/account/sign-in")}>
          Change email
        </AccountLink>
      </XStack>
    </AccountPanel>
  )
}

import type { CombinedError } from "urql"

/** Match backend `OTPEmailWindow` (1 code per email per minute). */
export const OTP_RESEND_COOLDOWN_MS = 60_000

/** Match backend `msgOTPLimited` / `auth.otp_limited`. */
export const OTP_RATE_LIMITED_MESSAGE =
  "Too many code request. Please try again in a minute"

/** Keep only digits and cap at six characters for the OTP field. */
export function sanitizeOtpCodeInput(text: string) {
  return text.replace(/\D/g, "").slice(0, 6)
}

/** Whole seconds left until resend is allowed (0 when ready). */
export function resendWaitSeconds(readyAt: number, now = Date.now()) {
  return Math.max(0, Math.ceil((readyAt - now) / 1000))
}

export function isOtpRateLimitedError(error: CombinedError | undefined) {
  return Boolean(
    error?.graphQLErrors?.some(
      (graphQLError) => graphQLError.extensions?.code === "auth.otp_limited"
    )
  )
}

/** User-facing message for a failed sessionCodeRequest. */
export function otpRequestErrorMessage(
  error: CombinedError | undefined,
  fallback = "Could not request a code. Try again."
) {
  if (isOtpRateLimitedError(error)) return OTP_RATE_LIMITED_MESSAGE
  return error?.graphQLErrors[0]?.message || error?.message || fallback
}

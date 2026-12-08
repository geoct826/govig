import { CombinedError } from "@urql/core"
import { expect, test } from "vitest"

import {
  OTP_RATE_LIMITED_MESSAGE,
  OTP_RESEND_COOLDOWN_MS,
  isOtpRateLimitedError,
  otpRequestErrorMessage,
  resendWaitSeconds,
  sanitizeOtpCodeInput,
} from "./otp-code"

test("sanitizeOtpCodeInput keeps six digits", () => {
  expect(sanitizeOtpCodeInput("12a34-56789")).toBe("123456")
})

test("resendWaitSeconds matches the one-minute cooldown", () => {
  expect(OTP_RESEND_COOLDOWN_MS).toBe(60_000)
  const readyAt = 1_000_000
  expect(resendWaitSeconds(readyAt, readyAt - 60_000)).toBe(60)
  expect(resendWaitSeconds(readyAt, readyAt - 1)).toBe(1)
  expect(resendWaitSeconds(readyAt, readyAt)).toBe(0)
  expect(resendWaitSeconds(readyAt, readyAt + 5_000)).toBe(0)
})

test("otpRequestErrorMessage maps auth.otp_limited", () => {
  const error = new CombinedError({
    graphQLErrors: [
      {
        message: "ignored",
        extensions: { code: "auth.otp_limited" },
      } as never,
    ],
  })
  expect(isOtpRateLimitedError(error)).toBe(true)
  expect(otpRequestErrorMessage(error)).toBe(OTP_RATE_LIMITED_MESSAGE)
})

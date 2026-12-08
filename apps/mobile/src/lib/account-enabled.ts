/** True when the Expo product shows sign-in, account screens, and protected routes. */
export function accountEnabled() {
  return process.env.EXPO_PUBLIC_ACCOUNT?.trim().toLowerCase() !== "off"
}

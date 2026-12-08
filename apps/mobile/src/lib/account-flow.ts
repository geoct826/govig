import { createContext, useContext } from "react"

export const AccountFlow = createContext<{
  email: string
  setEmail: (email: string) => void
  signupToken: string
  setSignupToken: (token: string) => void
} | null>(null)

export function useAccountFlow() {
  const flow = useContext(AccountFlow)
  if (!flow) throw new Error("Account flow must be inside the account layout")
  return flow
}

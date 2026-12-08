import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useRef,
  useState,
  type ReactNode,
} from "react"
import { Provider as UrqlProvider } from "urql"

import { accountEnabled } from "./account-enabled"
import { goHomeAfterSignOut } from "./account-nav"
import { createProductClient, warmAccessToken } from "./client"
import {
  clearSession,
  getAccessToken,
  getRefreshToken,
  getSessionGeneration,
  subscribeSession,
} from "./session"
import { sessionDeleteMutation } from "../operations"

type Status =
  "restoring" | "signed-in" | "signed-out" | "unavailable" | "signing-out"

const SessionContext = createContext<{
  status: Status
  generation: number
  hasSession: boolean
  restore: () => Promise<void>
  signOut: () => Promise<void>
} | null>(null)

export function useProductSession() {
  const session = useContext(SessionContext)
  if (!session) throw new Error("ProductSessionProvider is missing.")
  return session
}

const guestSession = {
  status: "signed-out" as const,
  generation: 0,
  hasSession: false,
  restore: async () => {},
  signOut: async () => {},
}

function GuestProductSession({ children }: { children: ReactNode }) {
  const [client] = useState(() => createProductClient())
  return (
    <UrqlProvider value={client}>
      <SessionContext.Provider value={guestSession}>
        {children}
      </SessionContext.Provider>
    </UrqlProvider>
  )
}

export function ProductSessionProvider({ children }: { children: ReactNode }) {
  if (!accountEnabled()) return <GuestProductSession>{children}</GuestProductSession>
  return <ActiveProductSession>{children}</ActiveProductSession>
}

function ActiveProductSession({ children }: { children: ReactNode }) {
  const [status, setStatus] = useState<Status>("restoring")
  const [{ client, generation }, setIdentity] = useState(() => ({
    client: createProductClient(),
    generation: getSessionGeneration(),
  }))
  const signingOut = useRef(false)

  const restore = useCallback(async () => {
    if (signingOut.current) return
    const current = getSessionGeneration()
    setStatus("restoring")
    let next: Status
    try {
      next = (await warmAccessToken()) ? "signed-in" : "signed-out"
    } catch {
      next = "unavailable"
    }
    if (current === getSessionGeneration() && !signingOut.current)
      setStatus(next)
  }, [])

  useEffect(() => {
    const unsubscribe = subscribeSession(() => {
      // Start with an empty GraphQL cache for the new session.
      setIdentity({
        client: createProductClient(),
        generation: getSessionGeneration(),
      })
      if (!signingOut.current)
        setStatus(getAccessToken() ? "signed-in" : "signed-out")
    })
    void restore()
    return unsubscribe
  }, [restore])

  async function signOut() {
    if (signingOut.current) return
    signingOut.current = true
    setStatus("signing-out")
    try {
      await client
        .mutation(sessionDeleteMutation, { refreshToken: getRefreshToken() })
        .toPromise()
    } finally {
      try {
        await clearSession()
      } finally {
        goHomeAfterSignOut()
        signingOut.current = false
        setStatus("signed-out")
      }
    }
  }

  const hasSession =
    status === "signed-in" || (status === "unavailable" && !!getRefreshToken())
  return (
    <UrqlProvider value={client}>
      <SessionContext.Provider
        value={{ status, generation, hasSession, restore, signOut }}
      >
        {children}
      </SessionContext.Provider>
    </UrqlProvider>
  )
}

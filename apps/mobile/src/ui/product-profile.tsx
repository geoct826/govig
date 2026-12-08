import { Paragraph, Spinner, YStack } from "tamagui"
import { useMutation, useQuery } from "urql"

import { useProductSession } from "@/lib/product-session"
import {
  personQuery,
  sessionRevokeMutation,
  sessionsQuery,
} from "@/operations"
import { AccountAction, AccountError, AccountLink } from "@/ui/account-panel"

function sessionLabel(userAgent: string, deviceId: string) {
  const ua = userAgent.trim()
  if (!ua) {
    return deviceId ? `Device ${deviceId.slice(0, 8)}` : "Unknown device"
  }
  if (/Edg\//i.test(ua)) return "Edge"
  if (/Chrome\//i.test(ua) && !/Edg\//i.test(ua)) return "Chrome"
  if (/Safari\//i.test(ua) && !/Chrome\//i.test(ua)) return "Safari"
  if (/Firefox\//i.test(ua)) return "Firefox"
  if (/Android/i.test(ua)) return "Android"
  if (/iPhone|iPad/i.test(ua)) return "iOS"
  return ua.slice(0, 48)
}

export function ProductProfile() {
  const [person, reload] = useQuery({ query: personQuery })
  const [sessions, reloadSessions] = useQuery({ query: sessionsQuery })
  const [, revoke] = useMutation(sessionRevokeMutation)
  const { status, signOut } = useProductSession()
  const detail = person.data?.person
  const rows = sessions.data?.sessions ?? []

  async function onRevoke(sessionId: string, current: boolean) {
    if (current) {
      await signOut()
      return
    }
    await revoke({ sessionId })
    reloadSessions({ requestPolicy: "network-only" })
  }

  return (
    <YStack gap={20}>
      {person.fetching && !detail ? (
        <Spinner color="#4635b5" />
      ) : detail ? (
        <YStack gap={6}>
          <Paragraph color="#16183b" fontSize={18} fontWeight="700">
            {[detail.firstName, detail.lastName].filter(Boolean).join(" ") ||
              "Signed in"}
          </Paragraph>
          <Paragraph color="#555d79" fontSize={16}>
            {detail.email}
          </Paragraph>
        </YStack>
      ) : (
        <>
          <AccountError>Could not load your profile.</AccountError>
          <AccountAction
            onPress={() => reload({ requestPolicy: "network-only" })}
          >
            Try again
          </AccountAction>
        </>
      )}

      {rows.length > 0 ? (
        <YStack gap={10}>
          <Paragraph color="#16183b" fontSize={16} fontWeight="700">
            Signed-in devices
          </Paragraph>
          {rows.map((row) => (
            <YStack
              key={row.id}
              gap={4}
              paddingVertical={8}
              borderTopWidth={1}
              borderColor="#deddf2"
            >
              <Paragraph color="#16183b" fontSize={15} fontWeight="600">
                {sessionLabel(row.userAgent, row.deviceId)}
                {row.current ? " (this device)" : ""}
              </Paragraph>
              <Paragraph color="#555d79" fontSize={13}>
                Since {new Date(row.createdAt).toLocaleString()}
              </Paragraph>
              <AccountLink
                disabled={status === "signing-out"}
                onPress={() => void onRevoke(row.id, row.current)}
              >
                {row.current ? "Sign out" : "Sign out this device"}
              </AccountLink>
            </YStack>
          ))}
        </YStack>
      ) : null}

      {rows.length === 0 ? (
        <AccountAction
          disabled={status === "signing-out"}
          onPress={() => void signOut()}
        >
          {status === "signing-out" ? "Signing out…" : "Sign out"}
        </AccountAction>
      ) : null}
    </YStack>
  )
}

import {
  Link,
  router,
  usePathname,
  useUnstableGlobalHref,
  type Href,
} from "expo-router"
import {
  useEffect,
  useRef,
  useState,
  type ComponentRef,
  type ReactNode,
} from "react"
import {
  Platform,
  ScrollView,
  StatusBar,
  useWindowDimensions,
} from "react-native"
import { SafeAreaView } from "react-native-safe-area-context"
import { Button, Text, XStack, YStack } from "tamagui"
import { useQuery } from "urql"

import { accountEnabled } from "@/lib/account-enabled"
import { startPageView } from "@/lib/analytics"
import { openAccountModal } from "@/lib/account-nav"
import { pathFromSlug } from "@/lib/cms-slug"
import { useProductSession } from "@/lib/product-session"
import type { SitePagesNavQuery } from "@/gql/graphql"
import { personQuery, sitePagesNavQuery } from "@/operations"

const ink = "#16183b"
const violet = "#4635b5"
const line = "#e0e4f2"

function lineHeight(pixels: number) {
  return Platform.OS === "web" ? `${pixels}px` : pixels
}

function PersonIcon() {
  return (
    <YStack
      aria-hidden
      width={22}
      height={22}
      alignItems="center"
      justifyContent="center"
      gap={2}
    >
      <YStack width={7} height={7} borderRadius={4} backgroundColor={violet} />
      <YStack
        width={15}
        height={8}
        borderTopLeftRadius={8}
        borderTopRightRadius={8}
        borderBottomLeftRadius={3}
        borderBottomRightRadius={3}
        backgroundColor={violet}
      />
    </YStack>
  )
}

function AccountName() {
  const [result] = useQuery({ query: personQuery })
  const person = result.data?.person
  return (
    [person?.firstName, person?.lastName].filter(Boolean).join(" ") ||
    person?.email ||
    "Signed in"
  )
}

export function ProductShell({
  children,
  activePath = "/",
  navigation,
  pageTitle,
}: {
  children: ReactNode
  activePath?: string
  pageTitle?: string
  navigation?: SitePagesNavQuery["sitePagesNav"]
}) {
  const { width } = useWindowDimensions()
  const tablet = width >= 768
  const [panelOpen, setPanelOpen] = useState<boolean | null>(null)
  const showPanel = panelOpen ?? tablet
  const scroll = useRef<ComponentRef<typeof ScrollView>>(null)
  const { status, generation, hasSession, signOut } = useProductSession()
  const href = useUnstableGlobalHref()
  const pathname = usePathname()
  useEffect(() => {
    if (Platform.OS === "web" && pageTitle && pathname === activePath) {
      return startPageView(activePath, pageTitle)
    }
  }, [activePath, pageTitle, pathname])
  const accounts = accountEnabled()
  const accountBusy = status === "restoring" || status === "signing-out"
  const [navResult] = useQuery({
    query: sitePagesNavQuery,
    pause: Boolean(navigation),
  })
  const navPages = [...(navigation ?? navResult.data?.sitePagesNav ?? [])].sort(
    (a, b) => a.sortOrder - b.sortOrder
  )

  function openAccount() {
    openAccountModal(hasSession, href as Href)
  }

  function goNav(path: string) {
    if (!tablet && showPanel) setPanelOpen(false)
    router.push(path as Href)
  }

  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: "#fff" }}>
      <StatusBar barStyle="dark-content" />
      <XStack
        role="banner"
        alignItems="center"
        justifyContent="space-between"
        paddingHorizontal={tablet ? 28 : 18}
        paddingVertical={10}
        borderBottomWidth={1}
        borderColor={line}
      >
        <XStack alignItems="center" gap={12}>
          {accounts && (
            <Button
              aria-label={hasSession ? "Account" : "Sign in"}
              disabled={accountBusy}
              width={44}
              height={44}
              padding={0}
              borderRadius={22}
              backgroundColor="#eeeaff"
              onPress={openAccount}
            >
              <PersonIcon />
            </Button>
          )}
          <Button
            backgroundColor="transparent"
            paddingHorizontal={0}
            onPress={() => goNav("/")}
          >
            <Text
              fontSize={21}
              fontWeight="800"
              letterSpacing={-0.5}
              color={ink}
            >
              Govig
            </Text>
          </Button>
        </XStack>
        <Button
          aria-label={showPanel ? "Hide navigation" : "Show navigation"}
          aria-expanded={showPanel}
          width={44}
          height={44}
          padding={0}
          borderRadius={12}
          backgroundColor="#f3f2fa"
          onPress={() => setPanelOpen(!showPanel)}
        >
          {showPanel ? (
            <Text
              aria-hidden
              color={ink}
              fontSize={25}
              lineHeight={lineHeight(28)}
            >
              ×
            </Text>
          ) : (
            <YStack aria-hidden width={18} gap={5}>
              <YStack height={2} borderRadius={1} backgroundColor={ink} />
              <YStack height={2} borderRadius={1} backgroundColor={ink} />
            </YStack>
          )}
        </Button>
      </XStack>

      <YStack flex={1} minHeight={0} flexDirection={tablet ? "row" : "column"}>
        {showPanel && (
          <YStack
            role="navigation"
            aria-label="Product navigation"
            width={tablet ? 220 : "100%"}
            padding={18}
            gap={8}
            backgroundColor="#f9f8ff"
            borderColor={line}
            borderRightWidth={tablet ? 1 : 0}
            borderBottomWidth={tablet ? 0 : 1}
          >
            {accounts && (
              <>
                <XStack
                  alignItems="center"
                  paddingHorizontal={10}
                  paddingVertical={8}
                  gap={10}
                >
                  <PersonIcon />
                  <Text fontSize={16} fontWeight="700" color={ink}>
                    {status === "signed-in" ? (
                      <AccountName key={generation} />
                    ) : hasSession ? (
                      "Signed in"
                    ) : (
                      "Guest"
                    )}
                  </Text>
                </XStack>
                {!hasSession ? (
                  <Button
                    justifyContent="flex-start"
                    minHeight={44}
                    backgroundColor="#eeebff"
                    color={violet}
                    disabled={accountBusy}
                    onPress={openAccount}
                  >
                    Sign in
                  </Button>
                ) : (
                  <>
                    <Button
                      justifyContent="flex-start"
                      minHeight={44}
                      backgroundColor="#eeebff"
                      color={violet}
                      onPress={() => goNav("/app/account")}
                    >
                      My account
                    </Button>
                    <Button
                      justifyContent="flex-start"
                      minHeight={44}
                      backgroundColor="transparent"
                      color={ink}
                      disabled={accountBusy}
                      onPress={() => void signOut()}
                    >
                      Sign out
                    </Button>
                  </>
                )}
              </>
            )}
            {navPages.map((page) => {
              const path = page.path || pathFromSlug(page.slug)
              const active = activePath === path
              return (
                <Link
                  key={page.slug}
                  href={path as Href}
                  aria-current={active ? "page" : undefined}
                  style={{
                    paddingHorizontal: 14,
                    borderRadius: 9,
                    lineHeight: 44,
                    backgroundColor: active ? "#eeebff" : "transparent",
                    color: active ? violet : ink,
                    fontWeight: "600",
                  }}
                  onPress={() => {
                    if (!tablet) setPanelOpen(false)
                  }}
                >
                  {page.title}
                </Link>
              )
            })}
          </YStack>
        )}

        <ScrollView
          ref={scroll}
          style={{ flex: 1, minWidth: 0 }}
          contentContainerStyle={{ flexGrow: 1 }}
        >
          <YStack
            role="main"
            width="100%"
            maxWidth={880}
            alignSelf="center"
            paddingHorizontal={tablet ? 40 : 20}
            paddingVertical={tablet ? 32 : 20}
            flexGrow={1}
          >
            {children}
          </YStack>
          <YStack role="contentinfo" borderTopWidth={1} borderColor={line}>
            <XStack
              width="100%"
              maxWidth={880}
              alignSelf="center"
              alignItems="center"
              justifyContent="space-between"
              paddingHorizontal={tablet ? 40 : 20}
              paddingVertical={12}
            >
              <Text fontSize={16} fontWeight="800" color={ink}>
                Govig
              </Text>
              <Button
                minHeight={44}
                backgroundColor="transparent"
                color={violet}
                onPress={() =>
                  scroll.current?.scrollTo({ y: 0, animated: true })
                }
              >
                Back to top ↑
              </Button>
            </XStack>
          </YStack>
        </ScrollView>
      </YStack>
    </SafeAreaView>
  )
}

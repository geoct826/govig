import { Paragraph, Spinner, YStack } from "tamagui"
import { useQuery } from "urql"

import { sitePageQuery } from "@/operations"
import { CmsBlocks } from "@/ui/cms-blocks"
import { ProductShell } from "@/ui/product-shell"

import { Platform } from "react-native"
import { useLoaderData, usePathname } from "expo-router"
import { cmsMetadata, loadCmsRoute } from "@/lib/cms-export"
import { ExportedCmsPage } from "@/ui/exported-cms-page"

const muted = "#555d79"
const violet = "#4635b5"

export const loader = () => loadCmsRoute("home")
export const generateMetadata = () => cmsMetadata("home")

export default function HomeScreen() {
  const pathname = usePathname()
  return pathname === "/" &&
    Platform.OS === "web" &&
    process.env.EXPO_PUBLIC_SITE_URL ? (
    <StaticHomeScreen />
  ) : (
    <LiveHomeScreen />
  )
}

function StaticHomeScreen() {
  return <ExportedCmsPage {...useLoaderData<typeof loader>()} path="/" />
}

function LiveHomeScreen() {
  const [page] = useQuery({
    query: sitePageQuery,
    variables: { slug: "home" },
    requestPolicy: "cache-and-network",
  })
  const view = page.data?.sitePage
  const errorMessage =
    page.error?.graphQLErrors[0]?.message ?? page.error?.message

  return (
    <ProductShell activePath="/" pageTitle={view?.page.title}>
      {page.fetching && !view ? (
        <YStack paddingVertical={48} alignItems="center">
          <Spinner size="large" color={violet} />
        </YStack>
      ) : null}
      {errorMessage && !view ? (
        <Paragraph color="#b82f58">{errorMessage}</Paragraph>
      ) : null}
      {!page.fetching && !view && !errorMessage ? (
        <CmsBlocks blocks={[]} empty />
      ) : null}
      {view ? (
        <CmsBlocks
          title={view.page.title}
          lead={view.page.lead}
          blocks={view.blocks}
        />
      ) : null}
      {view && view.blocks.length === 0 ? (
        <Paragraph color={muted} marginTop={12}>
          This page has no published blocks yet.
        </Paragraph>
      ) : null}
    </ProductShell>
  )
}

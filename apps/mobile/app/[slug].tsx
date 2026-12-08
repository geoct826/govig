import {
  Redirect,
  useLoaderData,
  useLocalSearchParams,
  type Href,
} from "expo-router"
import { Paragraph, Spinner, YStack } from "tamagui"
import { useQuery } from "urql"

import { reservedSitePageSlug } from "@/lib/cms-slug"
import { sitePageQuery } from "@/operations"
import { CmsBlocks } from "@/ui/cms-blocks"
import { ProductShell } from "@/ui/product-shell"

import { Platform } from "react-native"
import { cmsMetadata, loadCmsRoute, publicSlugs } from "@/lib/cms-export"
import { ExportedCmsPage } from "@/ui/exported-cms-page"

const muted = "#555d79"
const violet = "#4635b5"

export const loader = (_: unknown, params: { slug?: string | string[] }) =>
  loadCmsRoute(typeof params.slug === "string" ? params.slug : "")
export const generateMetadata = (
  _: unknown,
  params: { slug?: string | string[] }
) => cmsMetadata(typeof params.slug === "string" ? params.slug : "")
export async function generateStaticParams() {
  return (await publicSlugs())
    .filter((slug) => slug !== "home")
    .map((slug) => ({ slug }))
}

export default function CmsSlugScreen() {
  const { slug } = useLocalSearchParams<{ slug?: string }>()
  return typeof slug === "string" &&
    /^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(slug) &&
    Platform.OS === "web" &&
    process.env.EXPO_PUBLIC_SITE_URL ? (
    <StaticCmsSlugScreen />
  ) : (
    <LiveCmsSlugScreen />
  )
}

function StaticCmsSlugScreen() {
  const { slug } = useLocalSearchParams<{ slug: string }>()
  return (
    <ExportedCmsPage {...useLoaderData<typeof loader>()} path={`/${slug}`} />
  )
}

function LiveCmsSlugScreen() {
  const params = useLocalSearchParams<{ slug?: string }>()
  const slug =
    typeof params.slug === "string" ? params.slug.trim().toLowerCase() : ""
  const invalid = !slug || slug === "home" || reservedSitePageSlug(slug)

  const [page] = useQuery({
    query: sitePageQuery,
    variables: { slug: slug || "home" },
    pause: invalid,
    requestPolicy: "cache-and-network",
  })

  if (invalid) {
    return <Redirect href={"/" as Href} />
  }

  const view = page.data?.sitePage
  const errorMessage =
    page.error?.graphQLErrors[0]?.message ?? page.error?.message
  const activePath = `/${slug}`

  return (
    <ProductShell activePath={activePath} pageTitle={view?.page.title}>
      {page.fetching && !view ? (
        <YStack paddingVertical={48} alignItems="center">
          <Spinner size="large" color={violet} />
        </YStack>
      ) : null}
      {errorMessage && !view ? (
        <Paragraph color="#b82f58">{errorMessage}</Paragraph>
      ) : null}
      {!page.fetching && !view && !errorMessage ? (
        <YStack gap={8} paddingVertical={24}>
          <Paragraph color={muted} fontSize={16}>
            This page is not in the list.
          </Paragraph>
        </YStack>
      ) : null}
      {view ? (
        <CmsBlocks
          title={view.page.title}
          lead={view.page.lead}
          blocks={view.blocks}
        />
      ) : null}
    </ProductShell>
  )
}

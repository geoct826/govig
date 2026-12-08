import type { SitePageQuery, SitePagesNavQuery } from "@/gql/graphql"
import { CmsBlocks } from "./cms-blocks"
import { ProductShell } from "./product-shell"

export function ExportedCmsPage({
  view,
  nav,
  path,
}: {
  view: SitePageQuery["sitePage"]
  nav: SitePagesNavQuery["sitePagesNav"]
  path: string
}) {
  return (
    <ProductShell
      activePath={path}
      navigation={nav}
      pageTitle={view?.page.title}
    >
      {view ? (
        <CmsBlocks
          title={view.page.title}
          lead={view.page.lead}
          blocks={view.blocks}
        />
      ) : (
        <CmsBlocks blocks={[]} empty />
      )}
    </ProductShell>
  )
}

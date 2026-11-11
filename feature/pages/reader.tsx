import { useQuery } from "urql"

import { FormMessage } from "@/components/ui/form-message"
import { requestError } from "@/lib/graphql-error"
import { sitePageQuery } from "./operations"
import { SitePageReader } from "./render"
import { slugFromPath } from "./slug"

export function CmsPageReader({ path }: { path: string }) {
  const slug = slugFromPath(path)
  const [result] = useQuery({
    query: sitePageQuery,
    variables: { slug: slug || "home" },
    pause: !slug,
  })

  if (!slug) {
    return <p>This page is not in the list.</p>
  }
  if (result.fetching && !result.data) {
    return <FormMessage tone="muted">Contacting the API…</FormMessage>
  }
  if (result.error) {
    return <FormMessage tone="error">{requestError(result.error)}</FormMessage>
  }
  const view = result.data?.sitePage
  if (!view) {
    if (path === "/" || path === "") {
      return <SitePageReader blocks={[]} empty />
    }
    return <p>This page is not in the list.</p>
  }
  return (
    <SitePageReader
      title={view.page.title}
      lead={view.page.lead}
      blocks={view.blocks.map((block) => ({
        id: block.id,
        kind: block.kind,
        propsJson: block.propsJson,
      }))}
    />
  )
}

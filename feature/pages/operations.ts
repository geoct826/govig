import { graphql } from "@/gql"

export const sitePageQuery = graphql(`
  query SitePage($slug: String!) {
    sitePage(slug: $slug) {
      page {
        id
        slug
        title
        lead
        sortOrder
        published
        nav
      }
      blocks {
        id
        kind
        sortOrder
        published
        propsJson
      }
    }
  }
`)

export const sitePagesNavQuery = graphql(`
  query SitePagesNav {
    sitePagesNav {
      slug
      title
      path
      sortOrder
    }
  }
`)

export const pagesQuery = graphql(`
  query Pages($limit: Int, $cursor: String) {
    pages(limit: $limit, cursor: $cursor) {
      items {
        id
        slug
        title
        lead
        sortOrder
        published
        nav
      }
      nextCursor
    }
  }
`)

export const pageBlocksQuery = graphql(`
  query PageBlocks($pageId: String!, $cursor: String, $unpublished: Boolean) {
    pageBlocks(pageId: $pageId, cursor: $cursor, unpublished: $unpublished) {
      items {
        id
        pageId
        kind
        sortOrder
        published
        propsJson
      }
      nextCursor
    }
  }
`)

export const pageCreateMutation = graphql(`
  mutation PageCreate($input: SitePageInput!) {
    pageCreate(input: $input) {
      id
      slug
      title
      lead
      sortOrder
      published
      nav
    }
  }
`)

export const pageUpdateMutation = graphql(`
  mutation PageUpdate($id: String!, $input: SitePageInput!) {
    pageUpdate(id: $id, input: $input) {
      id
      slug
      title
      lead
      sortOrder
      published
      nav
    }
  }
`)

export const pageDeleteMutation = graphql(`
  mutation PageDelete($id: String!) {
    pageDelete(id: $id)
  }
`)

export const blockCreateMutation = graphql(`
  mutation BlockCreate($input: SiteBlockInput!) {
    blockCreate(input: $input) {
      id
      kind
    }
  }
`)

export const blockUpdateMutation = graphql(`
  mutation BlockUpdate($id: String!, $input: SiteBlockInput!) {
    blockUpdate(id: $id, input: $input) {
      id
      kind
      sortOrder
      published
      propsJson
    }
  }
`)

export const blockDeleteMutation = graphql(`
  mutation BlockDelete($id: String!) {
    blockDelete(id: $id)
  }
`)

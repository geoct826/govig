import { useEffect } from "react"
import { cn } from "cn"
import { useQuery } from "urql"

import type { AdminPage, FeaturePage } from "@/domain-mounts"
import { buildNavBlocks, type NavBlock, type NavNode } from "@/lib/nav-tree"
import { scopeAllows, sessionScopesQuery } from "@/lib/scopes"
import { subscribeSession } from "@/lib/session"

function adminNavPage(page: AdminPage): FeaturePage {
  return {
    path: page.path,
    label: page.label,
    order: page.order,
    Page: page.Page,
    section: "Admin",
    signedIn: true,
  }
}

function NavLink({
  page,
  path,
  depth,
}: {
  page: FeaturePage
  path: string
  depth: number
}) {
  const active = page.path === path
  return (
    <a
      href={page.path}
      aria-current={active ? "page" : undefined}
      style={depth ? { paddingLeft: `${0.625 + depth * 0.75}rem` } : undefined}
      className={cn(
        "relative rounded-sm border border-transparent px-2.5 py-1.5 text-sm",
        active
          ? "plan-signal border-plan/50 bg-sidebar-accent text-sidebar-accent-foreground before:absolute before:top-1/2 before:-left-2 before:h-px before:w-2 before:-translate-y-1/2 before:bg-plan before:content-['']"
          : "hover:border-plan/30 hover:bg-sidebar-accent/70"
      )}
    >
      {page.label}
    </a>
  )
}

function NavBranch({
  node,
  path,
  depth,
}: {
  node: NavNode
  path: string
  depth: number
}) {
  return (
    <div className="flex flex-col gap-1">
      <NavLink page={node.page} path={path} depth={depth} />
      {node.children.length > 0 ? (
        <div className="flex flex-col gap-1" role="group">
          {node.children.map((child) => (
            <NavBranch
              key={child.page.path}
              node={child}
              path={path}
              depth={depth + 1}
            />
          ))}
        </div>
      ) : null}
    </div>
  )
}

function flattenNavPages(nodes: NavNode[]): FeaturePage[] {
  const pages: FeaturePage[] = []
  for (const node of nodes) {
    pages.push(node.page)
    if (node.children.length > 0) pages.push(...flattenNavPages(node.children))
  }
  return pages
}

function FooterNavRow({
  block,
  path,
}: {
  block: NavBlock
  path: string
}) {
  return (
    <div className="flex flex-wrap items-center justify-center gap-1">
      {block.section ? (
        <div
          className="px-2.5 py-1.5 font-mono text-[10px] font-medium tracking-[0.14em] text-plan uppercase"
          role="presentation"
        >
          {block.section}
        </div>
      ) : null}
      {flattenNavPages(block.roots).map((page) => (
        <NavLink key={page.path} page={page} path={path} depth={0} />
      ))}
    </div>
  )
}

function NavBlockView({
  block,
  path,
}: {
  block: NavBlock
  path: string
}) {
  return (
    <div className="flex min-w-0 flex-col gap-1">
      {block.section ? (
        <div
          className="px-2.5 pt-2 font-mono text-[10px] font-medium tracking-[0.14em] text-plan uppercase first:pt-0"
          role="presentation"
        >
          {block.section}
        </div>
      ) : null}
      {block.roots.map((root) => (
        <NavBranch
          key={root.page.path}
          node={root}
          path={path}
          depth={0}
        />
      ))}
    </div>
  )
}

function useNavBlocks(pages: FeaturePage[], adminPages: AdminPage[]) {
  const [scopesResult, reexecuteScopes] = useQuery({
    query: sessionScopesQuery,
  })
  useEffect(
    () =>
      subscribeSession(() => reexecuteScopes({ requestPolicy: "network-only" })),
    [reexecuteScopes]
  )

  const scopes = scopesResult.data?.session?.scopes
  const hub = adminPages.find((page) => page.hub)
  const tools = adminPages.filter((page) => !page.hub)
  const visibleTools = tools.filter((page) =>
    scopeAllows(scopes, page.scopeModel, page.scopeMin)
  )
  const visibleAdmin = [
    ...(hub && visibleTools.length > 0 ? [hub] : []),
    ...visibleTools,
  ]
  const adminBlock: NavBlock | null = visibleAdmin.length
    ? {
        section: "Admin",
        roots: buildNavBlocks(visibleAdmin.map(adminNavPage))[0]?.roots ?? [],
      }
    : null
  return [
    ...(adminBlock ? [adminBlock] : []),
    ...buildNavBlocks(pages),
  ]
}

export function PageNav({
  pages,
  adminPages,
  path,
  variant,
}: {
  pages: FeaturePage[]
  adminPages: AdminPage[]
  path: string
  variant: "rail" | "footer"
}) {
  const blocks = useNavBlocks(pages, adminPages)
  if (variant === "footer") {
    const adminBlocks = blocks.filter((block) => block.section === "Admin")
    const publicBlocks = blocks.filter((block) => block.section !== "Admin")
    return (
      <nav
        aria-label="Pages"
        className="flex flex-col items-center gap-2 bg-sidebar p-3 text-sidebar-foreground"
      >
        {adminBlocks.length > 0 ? (
          <div className="flex w-full flex-col items-center gap-1 border-b border-plan/30 pb-2">
            {adminBlocks.map((block, index) => (
              <FooterNavRow
                key={block.section ?? `admin-${index}`}
                block={block}
                path={path}
              />
            ))}
          </div>
        ) : null}
        <div className="flex w-full flex-col items-center gap-1">
          {publicBlocks.map((block, index) => (
            <FooterNavRow
              key={block.section ?? `public-${index}`}
              block={block}
              path={path}
            />
          ))}
        </div>
      </nav>
    )
  }
  return (
    <nav
      aria-label="Pages"
      className="flex flex-col gap-1 overflow-x-visible p-3"
    >
      {blocks.map((block, index) => (
        <NavBlockView
          key={block.section ?? `block-${index}`}
          block={block}
          path={path}
        />
      ))}
    </nav>
  )
}

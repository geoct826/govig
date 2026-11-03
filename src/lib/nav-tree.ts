import type { FeaturePage } from "@/domain-mounts"

export type NavNode = {
  page: FeaturePage
  children: NavNode[]
}

export type NavBlock = {
  section?: string
  roots: NavNode[]
}

function sortPages(pages: FeaturePage[]) {
  return [...pages].sort(
    (a, b) => a.order - b.order || a.path.localeCompare(b.path)
  )
}

/** Longest registered path that is a strict prefix of `path`. */
function parentPath(path: string, paths: ReadonlySet<string>) {
  let best = ""
  for (const candidate of paths) {
    if (
      candidate !== path &&
      path.startsWith(candidate + "/") &&
      candidate.length > best.length
    ) {
      best = candidate
    }
  }
  return best || undefined
}

function nestPages(pages: FeaturePage[]): NavNode[] {
  const sorted = sortPages(pages)
  const paths = new Set(sorted.map((page) => page.path))
  const nodes = new Map<string, NavNode>()
  for (const page of sorted) {
    nodes.set(page.path, { page, children: [] })
  }
  const roots: NavNode[] = []
  for (const page of sorted) {
    const node = nodes.get(page.path)!
    const parent = parentPath(page.path, paths)
    if (parent) nodes.get(parent)!.children.push(node)
    else roots.push(node)
  }
  return roots
}

/**
 * Sidebar blocks: consecutive pages that share `section` form one labelled
 * group. Path-prefix nesting runs inside each block.
 */
export function buildNavBlocks(pages: FeaturePage[]): NavBlock[] {
  const sorted = sortPages(pages)
  const groups: { section?: string; pages: FeaturePage[] }[] = []
  for (const page of sorted) {
    const last = groups[groups.length - 1]
    if (last && last.section === page.section) {
      last.pages.push(page)
      continue
    }
    groups.push({ section: page.section, pages: [page] })
  }
  return groups.map((group) => ({
    section: group.section,
    roots: nestPages(group.pages),
  }))
}

function selfCheck() {
  const Page = () => null
  const blocks = buildNavBlocks([
    {
      path: "/hosting/local",
      label: "Local",
      order: 21,
      section: "Hosting",
      Page,
    },
    {
      path: "/hosting",
      label: "Hosting",
      order: 20,
      section: "Hosting",
      Page,
    },
    { path: "/", label: "Govig", order: 0, Page },
    { path: "/building", label: "Building", order: 50, Page },
  ])
  if (blocks.length !== 3) throw new Error("nav-tree: expected 3 blocks")
  if (blocks[1]?.roots[0]?.children[0]?.page.path !== "/hosting/local") {
    throw new Error("nav-tree: expected /hosting/local under /hosting")
  }
  if (blocks[2]?.roots[0]?.page.path !== "/building") {
    throw new Error("nav-tree: expected /building root")
  }
}

if (import.meta.env.DEV) selfCheck()

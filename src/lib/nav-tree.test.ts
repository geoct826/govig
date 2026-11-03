import { describe, expect, it } from "vitest"

import { buildNavBlocks } from "./nav-tree"

const Page = () => null

describe("buildNavBlocks", () => {
  it("groups by section and nests path prefixes", () => {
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

    expect(blocks).toHaveLength(3)
    expect(blocks[0]?.roots[0]?.page.path).toBe("/")
    expect(blocks[1]?.section).toBe("Hosting")
    expect(blocks[1]?.roots[0]?.page.path).toBe("/hosting")
    expect(blocks[1]?.roots[0]?.children[0]?.page.path).toBe("/hosting/local")
    expect(blocks[2]?.roots[0]?.page.path).toBe("/building")
  })
})

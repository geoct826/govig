import { describe, expect, it } from "vitest"
import { renderToStaticMarkup } from "react-dom/server"

import { BlockView, SitePageReader } from "./render"

describe("BlockView markdown", () => {
  it("renders a heading, fenced code, and a link; strips raw HTML", () => {
    const html = renderToStaticMarkup(
      BlockView({
        block: {
          id: "1",
          kind: "MARKDOWN",
          propsJson: JSON.stringify({
            body: "# Title\n\n```\ncode\n```\n\n[Go](/get-started)\n\n<script>alert(1)</script>",
          }),
        },
      })
    )
    expect(html).toContain("Title")
    expect(html).toContain("code")
    expect(html).toContain('href="/get-started"')
    expect(html).not.toContain("<script>")
  })
})

describe("BlockView hero", () => {
  it("renders headline, tagline, and primary/secondary links", () => {
    const html = renderToStaticMarkup(
      BlockView({
        block: {
          id: "2",
          kind: "hero",
          propsJson: JSON.stringify({
            headline: "Govig",
            tagline: "One project, one shell.",
            primary: { label: "Get started", href: "/get-started" },
            secondary: { label: "Hosting", href: "/hosting" },
          }),
        },
      })
    )
    expect(html).toContain("Govig")
    expect(html).toContain("One project, one shell.")
    expect(html).toContain('href="/get-started"')
    expect(html).toContain("Get started")
    expect(html).toContain('href="/hosting"')
  })
})

describe("BlockView cta", () => {
  it("renders title and callout link", () => {
    const html = renderToStaticMarkup(
      BlockView({
        block: {
          id: "3",
          kind: "cta",
          propsJson: JSON.stringify({
            title: "Ready to run locally?",
            label: "Get started",
            href: "/get-started",
          }),
        },
      })
    )
    expect(html).toContain("Ready to run locally?")
    expect(html).toContain('href="/get-started"')
    expect(html).toContain("Get started")
  })
})

describe("BlockView list and steps", () => {
  it("renders list items and numbered steps", () => {
    const list = renderToStaticMarkup(
      BlockView({
        block: {
          id: "4",
          kind: "list",
          propsJson: JSON.stringify({
            title: "Project plan",
            items: ["Shell", "Features"],
          }),
        },
      })
    )
    expect(list).toContain("Project plan")
    expect(list).toContain("Shell")
    const steps = renderToStaticMarkup(
      BlockView({
        block: {
          id: "5",
          kind: "steps",
          propsJson: JSON.stringify({
            title: "Install",
            steps: ["Install Go", "Run govig dev"],
          }),
        },
      })
    )
    expect(steps).toContain("Install")
    expect(steps).toContain("Install Go")
  })
})

describe("SitePageReader", () => {
  it("shows seed hint when empty", () => {
    const html = renderToStaticMarkup(SitePageReader({ blocks: [], empty: true }))
    expect(html).toContain("govig seed-pages")
  })

  it("shows title and lead when there is no hero block", () => {
    const html = renderToStaticMarkup(
      SitePageReader({
        title: "Hosting",
        lead: "App Engine Standard.",
        blocks: [
          {
            id: "1",
            kind: "markdown",
            propsJson: JSON.stringify({ body: "Deploy with stage." }),
          },
        ],
      })
    )
    expect(html).toContain("Hosting")
    expect(html).toContain("App Engine Standard.")
    expect(html).toContain("Deploy with stage.")
  })
})

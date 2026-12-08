import { expect, test } from "vitest"

import { cmsLink } from "./cms-link"

test("Markdown links accept app routes and web or email URLs", () => {
  expect(cmsLink("/get-started")).toBe("/get-started")
  expect(cmsLink("hosting")).toBe("./hosting")
  expect(cmsLink("../hosting")).toBe("../hosting")
  expect(cmsLink("https://example.com/a")).toBe("https://example.com/a")
  expect(cmsLink("mailto:help@example.com")).toBe("mailto:help@example.com")
})

test("Markdown links ignore unsafe schemes and ambiguous URL prefixes", () => {
  for (const href of [
    "javascript:alert(1)",
    "java\tscript:alert(1)",
    "data:text/html,hello",
    "//example.com",
    "/\\example.com",
    "#heading",
  ]) {
    expect(cmsLink(href)).toBeUndefined()
  }
})

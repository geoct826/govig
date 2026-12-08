import { expect, test } from "@playwright/test"

const admin = process.env.SMOKE_ADMIN_URL
const expo = process.env.SMOKE_EXPO_URL

function graphResponse(page, origin, operation) {
  return page.waitForResponse(
    (response) =>
      response.url() === origin + "/graphql" &&
      response.request().method() === "POST" &&
      response.request().postDataJSON()?.operationName === operation
  )
}

test("Govig admin publishes CMS content for the next Expo export", async ({
  page,
}) => {
  await page.goto(admin + "/govig/content")
  const signIn = page.getByRole("dialog", { name: "Account" })
  await signIn.getByLabel("Email").fill(process.env.SMOKE_ADMIN_EMAIL)
  await signIn.getByLabel("Password").fill(process.env.SMOKE_ADMIN_PASSWORD)
  await signIn.getByLabel("Password").press("Enter")
  await expect(
    page.getByRole("heading", { name: "Content", exact: true })
  ).toBeVisible()

  await page.getByRole("button", { name: "New page" }).click()
  const draft = page.getByRole("form", { name: "New page" })
  await draft.getByLabel("New page title").fill("CI release notes")
  await draft.getByLabel("New page slug").fill("ci-release-notes")
  await draft.getByRole("button", { name: "Create draft" }).click()
  await expect(
    page.getByText("/ci-release-notes", { exact: true })
  ).toBeVisible()

  await page.getByRole("button", { name: "Add markdown" }).click()
  await page
    .getByLabel("Props JSON")
    .fill(JSON.stringify({ body: "## Published by the admin" }))
  await page
    .getByRole("checkbox", { name: "Published", exact: true })
    .last()
    .check()
  const blockSaved = graphResponse(page, admin, "BlockUpdate")
  await page.getByRole("button", { name: "Save block" }).click()
  expect((await (await blockSaved).json()).errors).toBeUndefined()

  await page
    .getByRole("checkbox", { name: "Published", exact: true })
    .first()
    .check()
  await page.getByLabel("Show in nav").check()
  const pageSaved = graphResponse(page, admin, "PageUpdate")
  await page.getByRole("button", { name: "Save page" }).click()
  expect((await (await pageSaved).json()).errors).toBeUndefined()

  const content = await page.request.post(admin + "/graphql", {
    data: {
      query:
        '{ sitePage(slug: "ci-release-notes") { page { title } blocks { propsJson } } }',
    },
  })
  const { data } = await content.json()
  expect(data.sitePage.page.title).toBe("CI release notes")
  expect(data.sitePage.blocks[0].propsJson).toContain("Published by the admin")
})

test("Expo serves and navigates between prerendered CMS pages", async ({
  page,
}) => {
  const tags = []
  await page.route(
    "https://www.googletagmanager.com/gtag/js?id=G-TEST",
    (route) => {
      tags.push(route.request().url())
      return route.fulfill({ contentType: "application/javascript", body: "" })
    }
  )
  await page.goto(expo + "/account/sign-in")
  expect(tags).toHaveLength(0)
  expect((await page.goto(expo + "/ci-unpublished-route")).status()).toBe(404)
  await expect(
    page.getByRole("heading", { name: "Page not found" })
  ).toBeVisible()

  const analytics = () =>
    page.evaluate(() =>
      (window.dataLayer ?? [])
        .filter(
          ([command, event]) => command === "event" && event === "page_view"
        )
        .map(([, , { page_location }]) => page_location)
    )
  await page.goto(expo + "/?source=test#fragment")
  await expect.poll(analytics).toEqual([expo + "/"])
  await page
    .getByRole("main")
    .getByRole("link", { name: "Get started", exact: true })
    .click()
  await expect(page).toHaveURL(expo + "/get-started")
  await expect(
    page.getByRole("heading", { name: "Install the toolchain" })
  ).toBeVisible()
  await expect.poll(analytics).toEqual([expo + "/", expo + "/get-started"])
  expect(tags).toHaveLength(1)
  await page
    .getByRole("banner")
    .getByRole("button", { name: "Sign in", exact: true })
    .click()
  await expect(page.getByRole("dialog", { name: "Sign in" })).toBeVisible()
  await expect
    .poll(() => page.evaluate(() => window["ga-disable-G-TEST"]))
    .toBe(true)
  expect(await analytics()).toEqual([expo + "/", expo + "/get-started"])
  expect(
    await page.evaluate(() => localStorage.getItem("govig_device_id"))
  ).toBeNull()
})

test("Expo restores an OTP session after reloading a protected page", async ({
  page,
}) => {
  const destination = expo + "/app/account"
  const staleDeviceId = "0".repeat(32)
  let profileRequests = 0
  page.on("request", (request) => {
    if (
      request.url() === admin + "/graphql" &&
      request.method() === "POST" &&
      request.postDataJSON()?.operationName === "Person"
    )
      profileRequests++
  })
  await page.goto(destination)
  await page.evaluate(
    (id) => localStorage.setItem("govig_device_id", id),
    staleDeviceId
  )
  const signIn = page.getByRole("dialog", { name: "Sign in" })
  await signIn.getByLabel("Email address").fill(process.env.SMOKE_READER_EMAIL)
  await signIn.getByRole("button", { name: "Send code" }).click()
  const verify = page.getByRole("dialog", { name: "Check your email" })
  await expect(verify).toBeVisible()
  const deviceId = await page.evaluate(() =>
    localStorage.getItem("govig_device_id")
  )
  expect(deviceId).toMatch(/^[a-f0-9]{32}$/)
  expect(deviceId).not.toBe(staleDeviceId)
  const codeField = verify.getByLabel("Verification code")
  await codeField.pressSequentially(process.env.SMOKE_READER_CODE)
  await expect(codeField).toHaveValue(process.env.SMOKE_READER_CODE)
  await verify.getByRole("button", { name: "Verify code" }).click()

  await expect(page).toHaveURL(destination)
  await expect(
    page.getByText(process.env.SMOKE_READER_EMAIL, { exact: true })
  ).toBeVisible()

  const refreshed = graphResponse(page, admin, "SessionRefresh")
  await page.reload()
  expect(
    (await (await refreshed).json()).data?.sessionRefresh?.accessToken
  ).toBeTruthy()
  await expect(page).toHaveURL(destination)
  await expect(
    page.getByRole("heading", { name: "My account", exact: true })
  ).toBeVisible()
  await expect(
    page.getByText(process.env.SMOKE_READER_EMAIL, { exact: true })
  ).toBeVisible()
  await page.waitForLoadState("networkidle")
  expect(profileRequests).toBeLessThanOrEqual(4)

  await page.evaluate(() => {
    document.documentElement.dataset.smokeDocument = "original"
  })
  const banner = page.getByRole("banner")
  await banner.getByRole("button", { name: "Account", exact: true }).click()
  const profile = page.getByRole("dialog", { name: "Profile" })
  await expect(profile.getByText(/\(this device\)/)).toBeVisible()
  await profile.getByRole("button", { name: "Sign out", exact: true }).click()
  await expect(page).toHaveURL(expo + "/")
  await expect(
    banner.getByRole("button", { name: "Sign in", exact: true })
  ).toBeEnabled()
  await expect(page.locator("html")).toHaveAttribute(
    "data-smoke-document",
    "original"
  )
})

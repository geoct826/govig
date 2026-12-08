import { execFileSync } from "node:child_process"
import { readdir, readFile, writeFile } from "node:fs/promises"
import { join } from "node:path"

const args = process.argv.slice(2)
const outputArgument = args.indexOf("--output-dir")
const output = outputArgument < 0 ? "dist" : args[outputArgument + 1]
execFileSync(
  process.execPath,
  ["node_modules/expo/bin/cli", "export", "--platform", "web", ...args],
  { stdio: "inherit" }
)

const files = await readdir(output)
const origin = process.env.EXPO_PUBLIC_SITE_URL
const canIndex = origin && process.env.GOVIG_WEB_INDEX === "1"
const sitemapURL = canIndex ? new URL("/sitemap.xml", origin).href : ""
await writeFile(
  join(output, "robots.txt"),
  `User-agent: *\nAllow: /\n${sitemapURL ? `Sitemap: ${sitemapURL}\n` : ""}`
)

if (sitemapURL) {
  const urls = []
  // All public CMS routes are top-level HTML files with a canonical link.
  for (const file of files.filter((file) => file.endsWith(".html")).sort()) {
    const html = await readFile(join(output, file), "utf8")
    const canonical = html.match(/<link rel="canonical" href="([^"]+)"/)?.[1]
    if (canonical) urls.push(`  <url><loc>${canonical}</loc></url>`)
  }
  if (!urls.length)
    throw new Error("The web export contains no canonical CMS pages.")
  await writeFile(
    join(output, "sitemap.xml"),
    `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${urls.join("\n")}\n</urlset>\n`
  )
}

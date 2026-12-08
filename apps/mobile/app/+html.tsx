import {
  ScrollViewStyleReset,
  useServerDocumentContext,
} from "expo-router/html"
import type { PropsWithChildren } from "react"

export default function RootHTML({
  children,
  pathname,
}: PropsWithChildren<{ pathname?: string }>) {
  const { htmlAttributes, bodyAttributes, headNodes, bodyNodes } =
    useServerDocumentContext()
  const privatePath =
    /^\/(?:account|app|\(signed-in\)|\+not-found)(?:\/|$)/.test(pathname ?? "")
  const verification = process.env.GOOGLE_SITE_VERIFICATION?.trim()
  const siteURL = process.env.EXPO_PUBLIC_SITE_URL
  const website = siteURL &&
    pathname === "/" && {
      "@context": "https://schema.org",
      "@type": "WebSite",
      name: "Govig",
      url: siteURL,
    }
  return (
    <html {...htmlAttributes} lang="en">
      <head>
        <meta charSet="utf-8" />
        <meta name="viewport" content="width=device-width, initial-scale=1" />
        <link rel="icon" href="/favicon.svg" />
        {privatePath && <meta name="robots" content="noindex" />}
        {verification && (
          <meta name="google-site-verification" content={verification} />
        )}
        <ScrollViewStyleReset />
        {website && (
          <script
            type="application/ld+json"
            dangerouslySetInnerHTML={{
              __html: JSON.stringify(website).replace(/</g, "\\u003c"),
            }}
          />
        )}
        {headNodes}
      </head>
      <body {...bodyAttributes}>
        {children}
        {bodyNodes}
      </body>
    </html>
  )
}

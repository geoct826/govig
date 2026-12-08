import { resolve } from "node:path"
import tailwindcss from "@tailwindcss/vite"
import react from "@vitejs/plugin-react"
import { defineConfig, type Plugin } from "vitest/config"

/** Inject Search Console HTML-tag verification when VITE_GOOGLE_SITE_VERIFICATION is set. */
function googleSiteVerification(): Plugin {
  return {
    name: "google-site-verification",
    transformIndexHtml(html) {
      const token = String(
        process.env.VITE_GOOGLE_SITE_VERIFICATION ?? "",
      ).trim()
      if (!token || /[^\w-]/.test(token)) {
        return html
      }
      return html.replace(
        "</head>",
        `    <meta name="google-site-verification" content="${token}" />\n  </head>`,
      )
    },
  }
}

// https://vite.dev/config/
export default defineConfig({
  plugins: [react(), tailwindcss(), googleSiteVerification()],
  resolve: {
    alias: {
      "@": resolve(import.meta.dirname, "./src"),
      "@feature": resolve(import.meta.dirname, "./feature"),
    },
  },
  build: {
    outDir: resolve(import.meta.dirname, "dist/app"),
    emptyOutDir: true,
  },
  server: {
    watch: { ignored: ["**/apps/mobile/**"] },
    proxy: {
      "/graphql": {
        target: "http://localhost:8080",
        changeOrigin: true,
      },
    },
  },
  test: {
    environment: "jsdom",
    include: [
      "src/**/*.test.ts",
      "feature/**/*.test.ts",
      "apps/mobile/**/*.test.ts",
    ],
  },
})

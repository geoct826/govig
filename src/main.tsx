import { StrictMode } from "react"
import { createRoot } from "react-dom/client"
import { Provider } from "urql"

import "./index.css"
import App from "./App.tsx"
import { ThemeProvider } from "@/components/theme-provider.tsx"
import { initAnalytics } from "@/lib/analytics"
import { client } from "@/lib/client"

initAnalytics()

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <Provider value={client}>
      <ThemeProvider>
        <App />
      </ThemeProvider>
    </Provider>
  </StrictMode>
)

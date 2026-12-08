import { Link } from "expo-router"
import { H1 } from "tamagui"

import { ProductShell } from "@/ui/product-shell"

export const generateMetadata = () => ({
  title: "Page not found | Govig",
  robots: "noindex",
})

export default function NotFound() {
  return (
    <ProductShell>
      <H1>Page not found</H1>
      <Link href="/">Return to Govig</Link>
    </ProductShell>
  )
}

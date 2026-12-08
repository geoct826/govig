import { H1, YStack } from "tamagui"

import { ProductProfile } from "@/ui/product-profile"
import { ProductShell } from "@/ui/product-shell"

export default function MyAccountScreen() {
  return (
    <ProductShell activePath="/app/account">
      <YStack gap={20} maxWidth={440}>
        <H1 color="#16183b" fontSize={32} fontWeight="800">
          My account
        </H1>
        <ProductProfile />
      </YStack>
    </ProductShell>
  )
}

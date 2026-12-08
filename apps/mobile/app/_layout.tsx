import { Stack } from "expo-router"
import { SafeAreaProvider } from "react-native-safe-area-context"
import { TamaguiProvider } from "tamagui"

import { ProductSessionProvider } from "@/lib/product-session"
import { config } from "../tamagui.config"

export const unstable_settings = { anchor: "index" }

export default function RootLayout() {
  return (
    <SafeAreaProvider>
      <TamaguiProvider config={config} defaultTheme="light">
        <ProductSessionProvider>
          <Stack screenOptions={{ headerShown: false }}>
            <Stack.Screen name="index" />
            <Stack.Screen
              name="account"
              options={{
                presentation: "modal",
                animation: "slide_from_bottom",
              }}
            />
          </Stack>
        </ProductSessionProvider>
      </TamaguiProvider>
    </SafeAreaProvider>
  )
}

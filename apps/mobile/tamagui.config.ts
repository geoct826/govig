import { defaultConfig } from "@tamagui/config/v6"
import { createTamagui } from "tamagui"

export const config = createTamagui({
  ...defaultConfig,
  settings: {
    ...defaultConfig.settings,
    styleCompat: "react-native",
    onlyAllowShorthands: false,
  },
})
export default config

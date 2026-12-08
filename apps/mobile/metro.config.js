const { getDefaultConfig } = require("expo/metro-config")
const { withTamagui } = require("@tamagui/metro-plugin")

module.exports = withTamagui(getDefaultConfig(__dirname), {
  components: ["tamagui"],
  config: "./tamagui.config.ts",
  // Render styles at runtime so web and native use the same layout props.
  disable: true,
})

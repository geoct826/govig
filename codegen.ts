import type { CodegenConfig } from "@graphql-codegen/cli"

// shortcut: the client preset inlines every operation, switch to its babel plugin if the bundle grows
const config: CodegenConfig = {
  schema: ["graphql/schema.graphql", "feature/*/schema.graphql"],
  documents: [
    "src/**/*.ts",
    "src/**/*.tsx",
    "feature/**/*.ts",
    "feature/**/*.tsx",
    "!src/gql/**",
  ],
  generates: {
    "./src/gql/": {
      preset: "client",
      config: {
        useTypeImports: true,
        enumsAsTypes: true,
        skipTypename: true,
      },
      presetConfig: {
        fragmentMasking: false,
      },
    },
  },
}

export default config

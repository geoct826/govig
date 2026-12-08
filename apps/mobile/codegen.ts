import type { CodegenConfig } from "@graphql-codegen/cli"

const config: CodegenConfig = {
  schema: ["../../graphql/schema.graphql", "../../feature/*/schema.graphql"],
  documents: ["app/**/*.tsx", "src/**/*.{ts,tsx}", "!src/gql/**"],
  generates: {
    "./src/gql/": {
      preset: "client",
      presetConfig: { fragmentMasking: false },
    },
  },
}

export default config

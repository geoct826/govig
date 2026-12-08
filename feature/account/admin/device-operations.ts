import { graphql } from "@/gql"

export const deviceMintLimitStatusQuery = graphql(`
  query DeviceMintLimitStatus {
    deviceMintLimitStatus {
      defaultLimit
      effectiveLimit
      overrideActive
      overrideTTLSeconds
    }
  }
`)

export const deviceMintLimitOverrideSet = graphql(`
  mutation DeviceMintLimitOverrideSet($limit: Int!) {
    deviceMintLimitOverrideSet(limit: $limit) {
      defaultLimit
      effectiveLimit
      overrideActive
      overrideTTLSeconds
    }
  }
`)

export const deviceMintLimitOverrideClear = graphql(`
  mutation DeviceMintLimitOverrideClear {
    deviceMintLimitOverrideClear {
      defaultLimit
      effectiveLimit
      overrideActive
      overrideTTLSeconds
    }
  }
`)

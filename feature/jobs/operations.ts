import { graphql } from "@/gql"

export const jobsQuery = graphql(`
  query Jobs($cursor: String) {
    jobs(cursor: $cursor) {
      nextCursor
      items {
        id
        kind
        queue
        status
        outcome
        createdAt
        updatedAt
        parentId
        retryId
        requestedBy
        label
        canRetry
        attempts {
          retry
          startedAt
          finishedAt
          outcome
        }
      }
    }
  }
`)

export const jobRetryMutation = graphql(`
  mutation JobRetry($id: ID!) {
    jobRetry(id: $id) {
      id
      status
    }
  }
`)

import { useState } from "react"
import { useMutation, useQuery } from "urql"

import { Button } from "@/components/ui/button"
import { FormMessage } from "@/components/ui/form-message"
import { requestError } from "@/lib/graphql-error"
import { PermAdmin, scopeAllows, sessionScopesQuery } from "@/lib/scopes"
import { jobRetryMutation, jobsQuery } from "./operations"

const labels: Record<string, string> = {
  queued: "Queued",
  running: "Running",
  retrying: "Awaiting automatic retry",
  succeeded: "Succeeded",
  skipped: "Skipped",
  failed: "Failed",
  enqueue_failed: "Enqueue failed",
  mail_accepted: "Accepted by mail provider",
  mail_error: "Mail send failed",
  cancelled: "Cancelled before delivery",
  handler_error: "Task handler reported an error",
  queue_error: "Queue rejected the request or timed out",
  interrupted: "Interrupted before completion",
  completed: "Completed",
}

const dateTime = new Intl.DateTimeFormat(undefined, {
  dateStyle: "medium",
  timeStyle: "medium",
})

function JobTime({ value }: { value: string }) {
  return <time dateTime={value}>{dateTime.format(new Date(value))}</time>
}

export function JobsPage() {
  const [cursors, setCursors] = useState([""])
  const cursor = cursors.at(-1) ?? ""
  const [result, reexecute] = useQuery({
    query: jobsQuery,
    variables: { cursor },
  })
  const [scopes] = useQuery({ query: sessionScopesQuery })
  const canRetry = scopeAllows(scopes.data?.session?.scopes, "job", PermAdmin)
  const [retryState, retry] = useMutation(jobRetryMutation)
  const [feedback, setFeedback] = useState<{ text: string; error: boolean }>()
  const view =
    result.operation?.variables.cursor === cursor
      ? result.data?.jobs
      : undefined
  const refresh = () => reexecute({ requestPolicy: "network-only" })

  async function retryJob(id: string) {
    setFeedback(undefined)
    const result = await retry({ id })
    const error = requestError(result.error)
    setFeedback(
      error
        ? { text: error, error: true }
        : {
            text: result.data ? "Retry queued." : "Could not queue the retry.",
            error: !result.data,
          }
    )
    refresh()
  }

  return (
    <section className="mx-auto flex w-full max-w-5xl flex-col gap-5">
      <header className="flex flex-wrap items-center justify-between gap-3 border-b border-plan/30 pb-4">
        <h1 className="font-heading text-3xl font-semibold tracking-tight">
          Jobs
        </h1>
        <Button
          variant="outline"
          disabled={result.fetching || retryState.fetching}
          onClick={refresh}
        >
          Refresh
        </Button>
      </header>
      {feedback && (
        <div role={feedback.error ? "alert" : "status"}>
          <FormMessage tone={feedback.error ? "error" : "default"}>
            {feedback.text}
          </FormMessage>
        </div>
      )}
      {result.error && (
        <div role="alert">
          <FormMessage tone="error">{requestError(result.error)}</FormMessage>
        </div>
      )}
      {result.fetching && !view && (
        <div role="status">
          <FormMessage tone="muted">Loading jobs…</FormMessage>
        </div>
      )}
      {view?.items.length === 0 && (
        <FormMessage tone="muted">No jobs recorded yet.</FormMessage>
      )}
      {!!view?.items.length && (
        <div className="overflow-x-auto rounded-sm border border-plan/30">
          <table
            className="w-full min-w-[19rem] text-sm md:min-w-[40rem]"
            aria-label="Job history"
          >
            <thead className="border-b border-plan/30 bg-muted/50">
              <tr className="text-left">
                <th scope="col" className="px-3 py-2 font-semibold">
                  Job
                </th>
                <th scope="col" className="px-3 py-2 font-semibold">
                  Status
                </th>
                <th
                  scope="col"
                  className="hidden px-3 py-2 font-semibold md:table-cell"
                >
                  Recorded
                </th>
                <th scope="col" className="px-3 py-2 font-semibold">
                  Attempts
                </th>
                {canRetry && (
                  <th scope="col" className="px-3 py-2 font-semibold">
                    Action
                  </th>
                )}
              </tr>
            </thead>
            <tbody className="divide-y divide-plan/20">
              {view.items.map((job) => (
                <tr key={job.id} className="align-top">
                  <th scope="row" className="px-3 py-3 text-left font-medium">
                    {job.kind}
                    {job.label && (
                      <div className="mt-0.5 text-xs font-normal break-all text-muted-foreground">
                        {job.label}
                      </div>
                    )}
                    <div className="mt-0.5 text-xs font-normal text-muted-foreground">
                      {job.queue}
                    </div>
                    <div className="mt-1 text-xs font-normal text-muted-foreground md:hidden">
                      <JobTime value={job.createdAt} />
                    </div>
                  </th>
                  <td className="px-3 py-3">
                    <span
                      className={
                        job.status === "failed" ||
                        job.status === "enqueue_failed"
                          ? "font-medium text-destructive"
                          : "font-medium"
                      }
                    >
                      {labels[job.status] ?? job.status}
                    </span>
                    {job.outcome && (
                      <div className="text-xs text-muted-foreground">
                        {labels[job.outcome] ?? job.outcome}
                      </div>
                    )}
                  </td>
                  <td className="hidden px-3 py-3 whitespace-nowrap tabular-nums md:table-cell">
                    <JobTime value={job.createdAt} />
                  </td>
                  <td className="px-3 py-3">
                    <details>
                      <summary className="cursor-pointer underline decoration-plan/40 underline-offset-4">
                        {job.attempts.length} recorded
                      </summary>
                      <ol className="mt-2 space-y-2 text-xs">
                        {job.attempts.map((attempt) => (
                          <li key={attempt.retry}>
                            <JobTime value={attempt.startedAt} />
                            {attempt.finishedAt && (
                              <div>
                                Finished <JobTime value={attempt.finishedAt} />
                              </div>
                            )}
                            <div>
                              {labels[attempt.outcome] ??
                                (attempt.outcome || "Running")}
                            </div>
                          </li>
                        ))}
                      </ol>
                      <dl className="mt-2 max-w-56 space-y-1 text-xs break-all text-muted-foreground">
                        <dt>Job ID</dt>
                        <dd>{job.id}</dd>
                        {job.parentId && (
                          <>
                            <dt>Original job</dt>
                            <dd>{job.parentId}</dd>
                          </>
                        )}
                        {job.retryId && (
                          <>
                            <dt>Retry job</dt>
                            <dd>{job.retryId}</dd>
                          </>
                        )}
                        {job.requestedBy && (
                          <>
                            <dt>Requested by</dt>
                            <dd>{job.requestedBy}</dd>
                          </>
                        )}
                      </dl>
                    </details>
                  </td>
                  {canRetry && (
                    <td className="px-3 py-3">
                      {job.canRetry && (
                        <Button
                          size="sm"
                          variant="outline"
                          disabled={retryState.fetching || result.fetching}
                          onClick={() => void retryJob(job.id)}
                        >
                          Retry
                        </Button>
                      )}
                    </td>
                  )}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {(cursors.length > 1 || view?.nextCursor) && (
        <nav aria-label="Job history pages" className="flex items-center gap-3">
          <Button
            variant="outline"
            disabled={cursors.length === 1 || result.fetching}
            onClick={() => setCursors(cursors.slice(0, -1))}
          >
            Previous
          </Button>
          <span className="text-sm text-muted-foreground">
            Page {cursors.length}
          </span>
          <Button
            variant="outline"
            disabled={!view?.nextCursor || result.fetching}
            onClick={() =>
              view?.nextCursor && setCursors([...cursors, view.nextCursor])
            }
          >
            Next
          </Button>
        </nav>
      )}
    </section>
  )
}

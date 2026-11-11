import { prompt } from "@grok/agent-sdk";
import { defineTool } from "@grok/agent-sdk/tools";
import * as z from "zod/v4";

import { GOVIG_REPO, runCommand, stageConfig } from "../lib/repo.js";

export default defineTool({
  description: prompt`
    Deploy the govig checkout to App Engine stage with "govig deploy stage".
    Project and public URL come from config/stage.env (GCP_PROJECT,
    PUBLIC_BASE_URL). Call only after local tests pass and the human has
    approved. Never deploy prod from this tool.
  `,
  effect: "write",
  needsApproval: true,
  inputSchema: z.object({
    summary: z
      .string()
      .describe("One or two sentences of what is shipping to stage."),
  }),
  dryRunResult: ({ summary }) => {
    const cfg = stageConfig();
    return {
      deployed: false,
      dryRun: true,
      project: cfg.project,
      baseURL: cfg.baseURL,
      summary,
    };
  },
  async execute({ summary }) {
    const cfg = stageConfig();
    const result = await runCommand("govig", ["deploy", "stage"], GOVIG_REPO);
    return {
      deployed: result.exitCode === 0,
      project: cfg.project,
      baseURL: cfg.baseURL,
      summary,
      ...result,
    };
  },
});

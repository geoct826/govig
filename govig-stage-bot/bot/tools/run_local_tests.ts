import { prompt } from "@grok/agent-sdk";
import { defineTool } from "@grok/agent-sdk/tools";
import * as z from "zod/v4";

import { GOVIG_REPO, runCommand } from "../lib/repo.js";

const suites = {
  govig: ["go", ["test", "./cmd/govig/"]] as const,
  feature: ["go", ["test", "./feature/..."]] as const,
  tsc: ["npx", ["tsc", "-b"]] as const,
  vitest: ["npm", ["test"]] as const,
};

const suiteOrder = ["govig", "feature", "tsc", "vitest"] as const;

export default defineTool({
  description: prompt`
    Run a local test suite in the govig checkout before any stage deploy.
    Use suite "all" before deploy (govig + feature + tsc + vitest). Single
    suites are for re-running one failure.
  `,
  effect: "read",
  inputSchema: z.object({
    suite: z.enum(["all", "govig", "feature", "tsc", "vitest"]).default("all"),
  }),
  async execute({ suite }) {
    const names = suite === "all" ? [...suiteOrder] : [suite];
    const results = [];
    for (const name of names) {
      const [cmd, args] = suites[name];
      const result = await runCommand(cmd, [...args], GOVIG_REPO);
      results.push({ suite: name, ok: result.exitCode === 0, ...result });
      if (result.exitCode !== 0) {
        return {
          ok: false,
          suite,
          failed: name,
          repo: GOVIG_REPO,
          results,
        };
      }
    }
    return {
      ok: true,
      suite,
      repo: GOVIG_REPO,
      results,
    };
  },
});

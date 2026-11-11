import path from "node:path";
import { fileURLToPath } from "node:url";
import { defineAgent } from "@grok/agent-sdk";

const botDir = path.dirname(fileURLToPath(import.meta.url));
const packageDir = path.resolve(botDir, "..");
const defaultRepo = path.resolve(packageDir, "..");

export default defineAgent({
  name: "govig-stage-bot",
  description:
    "Accept remote feature requests, implement and test them in the local govig checkout, then deploy to App Engine stage after approval.",
  model: {
    id: "grok-4.7",
    params: [
      { id: "reasoning_effort", value: "high" },
      { id: "fast", value: "true" },
    ],
  },
  // Shared checkout so every session edits/tests/deploys the real govig tree
  // (parent of this govig-stage-bot/ package).
  local: {
    workspaceDir: process.env.GOVIG_REPO?.trim() || defaultRepo,
  },
});

import { spawn } from "node:child_process";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const botLibDir = path.dirname(fileURLToPath(import.meta.url));
/** Parent of govig-stage-bot/ — the govig App Engine checkout. */
const defaultRepo = path.resolve(botLibDir, "../../..");

/** Govig checkout the bot edits, tests, and deploys. */
export const GOVIG_REPO = process.env.GOVIG_REPO?.trim() || defaultRepo;

/** PATH so child processes find tools. Optional GOVIG_TOOL_PATH is prepended. */
export function toolPath(): string {
  const extras = [process.env.GOVIG_TOOL_PATH?.trim(), process.env.PATH ?? ""].filter(
    Boolean
  ) as string[];
  return extras.join(":");
}

export type RunResult = {
  command: string;
  cwd: string;
  exitCode: number;
  stdout: string;
  stderr: string;
};

export function runCommand(
  command: string,
  args: string[],
  cwd: string,
  timeoutMs = 30 * 60 * 1000
): Promise<RunResult> {
  return new Promise((resolve) => {
    const child = spawn(command, args, {
      cwd,
      env: { ...process.env, PATH: toolPath() },
      shell: false,
    });
    let stdout = "";
    let stderr = "";
    const timer = setTimeout(() => {
      child.kill("SIGKILL");
      stderr += `\n[timeout after ${timeoutMs}ms]`;
    }, timeoutMs);
    child.stdout.on("data", (chunk: Buffer) => {
      stdout += chunk.toString();
    });
    child.stderr.on("data", (chunk: Buffer) => {
      stderr += chunk.toString();
    });
    child.on("close", (code) => {
      clearTimeout(timer);
      resolve({
        command: [command, ...args].join(" "),
        cwd,
        exitCode: code ?? 1,
        stdout: stdout.slice(-80_000),
        stderr: stderr.slice(-80_000),
      });
    });
  });
}

/** Read GCP_PROJECT and PUBLIC_BASE_URL from config/stage.env. */
export function stageConfig(): { project: string; baseURL: string } {
  const file = path.join(GOVIG_REPO, "config", "stage.env");
  const body = fs.readFileSync(file, "utf8");
  const out: Record<string, string> = {};
  for (const line of body.split("\n")) {
    const trimmed = line.trim();
    if (!trimmed || trimmed.startsWith("#")) continue;
    const i = trimmed.indexOf("=");
    if (i < 0) continue;
    out[trimmed.slice(0, i).trim()] = trimmed.slice(i + 1).trim();
  }
  return {
    project: out.GCP_PROJECT ?? "",
    baseURL: out.PUBLIC_BASE_URL ?? "",
  };
}

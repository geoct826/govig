import {
  bearerAuth,
  defineChannel,
  POST,
} from "@grok/agent-sdk/channels";
import * as z from "zod/v4";

const token = process.env.GOVIG_STAGE_BOT_TOKEN?.trim();

/**
 * Remote feature suggestions.
 * Local (agent-sdk dev): loopback POST without a token works by default.
 * With GOVIG_STAGE_BOT_TOKEN set, callers must send Authorization: Bearer <token>.
 */
export default defineChannel({
  ...(token ? { auth: [bearerAuth(token)] } : {}),
  routes: [
    POST("/feature", {
      description: "Suggest a feature to implement, test locally, and ship to stage",
      bodySchema: z.object({
        requestId: z.string().min(1).optional(),
        message: z.string().min(1),
      }),
      handler: async (_request, { send, waitUntil, body }) => {
        const id = body.requestId ?? crypto.randomUUID();
        const prompt = [
          "Remote feature request for the govig stage pipeline.",
          `requestId: ${id}`,
          "",
          body.message,
          "",
          "Follow the stage-ship skill: implement in the govig checkout,",
          "run_local_tests suite all (govig+feature+tsc+vitest), then deploy_stage only after approval.",
        ].join("\n");
        waitUntil(
          send(prompt, {
            continuationToken: `feature:${id}`,
            title: `Feature ${id}`,
          })
        );
        return new Response(null, { status: 202 });
      },
    }),
  ],
});

import { defineEval } from "@grok/agent-sdk/evals";

export default defineEval({
  tags: ["smoke"],
  description: "Agent runs the govig local smoke suite via run_local_tests.",
  async test(t) {
    await t.send(
      'Call run_local_tests with suite "govig" and report whether it passed. Do not deploy.'
    );
    t.succeeded();
    t.calledTool("run_local_tests");
  },
});

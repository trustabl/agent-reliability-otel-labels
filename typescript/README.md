# @trustabl/agent-reliability-otel-labels

Process-metadata labels for OpenTelemetry agent spans.

This library adds about twelve attributes and one event type to spans that your
agent **already emits**. It answers questions a trace cannot otherwise answer:
was this the same call as before, was this a retry, does this tool destroy
something, and which signed policies were actually in force.

No API key, no account, no Trustabl service.

## The one prerequisite

**Your agent must already be instrumented.** This library decorates spans; it
never creates them. The Vercel AI SDK's telemetry, OpenLIT, Traceloop,
OpenInference or a framework's native `gen_ai` support all qualify.

## Install

```bash
npm install @trustabl/agent-reliability-otel-labels @opentelemetry/api
```

Node 18 or newer. Ships ESM and CJS with type definitions. `@opentelemetry/api`
is a peer dependency; the OpenTelemetry SDK is not required.

## Use

```typescript
import { Run, bindAuthority, canonicalFp, markRunEnd, markToolSpan } from "@trustabl/agent-reliability-otel-labels";

async function runAgent(args: Record<string, unknown>) {
  const run = new Run();                      // one per run: never share a Run between runs
  const attempts = new Map<string, number>(); // calls so far in this run, per arguments fingerprint

  await tracer.startActiveSpan("invoke_agent", async (root) => {
    run.markStart(root);
    bindAuthority(root, [
      { id: "openshell-seccomp-v3", type: "sandbox", sha256: "...",
        version: "3.1.0", required: true, source: "entrypoint" },
    ]);
    try {
      await tracer.startActiveSpan("execute_tool", async (span) => {
        const key = canonicalFp(args);
        const attempt = (attempts.get(key) ?? 0) + 1;
        attempts.set(key, attempt);
        const stepIndex = run.nextStep();
        let result: unknown;
        try {
          result = await searchFlights(args);
        } finally {
          // In finally, so a call that throws is labelled too.
          markToolSpan(span, {
            args, result, attempt, sideEffect: "read",
            stepIndex, runId: run.runId,
          });
          span.end();
        }
      });

      // Call before the root span ends; an ended span drops the write.
      markRunEnd(root, "final_answer");
    } catch (err) {
      markRunEnd(root, "error");
      throw err;
    } finally {
      root.end();
    }
  });
}
```

Arguments and results are fingerprinted, never stored: the span carries a
16-character hash, not what the caller asked for. No usable span is a silent
no-op, so a workload with tracing disabled is unaffected.

## What it writes

| Attribute | On | Answers |
|---|---|---|
| `trustabl.step_index` | tool calls | What order did this really happen in? |
| `trustabl.run_id` | root and tool calls | Which spans belong to one job? |
| `trustabl.tool.input_fp` | tool calls | Was this the same call as before? |
| `trustabl.tool.output_fp` | tool calls | Did the same input give the same result? |
| `trustabl.tool.side_effect` | tool calls | `pure`, `read`, `write` or `irreversible`? Omitted when unknown. |
| `trustabl.tool.error_class` | tool calls | Did it actually work? |
| `trustabl.tool.attempt` | tool calls | Is it retrying? |
| `trustabl.handoff_id` | child agent span | Which agent delegated to which? |
| `trustabl.exit_reason` | root, before it ends | How did the run end? |
| `trustabl.expected_tools` | root | Which tools was this run expected to use? Names only; omitted when none declared. |
| `trustabl.retrieval.result_count` | retrieval spans | How many results did the lookup return? Zero is written. |
| `trustabl.progress_marker` | tool calls | Did the task state change since the last step? A fingerprint of the state, never the state. |
| `trustabl.stop.command_id` | stop command span | Which stop command is this? An id. |
| `trustabl.stop.scope` | stop command span | `instance`, `class` or `owner`: how wide was the stop? |
| `trustabl.stop.pep_status` | per-PEP span | `acked`, `failed` or `pending`: did that enforcement point stop? |
| `trustabl.stop.reversible` | stop command span | Can the stop be undone? |
| `trustabl.pep` | per-PEP span | Which enforcement point acted? |
| `trustabl.stop.pep_reason` *(proposed)* | per-PEP span | Why is a PEP `pending` or `failed`: `offline`, `already_disabled` or `error`? |
| `trustabl.stop.duration_s` *(proposed)* | per-PEP span, or the command span for the overall time | Seconds, decimal. How long did the stop take? |
| `trustabl.stop.residual_activity` *(proposed)* | a span | Did the agent act after a confirmed stop? |
| `trustabl.stop.resumed` *(proposed)* | resume span | Was the stop reversed? |
| `trustabl.policy.binding` (event) | agent / sandbox root | Which signed policies were loaded? |

### Stop Everywhere (pilot)

Labels for one action that stops an agent at every enforcement point (PEP), emitted by the
Console, endpoint agent, hooks or launcher on spans they already create. The stopped agent is
`gen_ai.agent.id`. `trustabl.stop.command_id`, `.scope`, `.pep_status`, `.reversible` and
`trustabl.pep` are the names in section 2.7 of the Complete Collection. The rows marked
*(proposed)*, and the `trustabl.pep` values `hooks`, `agt`, `okta`, `entra`, `ad` and `ans`, are
not in the collection and are not yet in the attribute spec: they need to be accepted before
they ship. Ids and enums only; no content.

```typescript
markStopCommand(span, { commandId: "stp_01", scope: "instance", reversible: true,
                        agentId: "agent-7", durationS: 4.2 });
markStopPep(pepSpan, { commandId: "stp_01", pep: "hooks", status: "pending",
                       reason: "offline", agentId: "agent-7" });
```

## More

The full documentation, the Python and Go bindings, and a runnable example on
the Vercel AI SDK (`typescript/examples/vercel-ai/`) are in the repository:
https://github.com/trustabl/agent-reliability-otel-labels

## License

Apache-2.0. See [`LICENSE`](https://github.com/trustabl/agent-reliability-otel-labels/blob/main/LICENSE).

# @trustabl/agent-reliability-otel-labels

Process-metadata labels for OpenTelemetry agent spans.

This library adds about forty attributes and one event type to spans that your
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
| `trustabl.cot.present` | a span | Was a chain of thought emitted? |
| `trustabl.cot.faithfulness_score` | a span | Behavioral faithfulness, 0 to 1. Zero is written. |
| `trustabl.cot.causal_load_bearing_pct` | a span | White-box measurement of how much the answer depends on the CoT, 0 to 100. |
| `trustabl.cot.early_answer` | a span | Was the answer settled before the reasoning ended? |
| `trustabl.cot.verifier_result` | a span | `pass` or `fail`: the probe or symbolic verifier. |
| `trustabl.ebte.finding_id` | a span | Which qualitative finding? An id. |
| `trustabl.composition_risk.annotation` | a span | An emergent-risk tag, lower snake case, such as `authority_leakage`. |
| `trustabl.twin.run_id` | a span | Which Digital Twin execution? An id. |
| `trustabl.twin.expansion_count` | a span | Unauthorized joints the twin found. Zero is written. |
| `trustabl.twin.utility_delta_pct` | a span | Task-success change in percent; negative when it fell. |
| `trustabl.rsi.iteration` | a span | The RSI loop count. |
| `trustabl.rsi.accepted` | a span | Clean bill of health? |
| `trustabl.template.id` | a span | Which Parameterized Template? An id. |
| `trustabl.template.version` | a span | Which version at bind? An id. |
| `trustabl.specialization.hash` | a span | sha256 of the canonical specialization bundle. |
| `trustabl.specialization.build_time` | a span | `true` pinned at build, `false` pinned at launch. |
| `trustabl.exception.clause_id` | a span | Which explicit exception clause applied? An id. |
| `trustabl.data.detected_entity` | a span | A standard entity class (`US_SSN`), or `custom:` and a 16-hex fingerprint of a customer-defined entity name. Never the name, never the value. |
| `trustabl.data.action` | a span | `mask`, `redact`, `block` or `route_local`. |
| `trustabl.data.routing_target` | a span | `local_model` or `public`: where the model call went. |
| `trustabl.data.confidence` | a span | Detection confidence, 0 to 1. |
| `trustabl.data.source` | a span | `presidio`, `purview` or `schema`: where the label came from. |
| `trustabl.attestation.jti` | a span | Revocation id of a cross-org attestation. An id. |
| `trustabl.attestation.constraints_hash` | a span | sha256 of the disclosed bounds. |
| `trustabl.handoff.mode` | a span | The boundary stop, lower snake case, such as `threshold`. Not `trustabl.handoff_id`. |
| `trustabl.good_citizen.policy_hash` | a span | sha256 of the pinned provider terms. |
| `trustabl.confirmation.hitl` | a span | Did the private-key step require a human in the loop? |
| `trustabl.policy.binding` (event) | agent / sandbox root | Which signed policies were loaded? |

## More

The full documentation, the Python and Go bindings, and a runnable example on
the Vercel AI SDK (`typescript/examples/vercel-ai/`) are in the repository:
https://github.com/trustabl/agent-reliability-otel-labels

## License

Apache-2.0. See [`LICENSE`](https://github.com/trustabl/agent-reliability-otel-labels/blob/main/LICENSE).

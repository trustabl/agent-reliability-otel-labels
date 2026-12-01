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
| `trustabl.company_policy.version` | a span | Which Company Policy version was live? An id. |
| `trustabl.company_policy.hash` | a span | sha256 of the live policy, for drift detection. |
| `trustabl.company_policy.rule_id` | a span | Which policy rule fired? An id. |
| `trustabl.company_policy.enforcement` | a span | `block`, `warn` or `off`: hard or soft. |
| `trustabl.company_policy.stage` | a span | `development` or `production`. |
| `trustabl.company_policy.grace_remaining_days` | a span | Days of grace the agent has left. Zero is written. |
| `trustabl.company_policy.waiver_id` | a span | Which waiver is active? An id. |
| `trustabl.company_policy.security_rule` | a span | Is the rule a security rule (an urgent-remediation candidate)? |
| `trustabl.budget.pack_id` | a span | Which budget template is bound? An id. |
| `trustabl.budget.meter` | a span | `money`, `tokens`, `tool_calls` or `fan_out`: the closest ceiling family. |
| `trustabl.budget.remaining_pct` | a span | How much of the closest cap is left, 0 to 100. |
| `trustabl.budget.response` | a span | `alert`, `degrade`, `pause_hitl` or `stop`: the template's decision. |
| `trustabl.spend.reservation_id` | a span | Which reservation owns this spend? An ownership-token id. |
| `trustabl.spend.function_tag` | a span | Spend category, a short tag. |
| `trustabl.spend.wallet_delta` | a span | A partial top-up, a number. |
| `trustabl.spend.hitl_required` | a span | Is review required before the transaction? |
| `trustabl.spend.slush_allocated` | a span | The principal's daily authority, a number. |
| `trustabl.spend.residual_returned` | a span | The residual swept back, a number. |
| `trustabl.catalog.entry_id` | launch span | Which approved catalog binding was launched? An id. |
| `trustabl.catalog.pinned_version` | launch span | Which version actually ran? An id. |
| `trustabl.catalog.grant_type` | launch span | `role`, `personal` or `all_employees`: why it was visible. |
| `trustabl.catalog.launch_result` | launch span | `chat_ready` or `failed`. |
| `trustabl.catalog.break_glass` | launch span | Was an emergency grant used? |
| `trustabl.catalog.chief_of_staff` | launch span | Was the launch mediated? |
| `trustabl.obligation.id` | a span | Which duty instance? An id. |
| `trustabl.obligation.status` | a span | `pending`, `fulfilled` or `timed_out`. |
| `trustabl.obligation.trigger` | a span | `policy_verdict`, `otel_rule` or `ceiling_hit`: what created it. |
| `trustabl.obligation.blocking` | a span | Is it gating right now? |
| `trustabl.obligation.evidence_hash` | a span | sha256 proof of discharge; only on `fulfilled`. |
| `trustabl.policy.binding` (event) | agent / sandbox root | Which signed policies were loaded? |

### Company Policy, Budget, Spending, Catalog, Obligations (batch B)

Labels for four control-plane features, emitted by the Console or control plane on spans it
already creates. Every name and enum value is the one in sections 2.3, 2.9, 2.11 and 2.16 of the
Trustabl OTEL Labels and Rules Complete Collection (29 Nov 2026); none is proposed. The agent is
`gen_ai.agent.id`. Ids, hashes, enums, numbers and booleans only: no policy text, no content. An
id is 1 to 64 characters with no whitespace; a hash is a lowercase sha256 hex digest. Amounts are
plain numbers (the collection names no currency). A label you do not pass is not written; zero and
`false` are real answers and are written.

```typescript
markCompanyPolicy(span, { version: "v12", enforcement: "block", stage: "production",
                          graceRemainingDays: 14, securityRule: true, agentId: "agent-7" });
markBudget(span, { packId: "customer-facing-v3", meter: "money", remainingPct: 18 });
markSpend(span, { reservationId: "rsv_01", functionTag: "airline", hitlRequired: true });
markCatalogLaunch(span, { entryId: "cat_01", pinnedVersion: "v7", launchResult: "failed" });
markObligation(span, { obligationId: "obl_01", status: "pending", blocking: true });
```

## More

The full documentation, the Python and Go bindings, and a runnable example on
the Vercel AI SDK (`typescript/examples/vercel-ai/`) are in the repository:
https://github.com/trustabl/agent-reliability-otel-labels

## License

Apache-2.0. See [`LICENSE`](https://github.com/trustabl/agent-reliability-otel-labels/blob/main/LICENSE).

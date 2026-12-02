# @trustabl/agent-reliability-otel-labels

Process-metadata labels for OpenTelemetry agent spans.

This library adds about fifty attributes and one event type to spans that your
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

### Identity, Admitter, Bound Estate, Collaboration, Intent (batch D)

Labels for five control-plane features, emitted by the control plane or a PEP on spans it already
creates. Names and enum values are those of sections 2.2, 2.8, 2.10, 2.18 and 2.19 of the Trustabl
OTEL Labels and Rules Complete Collection (29 Nov 2026), with four renames and one omission:

- the collaboration contract id is `trustabl.collab.contract_id` (the collection's
  `trustabl.contract_id` is the deployment's compiled contract, a resource attribute);
- the deciding rule is `trustabl.intent.rule_id` (the collection's `trustabl.rule.id`; the spec's
  `trustabl.constraint.id` is the compiler's, a different thing);
- the delegation parent is `trustabl.collab.parent_contract_id` (the collection's
  `trustabl.parent_contract_id`) and the rule provenance is `trustabl.intent.rule_source` (the
  collection's `trustabl.rule.source`), so they sit with the two ids above;
- the contract hash is not written at all: `trustabl.contract_hash` is set by the deployment.

`trustabl.bind.method`, `trustabl.verdict`, `trustabl.agent.id` and the other keys the spec lists
under `not_emitted_here` are never written. The agent is `gen_ai.agent.id`. Timestamps are integer
Unix epoch seconds; flags accept only `true`. Ids, hashes, enums, counts and booleans only. A label
you do not pass is not written; zero and `false` are real answers where the label allows them.

```typescript
markIdentity(span, { bindingKind: "okta_user", debtCode: "IDENTITY_STALE", agentId: "agent-7" });
markAdmission(span, { verdict: "deny", expansionReason: "joint_capability_crm_to_email" });
markBoundEstate(span, { bindId: "bnd_01", certStatus: "no", budgetBand: "warn80" });
markEdge(span, { edgeType: "refused", expansionReason: "joint_capability_crm_to_email" });
markCollaboration(span, { collabContractId: "cc_01", messageType: "WorkPacket", subagent: true });
markIntent(span, { ruleId: "r-017", ruleSource: "observed", taskProfile: "repo-work@2" });
```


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
| `trustabl.identity.delegator_id` | a span | Who is the agent acting for? An id. |
| `trustabl.identity.snapshot_minted_at` | a span | When was the DelegationRecord minted? Integer Unix epoch seconds. |
| `trustabl.identity.snapshot_hash` | a span | sha256 of the signed snapshot (signed matches claimed check). |
| `trustabl.identity.binding_kind` | a span | `okta_user`, `entra_agent_id`, `ans`, `ad` or `aws_role`: which source supplied the ceiling. |
| `trustabl.identity.child_within_parent` | a span | Is the child inside its parent's ceiling? `false` is written. |
| `trustabl.identity.debt_code` | a span | `IDENTITY_STALE`, `IDENTITY_NEQ_RUNTIME` or `CEILING_UNKNOWN`: the promotion gate. |
| `trustabl.identity.ans_binding` | a span | ANS accepted as the binding. A flag: only `true` is written. |
| `trustabl.identity.mismatch` | a span | Runtime claim differs from the signed snapshot. A flag: only `true` is written. |
| `trustabl.admit.verdict` | a span | `allow`, `allow_obligations`, `deny` or `escalate`: the Admitter's outcome. |
| `trustabl.admit.expansion_reason` | a span | Which emergent path was refused, such as `joint_capability_crm_to_email`. |
| `trustabl.cert.id` | a span | The leaf certificate. An id. |
| `trustabl.cert.policy_hash` | a span | sha256 of the policy the certificate is bound to. |
| `trustabl.session.band` | a span | `baseline` or `elevated`: the risk band. |
| `trustabl.session.obligations_pending` | a span | Unsatisfied duties, an integer. Zero is written. |
| `trustabl.dspm.graph_epoch` | a span | The DSPM epoch pin, integer Unix epoch seconds. |
| `trustabl.dspm.residual_verdict` | a PEP span | `deny` or `abstain`: a sensor tightened a grant. |
| `trustabl.probe.pattern` | a span | `ceiling_probe` or `distributed_probe`: the anti-oracle signal. |
| `trustabl.payload.type` | a PEP span | `handle`, `predicate-result` or `raw`: data-minimization enforcement. |
| `trustabl.bind.id` | estate span | The Bound Estate primary key. An id. |
| `trustabl.bind.policy_hash` | estate span | sha256 of the accepted pack. |
| `trustabl.bind.cert_status` | estate span | `yes` or `no`: can the estate have sessions? |
| `trustabl.bind.budget_band` | estate span | `ok`, `warn80` or `cap`: the partner-safe band. |
| `trustabl.edge.type` | edge span | `session`, `refused`, `shared_store` or `spawn`. |
| `trustabl.edge.expansion_reason` | edge span | Why an edge was refused. |
| `trustabl.collab.contract_id` | a span | The collaboration contract (`cc_...`). The collection calls it `trustabl.contract_id`; that key is the deployment's contract and is not written here. |
| `trustabl.collab.parent_contract_id` | a span | The delegation parent contract. |
| `trustabl.message_type` | a span | The protocol message, a token such as `WorkPacket`, `TaskAssign` or `Settle`. |
| `trustabl.data_class` | a span | The enforced data class, a token such as `insight`. |
| `trustabl.visibility_scope` | a span | The result filter, a token such as `proposer_full`. |
| `trustabl.task_id` | a span | The action item. An id. |
| `trustabl.goal_id` | a span | The initiator's objective. An id. |
| `trustabl.subagent` | a span | Spawned under a parent. A flag: only `true` is written. |
| `trustabl.assessment_id` | a span | The post-completion review. An id. |
| `trustabl.intent.rule_id` | a PEP span | The deciding rule, such as `r-017`. The collection calls it `trustabl.rule.id`; the spec's `trustabl.constraint.id` is the compiler's. |
| `trustabl.intent.rule_source` | a PEP span | `config`, `observed`, `owner`, `baseline` or `analyzer`: the rule's provenance. |
| `trustabl.task_profile` | a span | The narrowing profile, such as `repo-work@2`. |
| `trustabl.enforcement.strength` | a PEP span | Sandbox versus in-place enforcement, an integer >= 0. |
| `trustabl.extractor.version` | a span | The extractor and its version, such as `config-parser 0.3.1`. |
| `trustabl.policy.binding` (event) | agent / sandbox root | Which signed policies were loaded? |

## More

The full documentation, the Python and Go bindings, and a runnable example on
the Vercel AI SDK (`typescript/examples/vercel-ai/`) are in the repository:
https://github.com/trustabl/agent-reliability-otel-labels

## License

Apache-2.0. See [`LICENSE`](https://github.com/trustabl/agent-reliability-otel-labels/blob/main/LICENSE).

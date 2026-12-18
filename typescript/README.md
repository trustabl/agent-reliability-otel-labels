# @trustabl/agent-reliability-otel-labels

Process-metadata labels for OpenTelemetry agent spans.

This library adds about 140 attributes and one event type to spans that your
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

Reasoning text passed to `markReasoning` is treated the same way, and only its
fingerprint reaches the span. Pass the reasoning, not the answer. The token count
stays OTel's `gen_ai.usage.reasoning.output_tokens`: it is filled only when your
instrumentation left it empty.

Each time the host displays model, agent or tool output to a person, call
`markRender` on the span current at the time. It writes one `trustabl.render`
event per display and never records the text or the link:

```typescript
markRender(span, { surface: "chat_final", origin: "model_output", mode: "text" });
markRender(span, { surface: "status_link", origin: "agent_reported", mode: "text", linkScheme: "unchecked" });
```

When a template engine evaluates a field, call `markTemplateEval` on the span of
the task or tool that rendered it, once per field. `inputOrigin` is where the
template text came from (not the values it inserts) and `renderPasses` is the
field's total passes, counting other components' passes. Calls on one span
merge: differing origins become `mixed`, passes keep the highest,
`contextSecrets: true` sticks, and the renderer with the most passes stays (the
earlier one on a tie). It never records the template or its values:

```typescript
markTemplateEval(span, { inputOrigin: "operator", renderPasses: 1, renderer: "task_runner", contextSecrets: true });
```

On the client span of a model or tool request, call `markEgressTls` with the
connection's TLS posture: `full` (certificate and hostname checked), `custom_ca`
(checked against a custom CA bundle, such as Node's `ca:`), `off`
(`rejectUnauthorized: false`, `NODE_TLS_REJECT_UNAUTHORIZED=0`) or `not_tls`
(an `http://` URL). Calls on one span keep the weakest posture, and if the
span's posture so far is verified (`full`/`custom_ca`) and this call is `off`,
`tls_downgrade` becomes `retry_unverified` without being told; once an
unverified posture is recorded a later `off` is not a new downgrade, and a
later `not_tls` is a different URL and is not detected. Pass
`downgrade: "retry_unverified"` when the unverified retry is a separate span;
a `null` or `undefined` downgrade means `none`. It never records the host, URL
or certificate:

```typescript
markEgressTls(span, { verify: "full" });
markEgressTls(span, { verify: "off" }); // same span: tls_verify=off, tls_downgrade=retry_unverified
```

On the span of the agent that received handed-over work, call `markAgentHandoff` with the form
the context arrived in, as the host observed it (with AVP, the negotiated `SessionInfo`, never
`cross_model=`): `text`, `kv_cache`, `hidden_state` or `other`. A `text` handoff takes no
`mapper` or `targetGuard`; any other medium needs both. `mapper` is `none` (no translation: the
same model on both sides), `pinned` (the host checked, before use, that the translation was the
one fixed ahead of time) or `unpinned`; `targetGuard` is `applied` (the received state itself
was checked before the receiver generated from it) or `none`. Calls on one span keep the
riskiest: a later `text` call writes nothing, differing non-text media become `other`, `mapper`
keeps `unpinned` over `pinned` over `none`, and a `none` guard sticks. It never records cache
bytes, state, a model hash or a map id:

```typescript
markAgentHandoff(span, { medium: "kv_cache", mapper: "none", targetGuard: "none" });
```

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
| `trustabl.obligation.protection` | the effect's span | `scan`, `authorization`, `backup` or `other`: the safeguard the duty requires before its effect. |
| `trustabl.obligation.path` | the effect's span | `planned`, `substitute` or `unknown`: was the effect reached on the workflow's own route? |
| `trustabl.policy.binding` (event) | agent / sandbox root | Which signed policies were loaded? |
| `trustabl.render` (event) | host span, one per display | How was model, agent or tool output shown to a person? |
| `trustabl.render.surface` | `trustabl.render` event | `chat_stream`, `chat_final`, `chat_reload`, `status_link`, `other` |
| `trustabl.render.origin` | `trustabl.render` event | `model_output`, `agent_reported`, `tool_output` |
| `trustabl.render.mode` | `trustabl.render` event | `text`, `sanitized_html`, `raw_html` |
| `trustabl.render.link_scheme` | `trustabl.render` event | `allowlisted`, `unchecked`, `none` (links only) |
| `trustabl.render.renderer_privilege` | `trustabl.render` event | `sandboxed`, `node_integration`, `unknown` |
| `trustabl.template_eval.input_origin` | task / tool span that rendered a template field | Where did the template text come from? `operator`, `run_conf`, `external_content`, `model_output`, `tool_output`, `mixed` |
| `trustabl.template_eval.render_passes` | task / tool span that rendered a template field | How many template-engine passes the field had in total (1 is normal; 2+ means filled-in values were evaluated again) |
| `trustabl.template_eval.renderer` | task / tool span that rendered a template field | Which component ran the engine: `task_runner`, `decorator`, `harness`, `tool` |
| `trustabl.template_eval.context_secrets` | task / tool span that rendered a template field | Could the template context reach connections, variables or the environment? |
| `trustabl.egress.tls_verify` | client span of a model or tool request | Was the connection's certificate checked? `full` (certificate and hostname), `custom_ca` (against a custom CA bundle), `off` (not checked), `not_tls` (plain HTTP) |
| `trustabl.egress.tls_downgrade` | client span of a model or tool request | Did a retry drop verification? `none`, `retry_unverified` |
| `trustabl.trace_context.hop` | client span of a call to an MCP server, integration platform or gateway | Which kind of hop the request went to: `mcp_server`, `integration_platform`, `gateway`, `other` (another kind, or several on one span) |
| `trustabl.trace_context.carrier` | client span of a call to an MCP server, integration platform or gateway | Where the request carried trace context, as sent: `mcp_meta`, `http_header`, `vendor_header`, `tool_arguments`, `none` |
| `trustabl.agent_handoff.medium` | receiving agent span at handoff | How did handed-over context arrive? `text`, `kv_cache`, `hidden_state`, `other` |
| `trustabl.agent_handoff.mapper` | receiving agent span at handoff | Was the translation into the receiver's model the one fixed ahead of time? `none`, `pinned`, `unpinned`; absent for `text` |
| `trustabl.agent_handoff.target_guard` | receiving agent span at handoff | Was the received state checked before use? `applied`, `none`; absent for `text` |
| `trustabl.cot.present` | model calls | Did this call reason? Omitted when nothing says either way. |
| `trustabl.cot.text_fp` | model calls | Was this the same reasoning text? The text itself is never stored. |
| `trustabl.cot.mode` | model calls | `explicit_cot`, `latent`, `symbolic`, `hybrid` or `none`, as you declare it. Omitted when unknown. |
| `trustabl.constraint.decision` | tool calls | `allow`, `deny` or `approve`, from Guard's answer. Spec 1.6. |
| `trustabl.constraint.kind` | tool calls | `tool_class` or `sandbox`: which check covered the call. Omitted when no check examined it. Spec 1.6. |
| `trustabl.constraint.reason_code` | tool calls | `GRANT_MISSING` or `CEILING` when Guard said why (spec 1.6); `GUARDIAN_UNREACHABLE` when the host got no answer and refused the call (spec 1.7). |
| `trustabl.constraint.data_class` | tool calls | The data the call touched, as a sorted list: `pii`, `phi`, `payment_card`, `credentials`, `confidential`, `financial` (Trustabl Guard DSPM's classes). Omitted when Guard named none. Spec 1.7. |
| `trustabl.hook.status` | endpoint spans | `enabled` or `disabled`: are the Level-1 hooks on? |
| `trustabl.containment_level` | control-plane spans | `discover`, `constrain`, `isolate` or `graduate`: where on the ladder? |
| `trustabl.policy.ceiling_hit` | endpoint / PEP spans | Did the agent try to exceed its ceiling? |
| `trustabl.unsandboxed_run` | endpoint spans | Did the agent run outside any sandbox? |
| `trustabl.bridge_access` | endpoint spans | Was the Level-3 local file bridge used? |
| `trustabl.goal_blocked` | endpoint / control-plane spans | Could a constrained agent not reach a goal it could when only discovered? |
| `trustabl.sandbox.proof_result` | control-plane spans | `pass` or `fail`: the least-privilege proof. |
| `trustabl.sandbox.prover_result` | control-plane spans | `unsat`, `sat`, `unknown` or `disabled`: the prover. |
| `trustabl.sandbox.ceiling_hit` | PEP spans | Did an identity or contract ceiling block something? |
| `trustabl.sandbox.tightener_proposed` | control-plane spans | Was a narrower policy offered? |
| `trustabl.sandbox.schema_version` | control-plane spans | Which OpenShell / Strands / MXC schema version? A version token. |
| `trustabl.sandbox.tip_hash` | control-plane / PEP spans | sha256 of the compiled policy's Merkle-DAG tip. |
| `trustabl.sandbox.loaded_hash` | PEP spans | sha256 of the policy actually loaded. Differs from the tip: drift. |
| `trustabl.drift.detected` | control-plane / PEP spans | Did the runtime diverge from its contract? |
| `trustabl.drift.pep` | PEP spans | Where was the drift seen: `openshell`, `strands_box`, `mxc`, `hypershield`, `gateway` or `opa`? |
| `trustabl.drift.goal` | control-plane spans | Goal drift, which is not contract drift. |
| `trustabl.drift.ceiling_narrowed` | control-plane spans | Did an identity ceiling tighten the contract? |
| `trustabl.fleet.incident_id` | control-plane spans | Which correlated incident? An id. |
| `trustabl.fleet.top_correlation` | control-plane spans | `file:<ref>`, `host:<ref>` or `class+multi-identity`: the top root-cause key. `<ref>` is an id or hash, never a path or host name. |
| `trustabl.fleet.correlation_rank` | control-plane spans | Rank among several correlations (1 is the top). |
| `trustabl.fleet.also_exposed` | control-plane spans | How many other agents touched the same artifact? Zero is written. |
| `trustabl.fleet.blacklist_active` | control-plane spans | Is a temporary root-cause deny in force? |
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

The 22 rows from `trustabl.hook.status` to `trustabl.fleet.blacklist_active` (hook, containment,
sandbox, drift and fleet labels, before the Stop Everywhere rows) are the Complete Collection's batch A feature labels. The helpers are
`markContainment`, `markSandboxAssurance`, `markContractDrift` and `markFleetWatch`. They are not in the attribute spec yet. See the repository README.

### Company Policy, Budget, Spending, Catalog, Obligations (batch B)

Labels for four control-plane features, emitted by the Console or control plane on spans it
already creates. Every name and enum value is the one in sections 2.3, 2.9, 2.11 and 2.16 of the
Trustabl OTEL Labels and Rules Complete Collection (29 Nov 2026); none is proposed. The agent is
`gen_ai.agent.id`. Ids, hashes, enums, numbers and booleans only: no policy text, no content. An
id is 1 to 64 characters with no whitespace; a hash is a lowercase sha256 hex digest. Amounts are
plain numbers (the collection names no currency). A label you do not pass is not written; zero and
`false` are real answers and are written.

`trustabl.obligation.protection` and `trustabl.obligation.path` are not from the collection: they
are the OTL-122 addition (attribute spec 1.8), for an effect reached by another route after a
failure. Mark a duty fulfilled with `evidenceHash` only when the evidence is for this resource;
evidence for another resource leaves it pending. Write `protection` and `path` only on the effect's
span, with the status at that moment; a new resource gets a new obligation id, and each obligation
gets its own span. A `protection` or `path` that is `null` or `undefined` is not written. When a
span already records a `path` for the same obligation id, a repeat call keeps the riskiest `path`
(`substitute` > `unknown` > `planned`); everything else, the status and `evidenceHash` included, is
written as given, the last call winning. A span with no `path`, or a `path` for another obligation,
takes each call as given, and so does a span whose attributes cannot be read.

```typescript
markCompanyPolicy(span, { version: "v12", enforcement: "block", stage: "production",
                          graceRemainingDays: 14, securityRule: true, agentId: "agent-7" });
markBudget(span, { packId: "customer-facing-v3", meter: "money", remainingPct: 18 });
markSpend(span, { reservationId: "rsv_01", functionTag: "airline", hitlRequired: true });
markCatalogLaunch(span, { entryId: "cat_01", pinnedVersion: "v7", launchResult: "failed" });
markObligation(span, { obligationId: "obl_01", status: "pending", blocking: true,
                       protection: "scan", path: "planned" });
```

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

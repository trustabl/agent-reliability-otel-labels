# agent-reliability-otel-labels (Python)

Process-metadata labels for OpenTelemetry agent spans.

This library adds about forty attributes and one event type to spans that your
agent **already emits**. It answers questions a trace cannot otherwise answer:
was this the same call as before, was this a retry, does this tool destroy
something, and which signed policies were actually in force.

No API key, no account, no Trustabl service.

## The one prerequisite

**Your agent must already be instrumented.** This library decorates spans; it
never creates them. LangChain's instrumentation, OpenLIT, Traceloop,
OpenInference or a framework's native `gen_ai` support all qualify.

## Install

```bash
pip install agent-reliability-otel-labels
```

Python 3.9 or newer. It depends on `opentelemetry-api` and `rfc8785`, not on
the OpenTelemetry SDK.

## Use

```python
from agent_reliability_otel_labels import (
    Binding, Run, bind_authority, canonical_fp, mark_run_end, mark_tool_span,
)


def run_agent(args):
    run = Run()      # one per run: never share a Run between runs
    attempts = {}    # calls so far in this run, per arguments fingerprint

    with tracer.start_as_current_span("invoke_agent") as root:
        run.mark_start(root)
        bind_authority(root, bindings=[
            Binding(id="openshell-seccomp-v3", type="sandbox", sha256=...,
                    version="3.1.0", required=True, source="entrypoint"),
        ])
        try:
            with tracer.start_as_current_span("execute_tool") as span:
                key = canonical_fp(args)
                attempts[key] = attempts.get(key, 0) + 1
                step = run.next_step()
                result = None
                try:
                    result = search_flights(args)
                finally:
                    # In finally, so a call that raises is labelled too.
                    mark_tool_span(span, args=args, result=result,
                                   attempt=attempts[key], side_effect="read",
                                   step_index=step, run_id=run.run_id)

            # Call before the root span ends; an ended span drops the write.
            mark_run_end(root, exit_reason="final_answer")
        except Exception:
            mark_run_end(root, exit_reason="error")
            raise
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

```python
mark_company_policy(span, version="v12", enforcement="block", stage="production",
                    grace_remaining_days=14, security_rule=True, agent_id="agent-7")
mark_budget(span, pack_id="customer-facing-v3", meter="money", remaining_pct=18)
mark_spend(span, reservation_id="rsv_01", function_tag="airline", hitl_required=True)
mark_catalog_launch(span, entry_id="cat_01", pinned_version="v7", launch_result="failed")
mark_obligation(span, obligation_id="obl_01", status="pending", blocking=True)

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
`mark_containment`, `mark_sandbox_assurance`, `mark_contract_drift` and `mark_fleet_watch`. They are not in the attribute spec yet. See the repository README.

### Stop Everywhere (pilot)

Labels for one action that stops an agent at every enforcement point (PEP), emitted by the
Console, endpoint agent, hooks or launcher on spans they already create. The stopped agent is
`gen_ai.agent.id`. `trustabl.stop.command_id`, `.scope`, `.pep_status`, `.reversible` and
`trustabl.pep` are the names in section 2.7 of the Complete Collection. The rows marked
*(proposed)*, and the `trustabl.pep` values `hooks`, `agt`, `okta`, `entra`, `ad` and `ans`, are
not in the collection and are not yet in the attribute spec: they need to be accepted before
they ship. Ids and enums only; no content.

```python
mark_stop_command(span, command_id="stp_01", scope="instance", reversible=True,
                  agent_id="agent-7", duration_s=4.2)
mark_stop_pep(pep_span, command_id="stp_01", pep="hooks", status="pending",
              reason="offline", agent_id="agent-7")
```

## More

The full documentation, the TypeScript and Go bindings, and a runnable example
(`python/examples/agent.py`) are in the repository:
https://github.com/trustabl/agent-reliability-otel-labels

## License

Apache-2.0. See [`LICENSE`](https://github.com/trustabl/agent-reliability-otel-labels/blob/main/LICENSE).

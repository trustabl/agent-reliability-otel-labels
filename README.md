# agent-reliability-otel-labels

Process-metadata labels for OpenTelemetry agent spans.

This library adds about fifty attributes and one event type to spans that your
agent **already emits**. It answers questions a trace cannot otherwise answer:
was this the same call as before, was this a retry, does this tool destroy
something, and which signed policies were actually in force.

Apache-2.0. No API key, no account, no Trustabl service. If the Trustabl binary
is absent, this still works — that is a design requirement, not a side effect.

## The one prerequisite

**Your agent must already be instrumented.** This library decorates spans; it
never creates them. LangChain's instrumentation, OpenLIT, Traceloop,
OpenInference or a framework's native `gen_ai` support all qualify.

An agent emitting no telemetry gets nothing from this, and the honest fix there
is to add an instrumentation library, not this one.

## Install

```bash
pip install agent-reliability-otel-labels                     # Python 3.9+
npm install @trustabl/agent-reliability-otel-labels           # Node 18+, ESM and CJS
go get github.com/trustabl/agent-reliability-otel-labels/go   # Go 1.25+
```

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
            Binding(id="acs-content-v8", type="content_safety", sha256=...,
                    version="8.0.2", required=True, source="entrypoint"),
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

`python/examples/agent.py` runs this end to end and prints what an exporter
receives. `typescript/examples/vercel-ai/` and `go/examples/adk/` do the same
against real agent frameworks and check where every label landed.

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
      { id: "acs-content-v8", type: "content_safety", sha256: "...",
        version: "8.0.2", required: true, source: "entrypoint" },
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

In Go, structs are refused rather than converted silently: marshal them and
pass `json.RawMessage`. `go/example_test.go` compiles this block.

```go
run := otellabels.NewRun("")

ctx, root := tracer.Start(ctx, "invoke_agent")
run.MarkStart(root)
_ = otellabels.BindAuthority(root, []otellabels.Binding{
	{ID: "openshell-seccomp-v3", Type: otellabels.Sandbox, SHA256: "...",
		Version: "3.1.0", Required: true, Source: otellabels.Entrypoint},
})

_, span := tracer.Start(ctx, "execute_tool")
result := searchFlights(args)
raw, _ := json.Marshal(args) // structs are refused: pass JSON text
step := run.NextStep()
_ = otellabels.MarkToolSpan(span, otellabels.ToolCall{
	Args: json.RawMessage(raw), Result: result, Attempt: 1,
	SideEffect: otellabels.Read, StepIndex: &step, RunID: run.RunID(),
})
span.End()

// Call before the root span ends; an ended span drops the write.
_ = otellabels.MarkRunEnd(root, otellabels.FinalAnswer)
root.End()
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

```python
mark_identity(span, binding_kind="okta_user", debt_code="IDENTITY_STALE", agent_id="agent-7")
mark_admission(span, verdict="deny", expansion_reason="joint_capability_crm_to_email")
mark_bound_estate(span, bind_id="bnd_01", cert_status="no", budget_band="warn80")
mark_edge(span, edge_type="refused", expansion_reason="joint_capability_crm_to_email")
mark_collaboration(span, collab_contract_id="cc_01", message_type="WorkPacket", subagent=True)
mark_intent(span, rule_id="r-017", rule_source="observed", task_profile="repo-work@2")
```

```typescript
markIdentity(span, { bindingKind: "okta_user", debtCode: "IDENTITY_STALE", agentId: "agent-7" });
markAdmission(span, { verdict: "deny", expansionReason: "joint_capability_crm_to_email" });
markBoundEstate(span, { bindId: "bnd_01", certStatus: "no", budgetBand: "warn80" });
markEdge(span, { edgeType: "refused", expansionReason: "joint_capability_crm_to_email" });
markCollaboration(span, { collabContractId: "cc_01", messageType: "WorkPacket", subagent: true });
markIntent(span, { ruleId: "r-017", ruleSource: "observed", taskProfile: "repo-work@2" });
```

```go
epoch, n := int64(1764374400), int64(0)
_ = otellabels.MarkIdentity(span, otellabels.Identity{BindingKind: otellabels.BindingKindOktaUser,
	DebtCode: otellabels.DebtIdentityStale, SnapshotMintedAt: &epoch})
_ = otellabels.MarkAdmission(span, otellabels.Admission{Verdict: otellabels.AdmitDeny,
	ExpansionReason: "joint_capability_crm_to_email", ObligationsPending: &n})
_ = otellabels.MarkBoundEstate(span, otellabels.BoundEstate{BindID: "bnd_01", CertStatus: otellabels.CertNo})
_ = otellabels.MarkEdge(span, otellabels.Edge{Type: otellabels.EdgeRefused})
_ = otellabels.MarkCollaboration(span, otellabels.Collaboration{CollabContractID: "cc_01", Subagent: true})
_ = otellabels.MarkIntent(span, otellabels.Intent{RuleID: "r-017", RuleSource: otellabels.SourceObserved})
```


## What it writes

| Attribute | On | Answers |
|---|---|---|
| `trustabl.step_index` | tool calls | What order did this really happen in? |
| `trustabl.run_id` | root and tool calls | Which spans belong to one job? One job inside a `gen_ai.conversation.id` thread. |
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

One event per policy. Never a flattened hash, never parallel arrays: a single
combined hash reports a content policy as present when only the sandbox loaded.

## What it deliberately does not do

- **Does not create spans.** No active span is a silent no-op, never a span we invented.
- **Does not auto-instrument.** No monkey-patching, no client wrapping, no import hooks.
- **Does not carry content.** Arguments and results are fingerprinted, never stored.
  A test asserts no caller text reaches any attribute.
- **Does not fingerprint model completions.** Chat is not supposed to repeat.
- **Does not re-assert `gen_ai.*` keys** your instrumentation already set.
- **Does not emit keys produced elsewhere** — contract identity arrives through
  `OTEL_RESOURCE_ATTRIBUTES`, and bind quality comes from the collector processor.

## Fingerprints and privacy

Tool arguments are hashed, not recorded:

```
{"from": "SFO", "to": "JFK", "date": "2026-10-01"}  →  c1baebf63d8d7587
```

Same arguments give the same code; different arguments give a different one;
the code cannot be turned back into the arguments. Seeing one code twelve times
proves a repeat without anyone storing what was asked.

Clocks, request ids, trace ids and nonces are stripped before hashing —
otherwise every repeat looks unique and loop detection silently does nothing.
The strip list is deliberately narrow: missing a loop is bad, inventing one is
worse.

## Status

**v0.1.1** for Python and TypeScript (v0.1.0 for Go; v0.1.0 was the first
public release), on
[PyPI](https://pypi.org/project/agent-reliability-otel-labels/),
[npm](https://www.npmjs.com/package/@trustabl/agent-reliability-otel-labels) and
[pkg.go.dev](https://pkg.go.dev/github.com/trustabl/agent-reliability-otel-labels/go).
Before 1.0, a minor version may change the API. The attribute names are *reserved* in the
Trustabl attribute spec, meaning nothing else may claim them, and they become a
spec addition when this ships.

| Binding | State |
|---|---|
| Python | implemented, 151 tests |
| TypeScript | implemented; run against a real Vercel AI SDK agent with a scripted model |
| Go | implemented; run against a real Google ADK agent with a scripted model |

## Repository layout

```
spec/keys.json                  every key name, shared by all bindings
spec/fingerprint-fixtures.json  golden canonicalization every binding must reproduce
python/                         the Python binding
typescript/                     the TypeScript binding, @trustabl/agent-reliability-otel-labels
go/                             the Go binding, github.com/trustabl/agent-reliability-otel-labels/go
docs/PORTING.md                 how to add a language
```

`spec/` is the contract between bindings. Each one carries a test asserting it
matches, so a port cannot quietly invent a key or drift on canonicalization.

## Development

```bash
cd python
python3 -m venv .venv && .venv/bin/pip install -e '.[dev]'
.venv/bin/python -m pytest

cd ../typescript
pnpm install
pnpm test && pnpm typecheck && pnpm build
pnpm cross-check    # all three bindings over the same inputs; needs python/.venv and go

cd ../go
go vet ./... && go test -race ./...
```

## License

Apache-2.0. See [`LICENSE`](LICENSE).

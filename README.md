# agent-reliability-otel-labels

Process-metadata labels for OpenTelemetry agent spans.

This library adds about forty attributes and one event type to spans that your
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

One event per policy. Never a flattened hash, never parallel arrays: a single
combined hash reports a content policy as present when only the sandbox loaded.

### CoT Evidence, Digital Twin, Parameterized Templates, Data-Aware Policy, Handshake (batch C)

Labels for five control-plane and PEP features. Every name and enum value is the one in sections
2.12 to 2.15 and 2.17 of the Trustabl OTEL Labels and Rules Complete Collection (29 Nov 2026);
none is proposed or renamed. The agent is `gen_ai.agent.id`. Ids, hashes, enums, numbers and
booleans only: no chain-of-thought text, no detected values, no policy text. An id is 1 to 64
characters with no whitespace; a hash is a lowercase sha256 hex digest; `trustabl.data.detected_entity`
is a standard entity class (`US_SSN`), or `custom:` and a 16-hex fingerprint of a customer-defined
entity name, never the name itself and never the value found: pass the name as `custom_entity` /
`customEntity` / `CustomEntity` and the helper hashes it (same fingerprint style as the tool
labels, so the same name gives the same value in every binding; the collection's
`custom:Project-Phoenix` becomes `custom:686ec63de4bdd4c1`). A `custom:` string passed as the
standard class is refused. `trustabl.composition_risk.annotation` and `trustabl.handoff.mode` are lower snake case tags
(the collection gives one example of each and no closed list). A label you do not pass is not
written; zero and `false` are real answers and are written. None of these keys is in the spec's
`not_emitted_here` list, and no helper writes `trustabl.agent_id`.

```python
mark_cot_evidence(span, present=True, faithfulness_score=0.42, causal_load_bearing_pct=18,
                  verifier_result="fail", agent_id="agent-7")
mark_digital_twin(span, run_id="twin_01", expansion_count=3, utility_delta_pct=-7,
                  rsi_iteration=4, rsi_accepted=False)
mark_template_binding(span, template_id="tpl_01", version="v3", build_time=True)
mark_data_policy(span, detected_entity="US_SSN", action="mask", routing_target="local_model",
                 confidence=0.91, source="presidio")
mark_data_policy(span, custom_entity="Project-Phoenix", action="block")  # writes custom:<hash>
mark_attestation(span, jti="jti_01", handoff_mode="threshold", confirmation_hitl=True)
```

```typescript
markCotEvidence(span, { present: true, faithfulnessScore: 0.42, causalLoadBearingPct: 18,
                        verifierResult: "fail", agentId: "agent-7" });
markDigitalTwin(span, { runId: "twin_01", expansionCount: 3, utilityDeltaPct: -7,
                        rsiIteration: 4, rsiAccepted: false });
markTemplateBinding(span, { templateId: "tpl_01", version: "v3", buildTime: true });
markDataPolicy(span, { detectedEntity: "US_SSN", action: "mask", routingTarget: "local_model",
                       confidence: 0.91, source: "presidio" });
markAttestation(span, { jti: "jti_01", handoffMode: "threshold", confirmationHitl: true });
```

```go
present, score, count, hitl := true, 0.42, 3, true
_ = otellabels.MarkCotEvidence(span, otellabels.CotEvidence{Present: &present,
	FaithfulnessScore: &score, VerifierResult: otellabels.CotVerifierFail})
_ = otellabels.MarkDigitalTwin(span, otellabels.DigitalTwin{RunID: "twin_01", ExpansionCount: &count})
_ = otellabels.MarkTemplateBinding(span, otellabels.TemplateBinding{TemplateID: "tpl_01", Version: "v3"})
_ = otellabels.MarkDataPolicy(span, otellabels.DataPolicy{DetectedEntity: "US_SSN",
	Action: otellabels.DataActionMask, RoutingTarget: otellabels.RouteLocalModel})
_ = otellabels.MarkAttestation(span, otellabels.Attestation{JTI: "jti_01",
	HandoffMode: "threshold", ConfirmationHitl: &hitl})
```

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
| Python | implemented, 170 tests |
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

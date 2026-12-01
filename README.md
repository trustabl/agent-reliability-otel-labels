# agent-reliability-otel-labels

Process-metadata labels for OpenTelemetry agent spans.

This library adds about twelve attributes and one event type to spans that your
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

One event per policy. Never a flattened hash, never parallel arrays: a single
combined hash reports a content policy as present when only the sandbox loaded.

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

```typescript
markStopCommand(span, { commandId: "stp_01", scope: "instance", reversible: true,
                        agentId: "agent-7", durationS: 4.2 });
markStopPep(pepSpan, { commandId: "stp_01", pep: "hooks", status: "pending",
                       reason: "offline", agentId: "agent-7" });
```

```go
_ = otellabels.MarkStopCommand(span, otellabels.StopCommand{CommandID: "stp_01",
	Scope: otellabels.ScopeInstance, AgentID: "agent-7"})
_ = otellabels.MarkStopPEP(pepSpan, otellabels.StopPepResult{CommandID: "stp_01",
	PEP: otellabels.PepHooks, Status: otellabels.StopPending,
	Reason: otellabels.ReasonOffline, AgentID: "agent-7"})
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
| Python | implemented, 102 tests |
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

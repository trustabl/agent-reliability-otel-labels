# agent-reliability-otel-instrumentation

Runtime instrumentors that write the [agent-reliability labels](../../README.md) for you, so
you do not call `mark_tool_span`, `Run`, `mark_run_end` and `mark_handoff` by hand.

> **Not yet published.** Two things gate the first release (see "Release gates"). Until
> then install from this checkout.

```bash
pip install -e python                      # the labels package, from this checkout
pip install -e "instrumentation/python[test]"
```

This package depends on the labels package **by path** (`pyproject.toml`), not by version:
`mark_retrieval_span`, `mark_expected_tools` and `mark_progress` are on `main` but not in the
released `agent-reliability-otel-labels 0.1.1`. When labels `0.2.0` is on PyPI that line becomes
`agent-reliability-otel-labels>=0.2.0`. PyPI rejects path dependencies, so this cannot be
published by accident.

## Use (OpenAI Agents SDK, non-streaming)

```python
from agent_reliability_otel_instrumentation import instrument
# or: from agent_reliability_otel_instrumentation import OpenAIAgentsInstrumentor
#     OpenAIAgentsInstrumentor().instrument(...)           # a BaseInstrumentor

instrument(
    "openai_agents",
    side_effects={"search_flights": "read", "book_flight": "irreversible"},  # or "side-effects.json"
    retrievals={"search_docs": None, "kb_lookup": lambda out: len(out["hits"])},
    bindings={"specialist": [Binding(id="sbx-1", type="sandbox", sha256="…", version="1",
                                     required=True, source="entrypoint")]},
)
```

Supported: `openai-agents>=0.21.0,<0.28`, Python 3.10+. Tests run offline on the floor (0.21.0)
and the newest allowed (0.27.0).

| Argument | Meaning |
|---|---|
| `side_effects=` | tool name (`FunctionTool.name`) → `pure/read/write/irreversible…`, or a path to `{"version": 1, "tools": {...}}`. Bad values raise in `instrument()`. A tool not listed gets **no** `side_effect` key (unknown, never guessed). A key matching no tool warns at the first run; `strict=True` raises. |
| `retrievals=` | tools that are retrievals. Writes a `retrieval <tool>` child span with `result_count`. `None`→0, list/tuple/set→`len`, anything else is *unknown* (nothing written). A failed retrieval writes no count. |
| `bindings=` | agent **name** → `[Binding]` (`"*"` = default). Written as events on that agent's `invoke_agent` span, the same span that carries `handoff_id`. `inherit_bindings=True` copies the source agent's, marked `inherited` (off by default). |
| `chat_spans=` | `"auto"` (default), `"always"`, `"never"`. `auto` creates `chat` spans from `RunHooks.on_llm_start/end` unless OpenLLMetry or openlit supplies them. |
| `strict=` | turn first-run warnings into errors. |

## What it creates and what it labels

* **Run span** `invoke_agent <starting agent>`: always ours. It alone carries `run_id` and
  `exit_reason`. Never `gen_ai.agent.invocation.root`.
* **Bridge rule.** If the current span already is an `invoke_agent` / `execute_tool` span (any
  bridge following the GenAI conventions: OpenLLMetry, openlit), we **label it** and create
  nothing. Bridge agent spans get `handoff_id` and binding events only. Otherwise (no bridge,
  or OpenInference, whose spans do not match) we create our own span and never write
  `gen_ai.*` onto theirs. `retrieval` spans are always ours; no bridge emits them.
* **Nested `Runner.run`** (`Agent.as_tool`) reuses the outer run: one `Run`, one trace.
* **One wrap point**: `AgentRunner.run` (`Runner.run` and `Runner.run_sync` both reach it).
  `run_streamed` is not covered.

| Run ends | `exit_reason` |
|---|---|
| returns | `final_answer` |
| `MaxTurnsExceeded`, or `error_handlers["max_turns"]` handled it and the run returned | `max_steps` |
| any guardrail tripwire (input, output, tool input, tool output) | `policy_stop` |
| `CancelledError` / other `BaseException` / any other exception (re-raised) | `error` |
| handled `model_refusal` / `invalid_final_output` | `error` |
| paused on an approval (`interruptions`) | left unset |

Tool `error_class` is classified at the SDK's single failure choke point, so it lands on the
tool span even when the default failure function swallows the error.

## End-to-end harness (tier 1)

`harness/` runs sample OpenAI Agents apps, instrumented with this package, all the way to the
rules: spans are captured in memory, converted to rows, loaded into chdb (in-process ClickHouse)
in OpenLIT's `otel.otel_traces`, and the Core rules' OpenLIT SQL is run on them.

```bash
pip install -e python -e "instrumentation/python[test]" "chdb==4.5.1"
cd instrumentation/python
python -m harness          # or: pytest harness/   (prints a rule / scenario / expected / actual table)
```

The rules repo is read by path and is not copied here: `TRUSTABL_RULES_REPO` (default
`../agent-opentelemetry-rules`, beside this repo) supplies `translations/openlit/tests/openlit_schema.sql`
and `translations/openlit/*.sql`. Everything is offline (`ScriptedModel`, no key, sockets blocked).

* **Scenarios** (`harness/scenarios.py`): for each of `goal_abandonment`, `empty_retrieval_answered`,
  `handoff_unbound`, `tool_loop`, `retry_storm`, one firing and one clean scenario, asserted on that
  rule's SQL. Plus with-bridge scenarios (OpenLLMetry-style and openlit-style stand-ins): the same app
  with and without the bridge must give the same findings, with no duplicate spans.
* **`harness/convert.py` stands in for the OTel Collector.** It writes each span as the Collector's
  ClickHouse exporter would (TraceId, SpanId, ParentSpanId, SpanName, SpanKind, ServiceName,
  ResourceAttributes, SpanAttributes, Timestamp, Duration, StatusCode, Events.\*, Links.\*; mapping in
  its docstring). Two details of the exporter's output (the `SpanKind` / `StatusCode` strings) are
  assumed, not verified. The Collector tier will replace this converter and check it.
* **Not covered in tier 1:** no Collector, and the rules repo does not run this on its PRs yet.

## Release gates

1. **OBS-006 analyzer fix.** The analyzer does not yet count this package as "labels installed",
   so a user would be told they are instrumented but not labelled.
2. **A labels release (0.2.0)** that contains the post-0.1.1 helpers; then the path dependency
   is replaced by a version range.

## Limits

openlit cannot be installed beside any supported `openai-agents` (it needs `openai<3`); it is
tested with a stand-in only. OpenInference and OpenLLMetry together duplicate spans.
Hosted tools, streaming, `RunState` resume and custom `FunctionTool` invokers are out of scope.

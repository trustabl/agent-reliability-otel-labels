"""Detection tests against the real OpenLLMetry bridge (separate CI job: `pytest -m bridges`).

openlit is covered by the stand-in in test_bridges.py only: openlit 1.45.0 needs openai<3 and
every supported openai-agents needs openai>=3, so it cannot share an environment (design note
v2 section 7.3)."""

import pytest

from agent_reliability_otel_instrumentation import instrument, uninstrument

from _helpers import agent, call, events, exit_reason, ops, run, run_spans, say, search

pytestmark = pytest.mark.bridges
openllmetry = pytest.importorskip("opentelemetry.instrumentation.openai_agents")


@pytest.fixture
def stack(spans):
    provider, exporter = spans
    bridge = openllmetry.OpenAIAgentsInstrumentor()
    bridge.instrument(tracer_provider=provider)
    instrument("openai_agents", tracer_provider=provider, side_effects={"search": "read"})
    yield exporter
    uninstrument("openai_agents")
    bridge.uninstrument()


def test_labels_the_real_bridge_spans_without_duplicating_them(stack):
    specialist = agent([call("search"), say("done")], [search], name="specialist", emit_traces=True)
    run(agent([call("transfer_to_specialist", {}, "h")], [], name="triage", handoffs=[specialist],
              emit_traces=True))
    tools = ops(stack, "execute_tool")
    assert len(tools) == 1
    assert tools[0].instrumentation_scope.name == "opentelemetry.instrumentation.openai_agents"
    assert tools[0].attributes["trustabl.tool.side_effect"] == "read"
    assert tools[0].attributes["trustabl.tool.attempt"] == 1
    agents_ = ops(stack, "invoke_agent")
    carriers = [s for s in agents_ if "trustabl.run_id" in s.attributes]
    assert len(carriers) == 1 and carriers[0].attributes["trustabl.exit_reason"] == "final_answer"
    assert len({s.context.trace_id for s in stack.get_finished_spans()}) == 1
    handoff = [s for s in agents_ if "trustabl.handoff_id" in s.attributes]
    assert len(handoff) == 1 and handoff[0].instrumentation_scope.name.startswith("opentelemetry.")
    ours = [s for s in ops(stack, "chat") if s.instrumentation_scope.name.startswith("agent_reliability")]
    assert ours == []        # the bridge supplies chat

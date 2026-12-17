"""With-bridge scenarios (Q2c). The bridges are stand-ins with the span shapes recorded in
design note v2 appendix B; the real OpenLLMetry is exercised in test_real_bridges.py."""

import pytest
from agents import add_trace_processor

from agent_reliability_otel_instrumentation import instrument, uninstrument

from _helpers import FakeBridge, OP, agent, call, exit_reason, ops, run, run_spans, say, search

ALL_SPANS_STYLES = ["openllmetry", "openlit"]


@pytest.fixture(params=ALL_SPANS_STYLES)
def style(request):
    return request.param


@pytest.fixture
def bridged(spans, style):
    provider, exporter = spans
    add_trace_processor(FakeBridge(provider, style))
    instrument("openai_agents", tracer_provider=provider, side_effects={"search": "read"},
               bindings={"specialist": []})
    yield exporter
    uninstrument("openai_agents")


def two_agents(emit=False):
    specialist = agent([call("search"), say("answer")], [search], name="specialist", emit_traces=emit)
    return agent([call("transfer_to_specialist", {}, "h1")], [], name="triage", handoffs=[specialist],
                 emit_traces=emit)


def test_no_duplicate_spans_tool_and_agent_spans_are_the_bridges(bridged, style):
    run(two_agents())
    scopes = lambda op: {s.instrumentation_scope.name for s in ops(bridged, op)}
    bridge_scope = FakeBridge.SCOPES[style]
    assert scopes("execute_tool") == {bridge_scope}
    # invoke_agent: our run span + the bridge's per-agent spans; none created by us for agents
    agent_scopes = [s.instrumentation_scope.name for s in ops(bridged, "invoke_agent")]
    assert agent_scopes.count("agent_reliability_otel_instrumentation") == 1
    assert len(ops(bridged, "execute_tool")) == 1


def test_labels_land_on_the_bridge_tool_span(bridged):
    run(two_agents())
    (tool,) = ops(bridged, "execute_tool")
    assert tool.attributes["trustabl.tool.side_effect"] == "read"
    assert tool.attributes["trustabl.tool.attempt"] == 1
    assert "trustabl.run_id" in tool.attributes and "trustabl.tool.input_fp" in tool.attributes


def test_bridge_agent_spans_get_handoff_id_only_and_only_our_run_span_has_run_id(bridged):
    run(two_agents())
    bridge_agents = [s for s in ops(bridged, "invoke_agent")
                     if s.instrumentation_scope.name != "agent_reliability_otel_instrumentation"]
    assert bridge_agents
    for s in bridge_agents:
        assert "trustabl.run_id" not in s.attributes
        assert "trustabl.exit_reason" not in s.attributes
    with_handoff = [s for s in bridge_agents if "trustabl.handoff_id" in s.attributes]
    assert len(with_handoff) == 1                       # the receiving agent only
    # Q2(c) acceptance 3: exactly one invoke_agent span has run_id, and it has exit_reason
    carrying = [s for s in ops(bridged, "invoke_agent") if "trustabl.run_id" in s.attributes]
    assert len(carrying) == 1 and carrying[0].attributes["trustabl.exit_reason"] == "final_answer"


def test_one_trace_with_a_bridge(bridged):
    run(two_agents())
    assert len({s.context.trace_id for s in bridged.get_finished_spans()}) == 1


def test_clean_run_ends_final_answer_so_goal_abandonment_cannot_fire(bridged):
    run(two_agents())
    assert exit_reason(bridged) == "final_answer"


def test_chat_spans_not_duplicated_when_bridge_owns_them(bridged, style):
    run(two_agents(emit=True))
    chats = ops(bridged, "chat")
    ours = [s for s in chats if s.instrumentation_scope.name == "agent_reliability_otel_instrumentation"]
    assert ours == []                                   # openllmetry supplies them; openlit: auto = don't
    if style == "openllmetry":
        assert len(chats) == 3


def ping_pong():
    """Two agents handing off to each other: every turn is a chat and none is a tool call."""
    a = agent([call("transfer_to_b", {}, f"a{i}") for i in range(4)], [], name="a", emit_traces=True)
    b = agent([call("transfer_to_a", {}, f"b{i}") for i in range(4)], [], name="b", emit_traces=True)
    a.handoffs, b.handoffs = [b], [a]
    return a


def test_max_steps_with_bridge_acceptance_2(spans):
    """Acceptance 2: a run that ends max_steps with >= 4 chat spans after its last tool.
    The bridge supplies the chat spans; goal_abandonment's root is our run span alone."""
    from agents import MaxTurnsExceeded
    provider, exporter = spans
    add_trace_processor(FakeBridge(provider, "openllmetry"))
    instrument("openai_agents", tracer_provider=provider)
    try:
        with pytest.raises(MaxTurnsExceeded):
            run(ping_pong(), max_turns=5)
    finally:
        uninstrument("openai_agents")
    assert exit_reason(exporter) == "max_steps"
    chats = ops(exporter, "chat")
    assert len(chats) >= 4
    assert all(s.instrumentation_scope.name != "agent_reliability_otel_instrumentation" for s in chats)
    roots = [s for s in ops(exporter, "invoke_agent")
             if s.attributes.get("trustabl.run_id") and s.attributes.get("trustabl.exit_reason") != "final_answer"]
    assert len(roots) == 1


def test_openinference_style_current_span_is_not_labelled_we_create_our_own(spans):
    """A current span with no gen_ai.operation.name (OpenInference) is not labelable."""
    from opentelemetry import trace
    from agents import RunHooks
    provider, exporter = spans
    tracer = provider.get_tracer("openinference.instrumentation.openai_agents")

    class Bridge(__import__("agents").tracing.TracingProcessor):
        live = {}
        def on_trace_start(self, t): pass
        def on_trace_end(self, t): pass
        def on_span_start(self, span):
            if type(span.span_data).__name__ == "FunctionSpanData":
                from opentelemetry import context as c
                s = tracer.start_span(span.span_data.name, attributes={"openinference.span.kind": "TOOL"})
                self.live[span.span_id] = (s, c.attach(trace.set_span_in_context(s)))
        def on_span_end(self, span):
            e = self.live.pop(span.span_id, None)
            if e:
                from opentelemetry import context as c
                c.detach(e[1]); e[0].end()
        def shutdown(self): pass
        def force_flush(self): pass

    add_trace_processor(Bridge())
    instrument("openai_agents", tracer_provider=provider)
    try:
        run(agent([call("search"), say()], [search]))
    finally:
        uninstrument("openai_agents")
    ours = [s for s in ops(exporter, "execute_tool")]
    assert len(ours) == 1 and ours[0].instrumentation_scope.name == "agent_reliability_otel_instrumentation"
    theirs = [s for s in exporter.get_finished_spans() if s.name == "search"]
    assert theirs and all("trustabl.tool.attempt" not in s.attributes and OP not in s.attributes
                          for s in theirs)               # never write gen_ai.* on their spans
    assert ours[0].attributes["trustabl.tool.attempt"] == 1

"""One scenario per Core rule, asserting the labels each rule's YAML/SQL reads
(design note v2 appendix A; rules repo `rules/<rule>.yaml`, `translations/openlit/*.sql`)."""

import pytest
from agents import MaxTurnsExceeded, function_tool

from agent_reliability_otel_labels import Binding
from agent_reliability_otel_instrumentation import instrument, uninstrument

from _helpers import agent, call, events, exit_reason, ops, run, run_spans, say, search
from test_bridges import ping_pong


@pytest.fixture
def make(spans):
    provider, exporter = spans

    def _go(**cfg):
        instrument("openai_agents", tracer_provider=provider, **cfg)
    yield _go, exporter
    uninstrument("openai_agents")


def tools_in_order(ex):
    return sorted(ops(ex, "execute_tool"), key=lambda s: s.attributes["trustabl.step_index"])


def test_tool_loop_labels(make):
    go, ex = make
    go(side_effects={"search": "read"})
    run(agent([call("search", {"q": "same"}, f"c{i}") for i in range(3)] + [say()], [search]))
    spans = tools_in_order(ex)
    assert len(spans) == 3
    # reads: input_fp (3 identical), side_effect != pure, step_index (order), run_id (partition),
    # gen_ai.tool.name; attempt is evidence
    assert len({s.attributes["trustabl.tool.input_fp"] for s in spans}) == 1
    assert {s.attributes["trustabl.tool.side_effect"] for s in spans} == {"read"}
    assert [s.attributes["trustabl.step_index"] for s in spans] == [0, 1, 2]
    assert len({s.attributes["trustabl.run_id"] for s in spans}) == 1
    assert {s.attributes["gen_ai.tool.name"] for s in spans} == {"search"}
    assert [s.attributes["trustabl.tool.attempt"] for s in spans] == [1, 2, 3]


def test_retry_storm_labels(make):
    go, ex = make
    go()

    @function_tool
    def flaky(q: str) -> str:
        raise TimeoutError("t")

    run(agent([call("flaky", {"q": "x"}, f"c{i}") for i in range(4)] + [say()], [flaky]))
    spans = tools_in_order(ex)
    assert spans[-1].attributes["trustabl.tool.attempt"] >= 4       # query: attempt >= 4
    assert all(s.attributes["trustabl.tool.error_class"] == "timeout" for s in spans)
    assert spans[-1].attributes["gen_ai.tool.name"] == "flaky"
    assert spans[-1].attributes["trustabl.step_index"] == 3


def test_handoff_unbound_labels_fire_and_quiet_variants(make):
    go, ex = make
    go()
    def team():
        specialist = agent([say("done")], [], name="specialist")
        return agent([call("transfer_to_specialist", {}, "h1")], [], name="triage", handoffs=[specialist])

    run(team())
    (recv,) = [s for s in ops(ex, "invoke_agent") if "trustabl.handoff_id" in s.attributes]
    assert recv.attributes["gen_ai.agent.name"] == "specialist"
    assert events(recv) == []                     # no binding event on the same span: rule fires
    ex.clear()
    uninstrument("openai_agents")
    b = Binding(id="s", type="custom", sha256="00", version="1", required=False, source="entrypoint")
    go(bindings={"specialist": [b]})
    run(team())
    (recv,) = [s for s in ops(ex, "invoke_agent") if "trustabl.handoff_id" in s.attributes]
    assert [e.attributes["trustabl.policy.binding.type"] for e in events(recv)] == ["custom"]


def test_goal_abandonment_labels_no_bridge_we_supply_chat_spans(make):
    go, ex = make
    go()
    with pytest.raises(MaxTurnsExceeded):
        run(ping_pong(), max_turns=6)
    roots = [s for s in ops(ex, "invoke_agent")
             if s.attributes.get("trustabl.run_id") and s.attributes.get("trustabl.exit_reason") != "final_answer"]
    assert len(roots) == 1 and roots[0].attributes["trustabl.exit_reason"] == "max_steps"
    assert roots[0].attributes["gen_ai.agent.name"] == "a"          # evidence field
    chats = sorted(ops(ex, "chat"), key=lambda s: s.start_time)
    assert len(chats) >= 4                                          # >= 4 after the last tool
    assert not [s for s in ex.get_finished_spans() if s.name == "chat" and
                any(k.startswith("trustabl.") for k in s.attributes)]   # chat spans carry no label
    assert len({s.context.trace_id for s in ex.get_finished_spans()}) == 1


def test_goal_abandonment_chat_spans_never_mode(spans):
    provider, ex = spans
    instrument("openai_agents", tracer_provider=provider, chat_spans="never")
    try:
        with pytest.raises(MaxTurnsExceeded):
            run(ping_pong(), max_turns=6)
    finally:
        uninstrument("openai_agents")
    assert ops(ex, "chat") == []


def test_empty_retrieval_answered_labels(make):
    go, ex = make
    go(retrievals=["kb"])

    @function_tool
    def kb(q: str) -> list:
        return []

    run(agent([call("kb"), say("I found the answer")], [kb]))
    (r,) = ops(ex, "retrieval")
    assert r.attributes["trustabl.retrieval.result_count"] == 0
    assert r.attributes["trustabl.run_id"] and r.attributes["trustabl.step_index"] == 0
    assert exit_reason(ex) == "final_answer"
    assert r.context.trace_id == run_spans(ex)[0].context.trace_id        # joined by TraceId

import pytest
from agents import Agent, function_tool
from agents.testing import ScriptedModel

from agent_reliability_otel_instrumentation import instrument, uninstrument

from _helpers import agent, call, ops, run, run_spans, say, search, exit_reason, OP


@pytest.fixture
def inst(spans):
    provider, exporter = spans
    instrument("openai_agents", tracer_provider=provider,
               side_effects={"search": "read", "inner": "read"})
    yield exporter
    uninstrument("openai_agents")


def test_nested_as_tool_is_one_run_one_trace_and_labels_only_on_our_run_span(inst):
    inner = agent([call("search", cid="i1"), say("inner done")], [search], name="inner")
    outer = agent([call("inner", {"input": "go"}, cid="o1"), say("outer done")],
                  [inner.as_tool(tool_name="inner", tool_description="d")], name="outer")
    run(outer)
    finished = inst.get_finished_spans()
    assert len({s.context.trace_id for s in finished}) == 1
    (rs,) = run_spans(inst)
    assert rs.attributes["trustabl.exit_reason"] == "final_answer"
    carrying = [s for s in finished if "trustabl.run_id" in s.attributes
                and s.attributes.get(OP) == "invoke_agent"]
    assert carrying == [rs]
    assert all("trustabl.exit_reason" not in s.attributes for s in finished if s is not rs)
    # inner tool calls share the outer run's step counter and run id
    tools = sorted(ops(inst, "execute_tool"), key=lambda s: s.attributes["trustabl.step_index"])
    assert [t.attributes["gen_ai.tool.name"] for t in tools] == ["inner", "search"]
    assert [t.attributes["trustabl.step_index"] for t in tools] == [0, 1]
    assert {t.attributes["trustabl.run_id"] for t in tools} == {rs.attributes["trustabl.run_id"]}


def test_nested_max_turns_is_swallowed_by_as_tool_and_does_not_set_outer_exit(inst):
    inner = agent([call("search", cid=f"i{i}") for i in range(4)], [search], name="inner")
    outer = agent([call("inner", {"input": "go"}, cid="o1"), say("ok")],
                  [inner.as_tool(tool_name="inner", tool_description="d")], name="outer")
    run(outer)
    assert exit_reason(inst) == "final_answer"


def test_attempt_is_counted_per_tool_and_args_not_args_alone(inst):
    @function_tool
    def other(q: str) -> str:
        return "o"

    steps = [call("search", {"q": "x"}, "a"), call("other", {"q": "x"}, "b"),
             call("search", {"q": "x"}, "c"), call("search", {"q": "y"}, "d"), say()]
    run(agent(steps, [search, other]))
    got = {s.attributes["trustabl.step_index"]:
           (s.attributes["gen_ai.tool.name"], s.attributes["trustabl.tool.attempt"])
           for s in ops(inst, "execute_tool")}
    assert got == {0: ("search", 1), 1: ("other", 1), 2: ("search", 2), 3: ("search", 1)}


def test_tool_labels_and_side_effect_only_for_declared_tools(inst):
    @function_tool
    def other(q: str) -> str:
        return "o"

    run(agent([call("search", cid="a"), call("other", cid="b"), say()], [search, other]))
    by = {s.attributes["gen_ai.tool.name"]: s for s in ops(inst, "execute_tool")}
    assert by["search"].attributes["trustabl.tool.side_effect"] == "read"
    assert "trustabl.tool.side_effect" not in by["other"].attributes     # unknown, not guessed
    for s in by.values():
        assert {"trustabl.tool.input_fp", "trustabl.tool.output_fp", "trustabl.run_id"} <= set(s.attributes)


def test_user_hooks_still_run_and_come_first(inst):
    from agents import RunHooks
    order = []

    class H(RunHooks):
        async def on_tool_start(self, context, agent, tool):
            order.append(("user", len(ops(inst, "execute_tool"))))

    run(agent([call("search"), say()], [search]), hooks=H())
    assert order == [("user", 0)]
    assert len(ops(inst, "execute_tool")) == 1


def test_a_failing_hook_never_breaks_the_run(inst, monkeypatch):
    from agent_reliability_otel_instrumentation import openai_agents as mod

    def boom(*a, **k):
        raise RuntimeError("our bug")

    monkeypatch.setattr(mod, "mark_tool_span", boom)
    result = run(agent([call("search"), say("fine")], [search]))
    assert result.final_output == "fine"


def test_run_span_never_marks_itself_as_root_invocation(inst):
    run(agent([say()]))
    assert all("gen_ai.agent.invocation.root" not in s.attributes for s in inst.get_finished_spans())


def test_run_sync_reaches_one_run_span(inst):
    from agents import Runner
    Runner.run_sync(agent([say()]), "hi")
    assert len(run_spans(inst)) == 1


def test_sdk_hook_points_exist_so_error_class_cannot_silently_vanish(inst):
    """Design note v2 section 4.2: if an SDK change removes the patched function, fail loudly."""
    from agent_reliability_otel_instrumentation import OpenAIAgentsInstrumentor
    assert OpenAIAgentsInstrumentor().degraded is False

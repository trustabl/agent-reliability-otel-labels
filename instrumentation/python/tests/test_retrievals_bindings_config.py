import json

import pytest
from agents import function_tool

from agent_reliability_otel_labels import Binding
from agent_reliability_otel_instrumentation import instrument, uninstrument

from _helpers import agent, call, events, ops, run, run_spans, say, search


@function_tool
def kb(q: str) -> list:
    return []


@function_tool
def kb_dict(q: str) -> dict:
    return {"hits": [1, 2, 3]}


@function_tool
def kb_text(q: str) -> str:
    return "No results found."


@function_tool
def kb_none(q: str):
    return None


@function_tool
def kb_broken(q: str) -> list:
    raise TimeoutError("down")


def go(spans, tools, steps, **cfg):
    provider, exporter = spans
    exporter.clear()
    instrument("openai_agents", tracer_provider=provider, **cfg)
    try:
        run(agent(steps, tools))
    finally:
        uninstrument("openai_agents")
    return exporter


def retr(exporter):
    return ops(exporter, "retrieval")


# ---- retrievals= ----------------------------------------------------------------------

def test_empty_list_writes_result_count_zero_on_a_separate_retrieval_span(spans):
    ex = go(spans, [kb], [call("kb"), say()], retrievals=["kb"])
    (r,) = retr(ex)
    assert r.attributes["trustabl.retrieval.result_count"] == 0       # zero is written, not omitted
    assert r.attributes["trustabl.run_id"] and r.attributes["trustabl.step_index"] == 0
    (tool,) = ops(ex, "execute_tool")
    assert r.parent.span_id == tool.context.span_id
    assert "trustabl.retrieval.result_count" not in tool.attributes


def test_list_len_and_none_zero_and_custom_counter(spans):
    ex = go(spans, [search], [call("search"), say()], retrievals={"search": None})
    assert retr(ex)[0].attributes["trustabl.retrieval.result_count"] == 2
    ex = go(spans, [kb_none], [call("kb_none"), say()], retrievals=["kb_none"])
    assert retr(ex)[0].attributes["trustabl.retrieval.result_count"] == 0
    ex = go(spans, [kb_dict], [call("kb_dict"), say()],
            retrievals={"kb_dict": lambda out: len(out["hits"])})
    assert retr(ex)[-1].attributes["trustabl.retrieval.result_count"] == 3


def test_dict_and_string_outputs_are_unknown_no_count_written(spans):
    for tool in (kb_dict, kb_text):
        ex = go(spans, [tool], [call(tool.name), say()], retrievals=[tool.name])
        assert all("trustabl.retrieval.result_count" not in r.attributes for r in retr(ex))


def test_failed_retrieval_is_not_an_empty_one(spans):
    ex = go(spans, [kb_broken], [call("kb_broken"), say()], retrievals=["kb_broken"])
    (r,) = retr(ex)
    assert "trustabl.retrieval.result_count" not in r.attributes


def test_bad_counter_never_breaks_the_tool(spans):
    ex = go(spans, [search], [call("search"), say()], retrievals={"search": lambda o: -1})
    assert "trustabl.retrieval.result_count" not in retr(ex)[0].attributes
    ex = go(spans, [search], [call("search"), say()], retrievals={"search": lambda o: 1 / 0})
    assert "trustabl.retrieval.result_count" not in retr(ex)[0].attributes


def test_non_retrieval_tools_get_no_retrieval_span(spans):
    ex = go(spans, [search], [call("search"), say()])
    assert retr(ex) == []


@pytest.mark.parametrize("bad", [{"kb": "nope"}, {"": None}, 5])
def test_retrievals_validation(bad):
    with pytest.raises(ValueError):
        instrument("openai_agents", retrievals=bad)


# ---- bindings= ------------------------------------------------------------------------

def sbx(id="sbx-1", source="entrypoint"):
    return Binding(id=id, type="sandbox", sha256="ab" * 32, version="1", required=True, source=source)


def handoff_agents():
    specialist = agent([say("done")], [], name="specialist")
    return agent([call("transfer_to_specialist", {}, "h1")], [], name="triage", handoffs=[specialist])


def agent_spans(ex):
    return {s.attributes["gen_ai.agent.name"]: s for s in ops(ex, "invoke_agent")
            if "trustabl.run_id" not in s.attributes}


def test_bindings_land_as_events_on_the_same_span_as_handoff_id(spans):
    provider, ex = spans
    instrument("openai_agents", tracer_provider=provider, bindings={"specialist": [sbx()]})
    try:
        run(handoff_agents())
    finally:
        uninstrument("openai_agents")
    sp = agent_spans(ex)["specialist"]
    assert sp.attributes["trustabl.handoff_id"]
    (ev,) = events(sp)
    assert ev.attributes["trustabl.policy.binding.type"] == "sandbox"
    assert ev.attributes["trustabl.policy.binding.id"] == "sbx-1"
    assert "trustabl.run_id" not in sp.attributes and "trustabl.exit_reason" not in sp.attributes


def test_unbound_receiver_has_handoff_id_and_no_binding_event(spans):
    provider, ex = spans
    instrument("openai_agents", tracer_provider=provider, bindings={"triage": [sbx()]})
    try:
        run(handoff_agents())
    finally:
        uninstrument("openai_agents")
    sp = agent_spans(ex)["specialist"]
    assert "trustabl.handoff_id" in sp.attributes and events(sp) == []
    assert len(events(agent_spans(ex)["triage"])) == 1


def test_starting_agent_bindings_also_on_run_span_and_star_default(spans):
    provider, ex = spans
    instrument("openai_agents", tracer_provider=provider, bindings={"*": [sbx()]})
    try:
        run(handoff_agents())
    finally:
        uninstrument("openai_agents")
    assert len(events(run_spans(ex)[0])) == 1
    assert len(events(agent_spans(ex)["specialist"])) == 1


def test_inherit_bindings_is_opt_in_and_marks_source_inherited(spans):
    provider, ex = spans
    instrument("openai_agents", tracer_provider=provider, bindings={"triage": [sbx()]},
               inherit_bindings=True)
    try:
        run(handoff_agents())
    finally:
        uninstrument("openai_agents")
    (ev,) = events(agent_spans(ex)["specialist"])
    assert ev.attributes["trustabl.policy.binding.source"] == "inherited"


def test_bad_binding_fails_at_instrument():
    # Note: an Agent instance cannot be a dict key (the SDK dataclass is unhashable), so the
    # key is the agent's name. Differs from design note v2 section 2.3.
    bad = Binding(id="x", type="nonsense", sha256="", version="1", required=True, source="entrypoint")
    with pytest.raises(ValueError):
        instrument("openai_agents", bindings={"specialist": [bad]})
    with pytest.raises(ValueError):
        instrument("openai_agents", bindings={"specialist": ["not a binding"]})


def test_unused_binding_entry_warns_once(spans, caplog):
    provider, ex = spans
    instrument("openai_agents", tracer_provider=provider, bindings={"ghost": [sbx()]})
    try:
        run(agent([say()]))
    finally:
        uninstrument("openai_agents")
    assert any("never matched" in r.message and "ghost" in r.message for r in caplog.records)


# ---- side_effects= --------------------------------------------------------------------

def test_side_effects_bad_value_raises_at_instrument():
    with pytest.raises(ValueError, match="side_effects\\['book'\\]"):
        instrument("openai_agents", side_effects={"book": "destructive"})


@pytest.mark.parametrize("bad", [{"": "read"}, {5: "read"}, 7, ["search"]])
def test_side_effects_bad_keys_or_shape_raise(bad):
    with pytest.raises(ValueError):
        instrument("openai_agents", side_effects=bad)


def test_unknown_tool_name_warns_not_rejects(spans, caplog):
    provider, ex = spans
    instrument("openai_agents", tracer_provider=provider, side_effects={"serach": "read"})
    try:
        run(agent([call("search"), say()], [search]))
    finally:
        uninstrument("openai_agents")
    assert any("'serach'" in r.message and "did you mean 'search'" in r.message for r in caplog.records)
    (tool,) = ops(ex, "execute_tool")
    assert "trustabl.tool.side_effect" not in tool.attributes


def test_strict_turns_the_unknown_tool_warning_into_an_error(spans):
    provider, _ = spans
    instrument("openai_agents", tracer_provider=provider, side_effects={"serach": "read"}, strict=True)
    try:
        with pytest.raises(ValueError, match="serach"):
            run(agent([call("search"), say()], [search]))
    finally:
        uninstrument("openai_agents")


def test_side_effects_loaded_from_file(spans, tmp_path):
    f = tmp_path / "side-effects.json"
    f.write_text(json.dumps({"version": 1, "tools": {"search": "irreversible"}}))
    provider, ex = spans
    instrument("openai_agents", tracer_provider=provider, side_effects=str(f))
    try:
        run(agent([call("search"), say()], [search]))
    finally:
        uninstrument("openai_agents")
    (tool,) = ops(ex, "execute_tool")
    assert tool.attributes["trustabl.tool.side_effect"] == "irreversible"
    instrument("openai_agents", side_effects=f)          # PathLike also accepted
    uninstrument("openai_agents")


@pytest.mark.parametrize("content", [
    "not json", json.dumps({"tools": {"a": "read"}}), json.dumps({"version": 2, "tools": {}}),
    json.dumps({"version": 1, "tools": {"a": "unknown"}}), json.dumps({"version": 1, "tools": []}),
])
def test_side_effects_bad_file_raises(tmp_path, content):
    f = tmp_path / "s.json"
    f.write_text(content)
    with pytest.raises(ValueError):
        instrument("openai_agents", side_effects=str(f))


def test_side_effects_missing_file_raises(tmp_path):
    with pytest.raises(ValueError, match="cannot read"):
        instrument("openai_agents", side_effects=str(tmp_path / "nope.json"))


def test_unknown_framework_and_chat_mode():
    with pytest.raises(ValueError):
        instrument("langchain")
    with pytest.raises(ValueError):
        instrument("openai_agents", chat_spans="sometimes")


def test_as_tool_agent_key_uses_the_framework_tool_name(spans):
    provider, ex = spans
    instrument("openai_agents", tracer_provider=provider, side_effects={"inner": "write"})
    try:
        inner = agent([say("x")], [], name="inner")
        run(agent([call("inner", {"input": "go"}), say()], [inner.as_tool(tool_name=None, tool_description="d")]))
    finally:
        uninstrument("openai_agents")
    (tool,) = ops(ex, "execute_tool")
    assert tool.attributes["trustabl.tool.side_effect"] == "write"

"""The names check: every key the instrumentor writes is in spec/keys.json."""

import json
import pathlib

import pytest
from agents import function_tool

from agent_reliability_otel_labels import Binding
from agent_reliability_otel_instrumentation import instrument, uninstrument

from _helpers import agent, call, run, say, search
from test_bridges import ping_pong

MANIFEST = json.loads((pathlib.Path(__file__).resolve().parents[3] / "spec" / "keys.json").read_text())
DECLARED = set(MANIFEST["attributes"]) | set(MANIFEST["event_attributes"]) | {MANIFEST["events"]["policy_binding"]}
# Attributes on spans WE create (not labels on someone else's span): GenAI semantic conventions.
OWN_SPAN_GEN_AI = {"gen_ai.operation.name", "gen_ai.agent.name", "gen_ai.tool.name", "gen_ai.request.model"}


def test_every_key_written_is_in_the_manifest(spans):
    provider, ex = spans
    b = Binding(id="s", type="sandbox", sha256="00", version="1", required=True, source="entrypoint")

    @function_tool
    def kb(q: str) -> list:
        return []

    @function_tool
    def boom(q: str) -> str:
        raise TimeoutError()

    instrument("openai_agents", tracer_provider=provider, side_effects={"search": "read", "kb": "read"},
               retrievals=["kb"], bindings={"*": [b]})
    try:
        spec = agent([say("s")], [], name="specialist")
        run(agent([call("search", cid="1"), call("kb", cid="2"), call("boom", cid="3"),
                   call("transfer_to_specialist", {}, "4")], [search, kb, boom], handoffs=[spec]))
        with pytest.raises(Exception):
            run(ping_pong(), max_turns=4)
    finally:
        uninstrument("openai_agents")
    written, bad = set(), []
    for s in ex.get_finished_spans():
        for k in list(s.attributes) + [k for e in s.events for k in e.attributes]:
            written.add(k)
            if k.startswith("trustabl."):
                if k not in DECLARED:
                    bad.append(k)
            elif k not in OWN_SPAN_GEN_AI:
                bad.append(k)
    assert not bad, bad
    assert {"trustabl.run_id", "trustabl.exit_reason", "trustabl.tool.attempt",
            "trustabl.retrieval.result_count", "trustabl.handoff_id",
            "trustabl.policy.binding.type"} <= written

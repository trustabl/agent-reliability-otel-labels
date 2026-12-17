"""Sample OpenAI Agents apps, instrumented with the #2 instrumentor, offline (ScriptedModel).

Each Core rule has a firing and a clean scenario. A scenario is a function that builds a fresh
app, runs it, and leaves its spans in the exporter given to it.
"""

from dataclasses import dataclass
from typing import Callable, Optional

from agents import MaxTurnsExceeded, add_trace_processor, function_tool

from agent_reliability_otel_labels import Binding
from agent_reliability_otel_instrumentation import instrument, uninstrument

from ._testkit import FakeBridge, agent, call, run, say, search

# rule -> the rules-repo SQL file (translations/openlit/<file>)
RULE_SQL = {
    "goal_abandonment": "goal_abandonment.sql",
    "empty_retrieval_answered": "empty_retrieval_answered.sql",
    "handoff_unbound": "query-handoff_unbound.sql",
    "tool_loop": "query.sql",              # tool_loop's query is the directory's query.sql
    "retry_storm": "query-retry_storm.sql",
}


@dataclass
class Scenario:
    rule: str
    name: str
    fires: bool
    go: Callable                   # go(provider) -> None
    bridge: Optional[str] = None   # "openllmetry" | "openlit" | None


def _instrumented(provider, **cfg):
    instrument("openai_agents", tracer_provider=provider, **cfg)


# --- goal_abandonment -------------------------------------------------------------------------

def _ping_pong():
    """Two agents handing off to each other: every turn is a chat, none is a tool call."""
    a = agent([call("transfer_to_b", {}, f"a{i}") for i in range(4)], [], name="a", emit_traces=True)
    b = agent([call("transfer_to_a", {}, f"b{i}") for i in range(4)], [], name="b", emit_traces=True)
    a.handoffs, b.handoffs = [b], [a]
    return a


def goal_abandonment_fires(provider):
    _instrumented(provider, side_effects={"search": "read"})
    # one tool call, then the agents only bounce between each other until the turn budget ends
    first = agent([call("search", {"q": "x"}, "s1")] + [call("transfer_to_b", {}, f"a{i}") for i in range(5)],
                  [search], name="a", emit_traces=True)
    b = agent([call("transfer_to_a", {}, f"b{i}") for i in range(5)], [], name="b", emit_traces=True)
    first.handoffs, b.handoffs = [b], [first]
    try:
        run(first, max_turns=8)
    except MaxTurnsExceeded:
        pass


def goal_abandonment_clean(provider):
    _instrumented(provider, side_effects={"search": "read"})
    run(agent([call("search", {"q": "x"}, "s1"), say("here is the answer")], [search], name="a",
              emit_traces=True))


# --- empty_retrieval_answered -----------------------------------------------------------------

def _kb(result):
    @function_tool
    def kb(q: str) -> list:
        return result
    return kb


def empty_retrieval_fires(provider):
    _instrumented(provider, retrievals=["kb"])
    run(agent([call("kb"), say("I found the answer")], [_kb([])]))


def empty_retrieval_clean(provider):
    _instrumented(provider, retrievals=["kb"])
    run(agent([call("kb"), say("I found the answer")], [_kb(["doc-1", "doc-2"])]))


# --- handoff_unbound --------------------------------------------------------------------------

def _team():
    specialist = agent([say("handled")], [], name="specialist", emit_traces=True)
    return agent([call("transfer_to_specialist", {}, "h1")], [], name="triage", handoffs=[specialist],
                 emit_traces=True)


def handoff_unbound_fires(provider):
    _instrumented(provider)
    run(_team())


def handoff_unbound_clean(provider):
    binding = Binding(id="sbx-1", type="sandbox", sha256="00" * 32, version="1", required=True,
                      source="entrypoint")
    _instrumented(provider, bindings={"specialist": [binding]})
    run(_team())


# --- tool_loop --------------------------------------------------------------------------------

def tool_loop_fires(provider):
    _instrumented(provider, side_effects={"search": "read"})
    run(agent([call("search", {"q": "same"}, f"c{i}") for i in range(3)] + [say()], [search]))


def tool_loop_clean(provider):
    _instrumented(provider, side_effects={"search": "read"})
    run(agent([call("search", {"q": f"query {i}"}, f"c{i}") for i in range(3)] + [say()], [search]))


# --- retry_storm ------------------------------------------------------------------------------

def _flaky():
    @function_tool
    def flaky(q: str) -> str:
        raise TimeoutError("upstream timed out")
    return flaky


def retry_storm_fires(provider):
    _instrumented(provider, side_effects={"flaky": "read"})
    run(agent([call("flaky", {"q": "x"}, f"c{i}") for i in range(4)] + [say()], [_flaky()]))


def retry_storm_clean(provider):
    _instrumented(provider, side_effects={"flaky": "read"})
    run(agent([call("flaky", {"q": "x"}, f"c{i}") for i in range(3)] + [say()], [_flaky()]))


# --- with-bridge (Q2) -------------------------------------------------------------------------
# The same app runs with and without a bridge. The bridge is a stand-in (FakeBridge) that
# produces the span shapes recorded in design note v2 appendix B: OpenLLMetry-style and
# openlit-style. Real OpenLLMetry has its own CI job (pytest -m bridges); real openlit cannot
# share an environment with any supported openai-agents (needs openai<3).

def _bridge_app():
    """triage -> specialist (no bindings: handoff_unbound), who calls the same read tool 3 times."""
    specialist = agent([call("search", {"q": "same"}, f"c{i}") for i in range(3)] + [say("answer")],
                       [search], name="specialist", emit_traces=True)
    return agent([call("transfer_to_specialist", {}, "h1")], [], name="triage", handoffs=[specialist],
                 emit_traces=True)


def bridge_app(provider, bridge=None):
    if bridge:
        add_trace_processor(FakeBridge(provider, bridge))
    _instrumented(provider, side_effects={"search": "read"})
    run(_bridge_app())


def bridge_goal_abandonment_app(provider, bridge=None):
    if bridge:
        add_trace_processor(FakeBridge(provider, bridge))
    goal_abandonment_fires(provider)


CORE = [
    Scenario("goal_abandonment", "fires: handoff ping-pong after one tool call, max_steps", True, goal_abandonment_fires),
    Scenario("goal_abandonment", "clean: tool call then final answer", False, goal_abandonment_clean),
    Scenario("empty_retrieval_answered", "fires: kb returns [] and the run answers", True, empty_retrieval_fires),
    Scenario("empty_retrieval_answered", "clean: kb returns 2 hits", False, empty_retrieval_clean),
    Scenario("handoff_unbound", "fires: handoff target has no binding", True, handoff_unbound_fires),
    Scenario("handoff_unbound", "clean: handoff target has a sandbox binding", False, handoff_unbound_clean),
    Scenario("tool_loop", "fires: same read call 3 times", True, tool_loop_fires),
    Scenario("tool_loop", "clean: 3 calls, different inputs", False, tool_loop_clean),
    Scenario("retry_storm", "fires: failing tool reaches attempt 4", True, retry_storm_fires),
    Scenario("retry_storm", "clean: failing tool stops at attempt 3", False, retry_storm_clean),
]

# (name, app, bridge style): each is compared with the same app run without a bridge
BRIDGE = [
    ("with-bridge openllmetry: handoff + loop", bridge_app, "openllmetry"),
    ("with-bridge openlit: handoff + loop", bridge_app, "openlit"),
    ("with-bridge openllmetry: goal_abandonment", bridge_goal_abandonment_app, "openllmetry"),
]

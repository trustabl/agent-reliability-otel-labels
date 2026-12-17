"""Run scenarios: capture spans -> convert -> chdb -> rule SQL -> compare with expectation."""

from dataclasses import dataclass, field
from typing import List

from agent_reliability_otel_instrumentation import uninstrument

from . import scenarios as sc
from .capture import new_capture, offline
from .chdb_load import Table
from .convert import span_to_row

# columns that differ between two runs of the same app (random ids), dropped when comparing findings
_VOLATILE = {"TraceId", "SpanId", "run_id", "handoff_id"}


@dataclass
class Result:
    rule: str
    scenario: str
    expected: str
    actual: str
    ok: bool
    detail: List[str] = field(default_factory=list)


def capture(app, *args, **kw):
    """Run an app offline and return the spans it produced, as otel_traces rows."""
    provider, exporter = new_capture()
    with offline():
        try:
            app(provider, *args, **kw)
        finally:
            uninstrument("openai_agents")
    spans = exporter.get_finished_spans()
    return spans, [span_to_row(s) for s in spans]


def findings(rows, rule):
    t = Table()
    try:
        t.load(rows)
        return t.run_rule(sc.RULE_SQL[rule])
    finally:
        t.close()


def _count(n):
    return "fires" if n else "silent"


def run_core(s):
    spans, rows = capture(s.go)
    got = findings(rows, s.rule)
    expected = "fires" if s.fires else "silent"
    return Result(s.rule, s.name, expected, _count(len(got)) + (f" ({len(got)})" if got else ""),
                  bool(got) == s.fires, [f"{len(rows)} spans"])


def _stable(found):
    return sorted(tuple(sorted((k, str(v)) for k, v in r.items() if k not in _VOLATILE)) for r in found)


def _dupes(rows):
    t = Table()
    try:
        t.load(rows)
        (r,) = t.query("SELECT count() AS n, uniqExact(TraceId, SpanId) AS u, uniqExact(TraceId) AS traces "
                       "FROM otel.otel_traces")
        return r
    finally:
        t.close()


def run_bridge(name, app, style):
    base_spans, base_rows = capture(app)
    spans, rows = capture(app, bridge=style)
    problems = []

    d = _dupes(rows)
    if d["n"] != d["u"]:
        problems.append(f"duplicate (TraceId, SpanId) rows: {d['n']} rows, {d['u']} distinct")
    if d["traces"] != 1:
        problems.append(f"{d['traces']} traces, expected 1")

    def op_count(ss, op):
        return len([x for x in ss if x.attributes.get("gen_ai.operation.name") == op])

    # one span per tool call: the bridge's spans are labelled, none is added on top
    b, w = op_count(base_spans, "execute_tool"), op_count(spans, "execute_tool")
    if b != w:
        problems.append(f"execute_tool spans: {b} without bridge, {w} with bridge")
    # agents: the bridge makes one span per SDK agent span (it can see a turn that the hooks never
    # reach, such as the one that trips max_turns, so raw counts may differ by design); the
    # instrumentor adds exactly one invoke_agent span (the run span) and no tool or chat spans
    mine = [x for x in spans if x.instrumentation_scope.name == "agent_reliability_otel_instrumentation"]
    ours = {op: [x for x in mine if x.attributes.get("gen_ai.operation.name") == op]
            for op in ("invoke_agent", "execute_tool", "chat")}
    if len(ours["invoke_agent"]) != 1 or ours["execute_tool"] or ours["chat"]:
        problems.append("instrumentor spans beside the bridge: "
                        + ", ".join(f"{k}={len(v)}" for k, v in ours.items()) + " (want invoke_agent=1 only)")

    rules = ["goal_abandonment"] if "goal_abandonment" in name else ["handoff_unbound", "tool_loop"]
    lines = []
    for rule in rules:
        a, b = _stable(findings(base_rows, rule)), _stable(findings(rows, rule))
        lines.append(f"{rule}: {len(a)}/{len(b)}")
        if not a:
            problems.append(f"{rule}: expected to fire without the bridge, it did not")
        if a != b:
            problems.append(f"{rule}: findings differ with bridge: {a} vs {b}")
    return Result("+".join(rules), name, "same findings, no duplicates",
                  "match" if not problems else "MISMATCH", not problems,
                  [f"findings no-bridge/bridge: {', '.join(lines)}"] + problems)


def run_all():
    out = [run_core(s) for s in sc.CORE]
    out += [run_bridge(*b) for b in sc.BRIDGE]
    return out


def table(results):
    head = ("rule", "scenario", "expected", "actual", "result")
    rows = [head] + [(r.rule, r.scenario, r.expected, r.actual, "PASS" if r.ok else "FAIL") for r in results]
    w = [max(len(str(r[i])) for r in rows) for i in range(5)]
    lines = ["  ".join(str(c).ljust(w[i]) for i, c in enumerate(r)).rstrip() for r in rows]
    lines.insert(1, "  ".join("-" * x for x in w))
    return "\n".join(lines)

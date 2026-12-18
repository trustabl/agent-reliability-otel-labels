"""Trace context at a hop: what the caller's request to an MCP server,
integration platform or gateway carried, and to what kind of hop.

Strands harness-sdk #6598 put the context in the tool's arguments;
OpenLLMetry #4809 sent none; Workato reads only its own header.
"""

import json
import pathlib

import pytest
from opentelemetry import trace

from agent_reliability_otel_labels import keys, mark_trace_context

MANIFEST = pathlib.Path(__file__).resolve().parents[2] / "spec" / "keys.json"
HOP, CARRIER = "trustabl.trace_context.hop", "trustabl.trace_context.carrier"
#: D8, highest first.
_PRECEDENCE = ["tool_arguments", "mcp_meta", "vendor_header", "http_header", "none"]


def _after(tracing, *calls):
    tracer, exporter = tracing
    with tracer.start_as_current_span("tools/call search") as span:
        for hop, carrier in calls:
            mark_trace_context(span, hop=hop, carrier=carrier)
    spans = exporter.get_finished_spans()
    assert len(spans) == 1
    a = spans[0].attributes
    return a.get(HOP), a.get(CARRIER)


class _OpaqueSpan:
    """A recording span that does not expose its attributes."""

    def __init__(self):
        self.written = {}

    def is_recording(self):
        return True

    def set_attributes(self, attributes):
        self.written.update(attributes)


def test_writes_both_trace_context_labels(tracing):
    assert _after(tracing, ("mcp_server", "mcp_meta")) == ("mcp_server", "mcp_meta")


@pytest.mark.parametrize("field,value", [
    ("hop", "mcp"), ("hop", "MCP_SERVER"), ("carrier", "traceparent"), ("carrier", "w3c_traceparent"),
    ("hop", None), ("carrier", None), ("hop", ["mcp_server"]), ("carrier", {}),
])
def test_rejects_an_invalid_trace_context_value(tracing, field, value):
    tracer, exporter = tracing
    args = {"hop": "mcp_server", "carrier": "mcp_meta", field: value}
    with tracer.start_as_current_span("tools/call search") as span:
        with pytest.raises(ValueError, match=f"trace context {field}"):
            mark_trace_context(span, **args)
    attrs = exporter.get_finished_spans()[0].attributes
    assert not any(k.startswith("trustabl.trace_context.") for k in attrs)


def test_a_misplaced_carrier_sticks_on_one_span(tracing):
    got = _after(tracing, ("mcp_server", "tool_arguments"), ("mcp_server", "mcp_meta"))
    assert got == ("mcp_server", "tool_arguments")


def test_a_sent_carrier_replaces_none(tracing):
    assert _after(tracing, ("gateway", "none"), ("gateway", "http_header")) == ("gateway", "http_header")


@pytest.mark.parametrize("hop,own", [("mcp_server", "mcp_meta"), ("integration_platform", "vendor_header")])
def test_the_hops_own_carrier_wins_among_sent_ones(tracing, hop, own):
    assert _after(tracing, (hop, "http_header"), (hop, own)) == (hop, own)


def test_a_call_for_another_hop_keeps_the_misplaced_carrier(tracing):
    got = _after(tracing, ("mcp_server", "tool_arguments"), ("gateway", "http_header"))
    assert got == ("other", "tool_arguments")


def test_differing_hops_on_one_span_become_other(tracing):
    got = _after(tracing, ("mcp_server", "mcp_meta"), ("gateway", "http_header"), ("mcp_server", "mcp_meta"))
    assert got == ("other", "mcp_meta")


def test_trace_context_merge_does_not_depend_on_call_order(tracing):
    tracer, _ = tracing
    calls = [(h, c) for h in sorted(keys.TRACE_CONTEXT_HOPS) for c in sorted(keys.TRACE_CONTEXT_CARRIERS)]

    def merged(first, second):
        with tracer.start_as_current_span("tools/call search") as span:
            for hop, carrier in (first, second):
                mark_trace_context(span, hop=hop, carrier=carrier)
            return span.attributes[HOP], span.attributes[CARRIER]

    for a in calls:
        for b in calls:
            want = (a[0] if a[0] == b[0] else "other", min(a[1], b[1], key=_PRECEDENCE.index))
            assert merged(a, b) == want == merged(b, a), (a, b)


@pytest.mark.parametrize("earlier_hop,earlier_carrier", [
    (["gateway"], ["tool_arguments"]), ("kong", "w3c_traceparent"),
])
def test_a_wrong_type_earlier_carrier_is_ignored(tracing, earlier_hop, earlier_carrier):
    """An earlier value that is not one of the strings counts as absent."""
    tracer, exporter = tracing
    with tracer.start_as_current_span("tools/call search") as span:
        span.set_attributes({HOP: earlier_hop, CARRIER: earlier_carrier})
        mark_trace_context(span, hop="mcp_server", carrier="mcp_meta")
    a = exporter.get_finished_spans()[0].attributes
    assert (a[HOP], a[CARRIER]) == ("mcp_server", "mcp_meta")


def test_an_unreadable_span_takes_each_trace_context_call_as_given():
    span = _OpaqueSpan()
    mark_trace_context(span, hop="mcp_server", carrier="tool_arguments")
    mark_trace_context(span, hop="gateway", carrier="none")
    assert span.written == {HOP: "gateway", CARRIER: "none"}


def test_no_active_span_is_a_silent_no_op():
    mark_trace_context(None, hop="mcp_server", carrier="none")


def test_trace_context_is_a_no_op_on_a_non_recording_span_even_with_bad_input():
    written = []

    class _Spy(trace.NonRecordingSpan):
        def set_attributes(self, attributes):
            written.append(attributes)

        def set_attribute(self, key, value):
            written.append({key: value})

    mark_trace_context(_Spy(trace.INVALID_SPAN_CONTEXT), hop="mcp", carrier=["none"])
    assert written == []


def test_trace_context_group_in_the_manifest_matches_the_keys_module():
    m = json.loads(MANIFEST.read_text())
    group = m["trace_context"]["attributes"]
    assert group == [keys.TRACE_CONTEXT_HOP, keys.TRACE_CONTEXT_CARRIER]
    assert set(group) <= set(m["attributes"])
    assert {v for k, v in vars(keys).items() if k.startswith("TRACE_CONTEXT_") and isinstance(v, str)} == set(group)

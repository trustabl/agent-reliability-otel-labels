"""Stop Everywhere labels. Same invariants as the other helpers: absent beats
wrong, bad input is rejected only when tracing is on, and no content reaches a
span. Also pins the enums to spec/keys.json."""

import json
import pathlib

import pytest
from opentelemetry import trace

from agent_reliability_otel_labels import (
    keys, mark_stop_command, mark_stop_pep, mark_stop_residual, mark_stop_resumed,
)

MANIFEST = pathlib.Path(__file__).resolve().parents[2] / "spec" / "keys.json"
SECRET = "patient Jane Doe, SSN 123-45-6789"


def _attrs(exporter):
    spans = exporter.get_finished_spans()
    assert len(spans) == 1
    return spans[0].attributes


def test_stop_command_labels(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("stop_everywhere") as span:
        mark_stop_command(span, command_id="stp_01", scope="class", reversible=True,
                          agent_id="agent-7", duration_s=4.25)
    a = _attrs(exporter)
    assert a["trustabl.stop.command_id"] == "stp_01"
    assert a["trustabl.stop.scope"] == "class"
    assert a["trustabl.stop.reversible"] is True
    assert a["trustabl.stop.duration_s"] == 4.25
    assert a["gen_ai.agent.id"] == "agent-7"
    assert "trustabl.pep" not in a  # the command span is the overall one


def test_stop_command_omits_what_was_not_given(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("stop_everywhere") as span:
        mark_stop_command(span, command_id="stp_01", scope="instance")
    a = _attrs(exporter)
    for k in ("trustabl.stop.reversible", "trustabl.stop.duration_s", "gen_ai.agent.id"):
        assert k not in a


def test_reversible_false_is_a_real_answer(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("stop_everywhere") as span:
        mark_stop_command(span, command_id="stp_01", scope="owner", reversible=False)
    assert _attrs(exporter)["trustabl.stop.reversible"] is False


def test_stop_pep_labels(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("stop_pep") as span:
        mark_stop_pep(span, command_id="stp_01", pep="hooks", status="pending",
                      reason="offline", agent_id="agent-7", duration_s=0)
    a = _attrs(exporter)
    assert a["trustabl.pep"] == "hooks"
    assert a["trustabl.stop.pep_status"] == "pending"
    assert a["trustabl.stop.pep_reason"] == "offline"
    assert a["trustabl.stop.duration_s"] == 0.0  # zero seconds is a real observation


def test_acked_pep_has_no_reason(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("stop_pep") as span:
        with pytest.raises(ValueError):
            mark_stop_pep(span, command_id="stp_01", pep="gateway", status="acked",
                          reason="error")
    assert "trustabl.stop.pep_reason" not in _attrs(exporter)


@pytest.mark.parametrize("kw", [
    {"command_id": ""}, {"command_id": None}, {"pep": "firewall"}, {"status": "stopped"},
    {"reason": "slow"}, {"duration_s": -1}, {"duration_s": True}, {"duration_s": float("nan")},
    {"duration_s": "3"}, {"agent_id": ""},
])
def test_stop_pep_rejects_bad_input_and_writes_nothing(tracing, kw):
    tracer, exporter = tracing
    args = dict(command_id="stp_01", pep="gateway", status="failed", reason="error")
    args.update(kw)
    with tracer.start_as_current_span("stop_pep") as span:
        with pytest.raises(ValueError):
            mark_stop_pep(span, **args)
    assert "trustabl.stop.command_id" not in _attrs(exporter)


@pytest.mark.parametrize("kw", [
    {"scope": "fleet"}, {"command_id": ""}, {"reversible": "yes"}, {"duration_s": -0.1},
])
def test_stop_command_rejects_bad_input(tracing, kw):
    tracer, _ = tracing
    args = dict(command_id="stp_01", scope="instance")
    args.update(kw)
    with tracer.start_as_current_span("stop_everywhere") as span:
        with pytest.raises(ValueError):
            mark_stop_command(span, **args)


def test_residual_and_resumed_flags(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("execute_tool") as span:
        mark_stop_residual(span, command_id="stp_01", agent_id="agent-7")
    a = _attrs(exporter)
    assert a["trustabl.stop.residual_activity"] is True
    assert a["trustabl.stop.command_id"] == "stp_01"
    exporter.clear()
    with tracer.start_as_current_span("resume") as span:
        mark_stop_resumed(span, command_id="stp_01")
    assert _attrs(exporter)["trustabl.stop.resumed"] is True


def test_every_pep_status_and_scope_is_accepted(tracing):
    tracer, exporter = tracing
    for scope in sorted(keys.STOP_SCOPES):
        for status in sorted(keys.STOP_PEP_STATUSES):
            with tracer.start_as_current_span("s") as span:
                mark_stop_command(span, command_id="c", scope=scope)
                mark_stop_pep(span, command_id="c", pep="openshell", status=status)
    assert len(exporter.get_finished_spans()) == 9


def test_no_op_on_a_non_recording_span_even_with_bad_input():
    span = trace.NonRecordingSpan(trace.INVALID_SPAN_CONTEXT)
    mark_stop_command(span, command_id="", scope="nope")
    mark_stop_pep(span, command_id="", pep="nope", status="nope", duration_s=-1)
    mark_stop_residual(span, command_id="")
    mark_stop_resumed(span, command_id="")
    mark_stop_pep(None, command_id="", pep="nope", status="nope")


def test_ids_and_enums_only_no_content_and_bounded(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("stop_pep") as span:
        mark_stop_pep(span, command_id="stp_01", pep="okta", status="failed",
                      reason="error", agent_id="agent-7", duration_s=1.5)
    a = _attrs(exporter)
    assert SECRET not in json.dumps(dict(a), default=str)
    for k, v in a.items():
        if isinstance(v, str):
            assert len(v) <= 64, f"{k} is unbounded"


def test_stop_enums_match_the_manifest():
    m = json.loads(MANIFEST.read_text())["enums"]
    assert set(m["stop_scope"]) == set(keys.STOP_SCOPES)
    assert set(m["stop_pep_status"]) == set(keys.STOP_PEP_STATUSES)
    assert set(m["pep"]) == set(keys.PEPS)
    assert set(m["stop_pep_reason"]) == set(keys.STOP_PEP_REASONS)


def test_collection_names_are_exact():
    """Section 2.7 of the Complete Collection. Do not rename."""
    assert keys.STOP_COMMAND_ID == "trustabl.stop.command_id"
    assert keys.STOP_SCOPE == "trustabl.stop.scope"
    assert keys.STOP_PEP_STATUS == "trustabl.stop.pep_status"
    assert keys.STOP_REVERSIBLE == "trustabl.stop.reversible"
    assert keys.PEP == "trustabl.pep"
    assert {"instance", "class", "owner"} == set(keys.STOP_SCOPES)
    assert {"acked", "failed", "pending"} == set(keys.STOP_PEP_STATUSES)
    assert {"openshell", "strands_box", "mxc", "hypershield", "gateway", "opa"} <= set(keys.PEPS)

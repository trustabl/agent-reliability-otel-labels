"""CoT Evidence, Digital Twin, Template, Data-Aware and Handshake labels. Same invariants as the
other helpers: absent beats wrong, bad input is rejected only when tracing is on, no content
reaches a span. Also pins the enums and the feature groups to spec/keys.json."""

import json
import pathlib
import re

import pytest
from opentelemetry import trace

from agent_reliability_otel_labels import (
    canonical_fp, keys, mark_attestation, mark_cot_evidence, mark_data_policy, mark_digital_twin,
    mark_template_binding,
)

MANIFEST = pathlib.Path(__file__).resolve().parents[2] / "spec" / "keys.json"
SECRET = "patient Jane Doe, SSN 123-45-6789"
H = "ab" * 32


def _attrs(exporter):
    spans = exporter.get_finished_spans()
    assert len(spans) == 1
    return spans[0].attributes


def test_cot_evidence_labels(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("interrogate") as span:
        mark_cot_evidence(span, present=True, faithfulness_score=0.42,
                          causal_load_bearing_pct=18, early_answer=False, verifier_result="fail",
                          finding_id="ebte_01", risk_annotation="authority_leakage",
                          agent_id="agent-7")
    a = _attrs(exporter)
    assert a["trustabl.cot.present"] is True
    assert a["trustabl.cot.faithfulness_score"] == 0.42
    assert a["trustabl.cot.causal_load_bearing_pct"] == 18
    assert a["trustabl.cot.early_answer"] is False  # False is a real answer
    assert a["trustabl.cot.verifier_result"] == "fail"
    assert a["trustabl.ebte.finding_id"] == "ebte_01"
    assert a["trustabl.composition_risk.annotation"] == "authority_leakage"
    assert a["gen_ai.agent.id"] == "agent-7"


def test_digital_twin_labels(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("twin") as span:
        mark_digital_twin(span, run_id="twin_01", expansion_count=0, utility_delta_pct=-7,
                          rsi_iteration=4, rsi_accepted=True, agent_id="agent-7")
    a = _attrs(exporter)
    assert a["trustabl.twin.run_id"] == "twin_01"
    assert a["trustabl.twin.expansion_count"] == 0  # zero is a real answer
    assert a["trustabl.twin.utility_delta_pct"] == -7  # the task got worse
    assert a["trustabl.rsi.iteration"] == 4
    assert a["trustabl.rsi.accepted"] is True


def test_template_binding_labels(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("bind") as span:
        mark_template_binding(span, template_id="tpl_01", version="v3", specialization_hash=H,
                              build_time=False, exception_clause_id="exc_01", agent_id="agent-7")
    a = _attrs(exporter)
    assert a["trustabl.template.id"] == "tpl_01"
    assert a["trustabl.template.version"] == "v3"
    assert a["trustabl.specialization.hash"] == H
    assert a["trustabl.specialization.build_time"] is False
    assert a["trustabl.exception.clause_id"] == "exc_01"


def test_data_policy_labels(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("dlp") as span:
        mark_data_policy(span, detected_entity="US_SSN", action="mask",
                         routing_target="local_model", confidence=0.91, source="presidio",
                         agent_id="agent-7")
    a = _attrs(exporter)
    assert a["trustabl.data.detected_entity"] == "US_SSN"
    assert a["trustabl.data.action"] == "mask"
    assert a["trustabl.data.routing_target"] == "local_model"
    assert a["trustabl.data.confidence"] == 0.91
    assert a["trustabl.data.source"] == "presidio"


def test_attestation_labels(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("handshake") as span:
        mark_attestation(span, jti="jti_01", constraints_hash=H, handoff_mode="threshold",
                         good_citizen_policy_hash=H, confirmation_hitl=True, agent_id="agent-7")
    a = _attrs(exporter)
    assert a["trustabl.attestation.jti"] == "jti_01"
    assert a["trustabl.attestation.constraints_hash"] == H
    assert a["trustabl.handoff.mode"] == "threshold"
    assert a["trustabl.good_citizen.policy_hash"] == H
    assert a["trustabl.confirmation.hitl"] is True


def test_evidence_helpers_omit_what_was_not_given(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("x") as span:
        mark_cot_evidence(span, faithfulness_score=0)
    assert dict(_attrs(exporter)) == {"trustabl.cot.faithfulness_score": 0}


def test_data_entity_takes_a_standard_class_and_never_a_value(tracing):
    tracer, exporter = tracing
    for ok in ("US_SSN", "EMAIL_ADDRESS"):
        with tracer.start_as_current_span("ok") as span:
            mark_data_policy(span, detected_entity=ok)
    assert [s.attributes["trustabl.data.detected_entity"]
            for s in exporter.get_finished_spans()] == ["US_SSN", "EMAIL_ADDRESS"]
    for bad in ("123-45-6789", "Jane Doe", "us_ssn", "", 7, "custom:Project-Phoenix",
                "custom:" + "ab" * 8):
        with tracer.start_as_current_span("bad") as span:
            with pytest.raises(ValueError):
                mark_data_policy(span, detected_entity=bad)


def test_a_raw_custom_entity_name_is_never_written(tracing):
    tracer, exporter = tracing
    for name in ("Project-Phoenix", "Project Phoenix", "x" * 500):
        with tracer.start_as_current_span("c") as span:
            mark_data_policy(span, custom_entity=name, action="block")
    for s in exporter.get_finished_spans():
        value = s.attributes["trustabl.data.detected_entity"]
        assert re.fullmatch(r"custom:[0-9a-f]{16}", value)
        assert "Phoenix" not in json.dumps(dict(s.attributes))
        assert "xxxx" not in json.dumps(dict(s.attributes))


def test_the_same_custom_entity_name_gives_the_same_value(tracing):
    tracer, exporter = tracing
    for name in ("Project-Phoenix", "Project-Phoenix", "Project-Griffin"):
        with tracer.start_as_current_span("c") as span:
            mark_data_policy(span, custom_entity=name)
    a, b, c = [s.attributes["trustabl.data.detected_entity"]
               for s in exporter.get_finished_spans()]
    assert a == b != c
    assert a == "custom:" + canonical_fp("Project-Phoenix")


def test_a_custom_entity_needs_a_name_and_excludes_a_standard_class(tracing):
    tracer, exporter = tracing
    for kw in ({"custom_entity": ""}, {"custom_entity": 7},
               {"custom_entity": "Phoenix", "detected_entity": "US_SSN"}):
        with tracer.start_as_current_span("x") as span:
            with pytest.raises(ValueError):
                mark_data_policy(span, **kw)
    assert all(not s.attributes for s in exporter.get_finished_spans())


CALLS = [
    (mark_cot_evidence, {"present": True}),
    (mark_digital_twin, {"run_id": "twin_01"}),
    (mark_template_binding, {"template_id": "tpl_01"}),
    (mark_data_policy, {"action": "block"}),
    (mark_attestation, {"jti": "jti_01"}),
]


@pytest.mark.parametrize("fn,args", CALLS)
def test_evidence_helpers_no_op_without_a_recording_span(fn, args):
    fn(None, **args)
    fn(trace.NonRecordingSpan(trace.INVALID_SPAN_CONTEXT), **args)


@pytest.mark.parametrize("fn,args", CALLS)
def test_evidence_bad_input_is_not_raised_when_tracing_is_off(fn, args):
    fn(None, **{**args, "agent_id": SECRET})


@pytest.mark.parametrize("fn,kw", [
    (mark_cot_evidence, {"present": 1}), (mark_cot_evidence, {"early_answer": "yes"}),
    (mark_cot_evidence, {"faithfulness_score": -0.1}),
    (mark_cot_evidence, {"faithfulness_score": 1.5}),
    (mark_cot_evidence, {"faithfulness_score": float("nan")}),
    (mark_cot_evidence, {"faithfulness_score": "0.4"}),
    (mark_cot_evidence, {"faithfulness_score": True}),
    (mark_cot_evidence, {"causal_load_bearing_pct": 101}),
    (mark_cot_evidence, {"causal_load_bearing_pct": -1}),
    (mark_cot_evidence, {"verifier_result": "maybe"}),
    (mark_cot_evidence, {"finding_id": SECRET}), (mark_cot_evidence, {"finding_id": ""}),
    (mark_cot_evidence, {"risk_annotation": "Authority Leakage"}),
    (mark_cot_evidence, {"risk_annotation": SECRET}),
    (mark_cot_evidence, {"agent_id": ""}), (mark_cot_evidence, {}),
    (mark_digital_twin, {"expansion_count": -1}), (mark_digital_twin, {"expansion_count": 2.5}),
    (mark_digital_twin, {"expansion_count": True}),
    (mark_digital_twin, {"utility_delta_pct": float("inf")}),
    (mark_digital_twin, {"utility_delta_pct": "-7"}),
    (mark_digital_twin, {"rsi_iteration": -1}), (mark_digital_twin, {"rsi_accepted": 1}),
    (mark_digital_twin, {"run_id": SECRET}), (mark_digital_twin, {}),
    (mark_template_binding, {"specialization_hash": "abc"}),
    (mark_template_binding, {"specialization_hash": H.upper()}),
    (mark_template_binding, {"build_time": "true"}),
    (mark_template_binding, {"template_id": SECRET}),
    (mark_template_binding, {"version": "v" * 65}),
    (mark_template_binding, {"exception_clause_id": ""}), (mark_template_binding, {}),
    (mark_data_policy, {"action": "allow"}), (mark_data_policy, {"routing_target": "cloud"}),
    (mark_data_policy, {"source": "regex"}), (mark_data_policy, {"confidence": 1.01}),
    (mark_data_policy, {"confidence": -0.5}), (mark_data_policy, {"confidence": "0.9"}),
    (mark_data_policy, {"detected_entity": SECRET}), (mark_data_policy, {}),
    (mark_attestation, {"constraints_hash": "xyz"}),
    (mark_attestation, {"good_citizen_policy_hash": "ab" * 31}),
    (mark_attestation, {"handoff_mode": "Threshold"}), (mark_attestation, {"handoff_mode": SECRET}),
    (mark_attestation, {"confirmation_hitl": 0}), (mark_attestation, {"jti": SECRET}),
    (mark_attestation, {}),
])
def test_evidence_bad_input_is_rejected_and_writes_nothing(tracing, fn, kw):
    tracer, exporter = tracing
    base = {mark_cot_evidence: {"present": True}, mark_digital_twin: {"run_id": "twin_01"},
            mark_template_binding: {"template_id": "tpl_01"}, mark_data_policy: {"action": "block"},
            mark_attestation: {"jti": "jti_01"}}[fn]
    args = dict(base)
    args.update(kw)
    if not kw:  # "at least one label" for the optional-only helpers
        args = {}
    with tracer.start_as_current_span("x") as span:
        with pytest.raises(ValueError):
            fn(span, **args)
    assert not _attrs(exporter)


def test_no_evidence_content_reaches_a_span(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("x") as span:
        for fn, kw in [(mark_cot_evidence, {"finding_id": SECRET}),
                       (mark_cot_evidence, {"risk_annotation": SECRET}),
                       (mark_digital_twin, {"run_id": SECRET}),
                       (mark_template_binding, {"template_id": SECRET}),
                       (mark_data_policy, {"detected_entity": SECRET}),
                       (mark_attestation, {"jti": SECRET}),
                       (mark_attestation, {"handoff_mode": SECRET})]:
            with pytest.raises(ValueError):
                fn(span, **kw)
    assert SECRET not in json.dumps(dict(_attrs(exporter)))


def test_evidence_enums_match_the_manifest():
    m = json.loads(MANIFEST.read_text())["enums"]
    assert set(m["cot_verifier_result"]) == set(keys.COT_VERIFIER_RESULTS)
    assert set(m["data_action"]) == set(keys.DATA_ACTIONS)
    assert set(m["data_routing_target"]) == set(keys.DATA_ROUTING_TARGETS)
    assert set(m["data_source"]) == set(keys.DATA_SOURCES)


def test_evidence_feature_groups_in_the_manifest_match_the_keys_module():
    m = json.loads(MANIFEST.read_text())
    grouped = {k for name in ("cot", "twin", "template", "data", "attestation")
               for k in m["feature_labels_c"][name]}
    assert grouped <= set(m["attributes"])
    defined = {v for v in vars(keys).values() if isinstance(v, str)}
    assert grouped <= defined


def test_evidence_helpers_write_no_key_the_spec_says_is_produced_elsewhere(tracing):
    """not_emitted_here lists keys another producer owns. A helper that wrote one would be a
    second producer for it."""
    m = json.loads(MANIFEST.read_text())
    tracer, exporter = tracing
    with tracer.start_as_current_span("x") as span:
        mark_cot_evidence(span, present=True, faithfulness_score=0.5, causal_load_bearing_pct=50,
                          early_answer=True, verifier_result="pass", finding_id="ebte_01",
                          risk_annotation="authority_leakage", agent_id="a")
        mark_digital_twin(span, run_id="t", expansion_count=1, utility_delta_pct=1,
                          rsi_iteration=1, rsi_accepted=True)
        mark_template_binding(span, template_id="t", version="v1", specialization_hash=H,
                              build_time=True, exception_clause_id="e")
        mark_data_policy(span, detected_entity="US_SSN", action="mask",
                         routing_target="public", confidence=1, source="schema")
        mark_attestation(span, jti="j", constraints_hash=H, handoff_mode="threshold",
                         good_citizen_policy_hash=H, confirmation_hitl=True)
    written = set(_attrs(exporter))
    assert not written & set(m["not_emitted_here"])
    assert written <= set(m["attributes"]) | {"gen_ai.agent.id"}
    assert "trustabl.agent_id" not in written
    assert len(written & set(m["attributes"])) == 27

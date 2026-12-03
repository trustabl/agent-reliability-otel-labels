"""Agentic Identity, Admitter, Bound Estate, Collaboration and Intent labels. Same invariants as
the other helpers: absent beats wrong, bad input is rejected only when tracing is on, no content
reaches a span, and no key the spec reserves for another producer is ever written. Also pins the
enums and feature groups to spec/keys.json."""

import json
import pathlib

import pytest

from agent_reliability_otel_labels import (
    keys, mark_admission, mark_bound_estate, mark_collaboration, mark_edge, mark_identity,
    mark_intent,
)

MANIFEST = pathlib.Path(__file__).resolve().parents[2] / "spec" / "keys.json"
SECRET = "patient Jane Doe, SSN 123-45-6789"
H = "ab" * 32


def _attrs(exporter):
    spans = exporter.get_finished_spans()
    assert len(spans) == 1
    return spans[0].attributes


def test_estate_identity_labels(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("delegate") as span:
        mark_identity(span, delegator_id="00u1abc", snapshot_minted_at=1764374400,
                      snapshot_hash=H, binding_kind="okta_user", child_within_parent=False,
                      debt_code="IDENTITY_NEQ_RUNTIME", ans_binding=True, mismatch=True,
                      agent_id="agent-7")
    a = _attrs(exporter)
    assert a["trustabl.identity.delegator_id"] == "00u1abc"
    assert a["trustabl.identity.snapshot_minted_at"] == 1764374400
    assert a["trustabl.identity.snapshot_hash"] == H
    assert a["trustabl.identity.binding_kind"] == "okta_user"
    assert a["trustabl.identity.child_within_parent"] is False  # false is a real answer
    assert a["trustabl.identity.debt_code"] == "IDENTITY_NEQ_RUNTIME"
    assert a["trustabl.identity.ans_binding"] is True
    assert a["trustabl.identity.mismatch"] is True
    assert a["gen_ai.agent.id"] == "agent-7"


def test_estate_admission_labels(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("admit") as span:
        mark_admission(span, verdict="deny", expansion_reason="joint_capability_crm_to_email",
                       cert_id="cert_01", cert_policy_hash=H, session_band="elevated",
                       obligations_pending=0, dspm_graph_epoch=1764374400,
                       dspm_residual_verdict="abstain", probe_pattern="ceiling_probe",
                       payload_type="predicate-result", agent_id="agent-7")
    a = _attrs(exporter)
    assert a["trustabl.admit.verdict"] == "deny"
    assert a["trustabl.admit.expansion_reason"] == "joint_capability_crm_to_email"
    assert a["trustabl.cert.id"] == "cert_01"
    assert a["trustabl.cert.policy_hash"] == H
    assert a["trustabl.session.band"] == "elevated"
    assert a["trustabl.session.obligations_pending"] == 0  # zero is written
    assert a["trustabl.dspm.graph_epoch"] == 1764374400
    assert a["trustabl.dspm.residual_verdict"] == "abstain"
    assert a["trustabl.probe.pattern"] == "ceiling_probe"
    assert a["trustabl.payload.type"] == "predicate-result"
    assert a["gen_ai.agent.id"] == "agent-7"


def test_estate_bound_estate_and_edge_labels(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("estate") as span:
        mark_bound_estate(span, bind_id="bnd_01", policy_hash=H, cert_status="no",
                          budget_band="warn80")
        mark_edge(span, edge_type="refused", expansion_reason="joint_capability_crm_to_email")
    a = _attrs(exporter)
    assert a["trustabl.bind.id"] == "bnd_01"
    assert a["trustabl.bind.policy_hash"] == H
    assert a["trustabl.bind.cert_status"] == "no"
    assert a["trustabl.bind.budget_band"] == "warn80"
    assert a["trustabl.edge.type"] == "refused"
    assert a["trustabl.edge.expansion_reason"] == "joint_capability_crm_to_email"


def test_estate_collaboration_labels_use_the_renamed_contract_key(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("packet") as span:
        mark_collaboration(span, collab_contract_id="cc_01", parent_contract_id="cc_00",
                           message_type="WorkPacket", data_class="insight",
                           visibility_scope="proposer_full", task_id="tsk_01", goal_id="goal_01",
                           subagent=True, assessment_id="asm_01", agent_id="agent-7")
    a = _attrs(exporter)
    assert a["trustabl.collab.contract_id"] == "cc_01"
    assert "trustabl.contract_id" not in a
    assert a["trustabl.collab.parent_contract_id"] == "cc_00"
    assert a["trustabl.message_type"] == "WorkPacket"
    assert a["trustabl.data_class"] == "insight"
    assert a["trustabl.visibility_scope"] == "proposer_full"
    assert a["trustabl.task_id"] == "tsk_01"
    assert a["trustabl.goal_id"] == "goal_01"
    assert a["trustabl.subagent"] is True
    assert a["trustabl.assessment_id"] == "asm_01"
    assert a["gen_ai.agent.id"] == "agent-7"


def test_estate_intent_labels_use_the_renamed_rule_key(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("decide") as span:
        mark_intent(span, rule_id="r-017", rule_source="observed", task_profile="repo-work@2",
                    enforcement_strength=0, extractor_version="config-parser 0.3.1",
                    agent_id="agent-7")
    a = _attrs(exporter)
    assert a["trustabl.intent.rule_id"] == "r-017"
    assert "trustabl.rule.id" not in a and "trustabl.constraint.id" not in a
    assert a["trustabl.intent.rule_source"] == "observed"
    assert a["trustabl.task_profile"] == "repo-work@2"
    assert a["trustabl.enforcement.strength"] == 0
    assert a["trustabl.extractor.version"] == "config-parser 0.3.1"
    assert not any(k in a for k in ("trustabl.contract_hash", "trustabl.contract.hash"))


def test_estate_omits_what_was_not_given(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("x") as span:
        mark_identity(span, debt_code="CEILING_UNKNOWN")
    assert set(_attrs(exporter)) == {"trustabl.identity.debt_code"}


def test_estate_helpers_no_op_without_a_recording_span(tracing):
    from opentelemetry import trace
    dead = trace.NonRecordingSpan(trace.INVALID_SPAN_CONTEXT)
    for s in (None, dead):
        mark_identity(s, debt_code="nope")
        mark_admission(s, verdict="nope")
        mark_bound_estate(s, bind_id="")
        mark_edge(s, edge_type="nope")
        mark_collaboration(s, subagent=False)
        mark_intent(s, rule_source="nope")


_CASES = [
    (mark_identity, {}), (mark_identity, {"snapshot_hash": "xyz"}),
    (mark_identity, {"binding_kind": "ldap"}), (mark_identity, {"debt_code": "STALE"}),
    (mark_identity, {"child_within_parent": "yes"}), (mark_identity, {"ans_binding": False}),
    (mark_identity, {"mismatch": False}), (mark_identity, {"snapshot_minted_at": -1}),
    (mark_identity, {"snapshot_minted_at": True}), (mark_identity, {"snapshot_minted_at": 1.5}),
    (mark_identity, {"delegator_id": ""}),
    (mark_admission, {}), (mark_admission, {"verdict": "maybe"}),
    (mark_admission, {"session_band": "high"}), (mark_admission, {"obligations_pending": -1}),
    (mark_admission, {"obligations_pending": 2.5}), (mark_admission, {"probe_pattern": "x"}),
    (mark_admission, {"payload_type": "predicate_result"}),
    (mark_admission, {"dspm_residual_verdict": "allow"}),
    (mark_admission, {"cert_policy_hash": "abc"}), (mark_admission, {"expansion_reason": "a b"}),
    (mark_bound_estate, {"bind_id": ""}), (mark_bound_estate, {"bind_id": None}),
    (mark_bound_estate, {"cert_status": "maybe"}), (mark_bound_estate, {"budget_band": "warn"}),
    (mark_edge, {"edge_type": "link"}), (mark_edge, {"edge_type": None}),
    (mark_collaboration, {}), (mark_collaboration, {"subagent": False}),
    (mark_collaboration, {"message_type": "Work Packet"}),
    (mark_collaboration, {"collab_contract_id": ""}),
    (mark_intent, {}), (mark_intent, {"rule_source": "guess"}),
    (mark_intent, {"enforcement_strength": -1}), (mark_intent, {"task_profile": "a b"}),
    (mark_intent, {"extractor_version": "a b c"}), (mark_intent, {"extractor_version": SECRET}),
]


@pytest.mark.parametrize("fn,kw", _CASES)
def test_estate_bad_input_is_rejected_and_writes_nothing(tracing, fn, kw):
    tracer, exporter = tracing
    base = {mark_bound_estate: {"bind_id": "bnd_01"}, mark_edge: {"edge_type": "session"}}.get(fn, {})
    args = dict(kw)
    for k, v in base.items():  # a required argument not under test stays valid
        args.setdefault(k, v)
    with tracer.start_as_current_span("x") as span:
        with pytest.raises(ValueError):
            fn(span, **args)
    assert not _attrs(exporter)


def test_estate_a_valid_label_is_not_written_when_another_is_invalid(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("x") as span:
        with pytest.raises(ValueError):
            mark_admission(span, verdict="deny", session_band="high", agent_id="agent-7")
    assert not _attrs(exporter)


def test_estate_no_content_reaches_a_span(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("x") as span:
        for fn, kw in [(mark_identity, {"delegator_id": SECRET}),
                       (mark_admission, {"expansion_reason": SECRET}),
                       (mark_bound_estate, {"bind_id": SECRET}),
                       (mark_collaboration, {"data_class": SECRET}),
                       (mark_intent, {"extractor_version": SECRET}),
                       (mark_intent, {"task_profile": SECRET})]:
            with pytest.raises(ValueError):
                fn(span, **kw)
    assert SECRET not in json.dumps(dict(_attrs(exporter)))


def test_estate_no_helper_writes_a_key_the_spec_reserves_for_another_producer():
    m = json.loads(MANIFEST.read_text())
    reserved = {k for k in m["not_emitted_here"] if k != "$comment"}
    assert reserved.isdisjoint(m["attributes"])
    assert reserved.isdisjoint({v for v in vars(keys).values() if isinstance(v, str)})
    assert "trustabl.contract.hash" not in m["attributes"]


def test_estate_enums_match_the_manifest():
    m = json.loads(MANIFEST.read_text())["enums"]
    assert set(m["identity_binding_kind"]) == set(keys.IDENTITY_BINDING_KINDS)
    assert set(m["identity_debt_code"]) == set(keys.IDENTITY_DEBT_CODES)
    assert set(m["admit_verdict"]) == set(keys.ADMIT_VERDICTS)
    assert set(m["session_band"]) == set(keys.SESSION_BANDS)
    assert set(m["dspm_residual_verdict"]) == set(keys.DSPM_RESIDUAL_VERDICTS)
    assert set(m["probe_pattern"]) == set(keys.PROBE_PATTERNS)
    assert set(m["payload_type"]) == set(keys.PAYLOAD_TYPES)
    assert set(m["bind_cert_status"]) == set(keys.BIND_CERT_STATUSES)
    assert set(m["bind_budget_band"]) == set(keys.BIND_BUDGET_BANDS)
    assert set(m["edge_type"]) == set(keys.EDGE_TYPES)
    assert set(m["rule_source"]) == set(keys.RULE_SOURCES)


def test_estate_feature_groups_in_the_manifest_match_the_keys_module():
    m = json.loads(MANIFEST.read_text())
    grouped = {k for name in ("identity", "admit", "bound_estate", "collaboration", "intent")
               for k in m["feature_labels_d"][name]}
    assert grouped <= set(m["attributes"])
    defined = {v for v in vars(keys).values() if isinstance(v, str)}
    assert grouped <= defined

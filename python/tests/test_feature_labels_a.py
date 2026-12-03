"""Batch A labels: Graduated Containment, Sandbox Policy Assurance, Contract-Drift, Fleet Watch.

Same invariants as the other helpers: absent beats wrong, bad input is rejected only when tracing
is on and writes nothing, and no content reaches a span. Also pins the enums to spec/keys.json."""

import json
import pathlib

import pytest
from opentelemetry import trace

from agent_reliability_otel_labels import (
    keys, mark_containment, mark_contract_drift, mark_fleet_watch, mark_sandbox_assurance,
)

MANIFEST = pathlib.Path(__file__).resolve().parents[2] / "spec" / "keys.json"
SECRET = "patient Jane Doe, SSN 123-45-6789"
TIP = "a" * 64
LOADED = "b" * 64


def _attrs(exporter):
    spans = exporter.get_finished_spans()
    assert len(spans) == 1
    return spans[0].attributes


# ---- Graduated Containment

def test_containment_labels(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("agent_session") as span:
        mark_containment(span, agent_id="agent-7", containment_level="constrain",
                         hook_status="disabled", policy_ceiling_hit=True, unsandboxed_run=True,
                         bridge_access=True, goal_blocked=True)
    a = _attrs(exporter)
    assert a["gen_ai.agent.id"] == "agent-7"
    assert a["trustabl.containment_level"] == "constrain"
    assert a["trustabl.hook.status"] == "disabled"
    for k in ("trustabl.policy.ceiling_hit", "trustabl.unsandboxed_run",
              "trustabl.bridge_access", "trustabl.goal_blocked"):
        assert a[k] is True


def test_containment_omits_what_was_not_given(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("agent_session") as span:
        mark_containment(span, hook_status="enabled")
    assert dict(_attrs(exporter)) == {"trustabl.hook.status": "enabled"}


def test_containment_false_is_a_real_answer(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("agent_session") as span:
        mark_containment(span, goal_blocked=False, bridge_access=False)
    a = _attrs(exporter)
    assert a["trustabl.goal_blocked"] is False
    assert a["trustabl.bridge_access"] is False


@pytest.mark.parametrize("kw", [
    {"containment_level": "locked"}, {"hook_status": "off"}, {"goal_blocked": "true"},
    {"goal_blocked": 1}, {"policy_ceiling_hit": None, "unsandboxed_run": "yes"},
    {"agent_id": ""}, {"agent_id": "two words"}, {"agent_id": 7}, {"agent_id": "agent-7\n"}, {"agent_id": "a\u2003b"},
])
def test_containment_rejects_bad_input_and_writes_nothing(tracing, kw):
    tracer, exporter = tracing
    args = dict(containment_level="constrain", hook_status="enabled", bridge_access=True)
    args.update(kw)
    with tracer.start_as_current_span("agent_session") as span:
        with pytest.raises(ValueError):
            mark_containment(span, **args)
    assert dict(_attrs(exporter)) == {}


# ---- Sandbox Policy Assurance

def test_sandbox_assurance_labels(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("sandbox_load") as span:
        mark_sandbox_assurance(span, agent_id="agent-7", proof_result="pass",
                               prover_result="unsat", ceiling_hit=False, tightener_proposed=True,
                               schema_version="openshell-1.2", tip_hash=TIP, loaded_hash=LOADED)
    a = _attrs(exporter)
    assert a["trustabl.sandbox.proof_result"] == "pass"
    assert a["trustabl.sandbox.prover_result"] == "unsat"
    assert a["trustabl.sandbox.ceiling_hit"] is False
    assert a["trustabl.sandbox.tightener_proposed"] is True
    assert a["trustabl.sandbox.schema_version"] == "openshell-1.2"
    assert a["trustabl.sandbox.tip_hash"] == TIP
    assert a["trustabl.sandbox.loaded_hash"] == LOADED
    assert a["gen_ai.agent.id"] == "agent-7"


def test_sandbox_assurance_omits_what_was_not_given(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("sandbox_load") as span:
        mark_sandbox_assurance(span, prover_result="disabled")
    assert dict(_attrs(exporter)) == {"trustabl.sandbox.prover_result": "disabled"}


@pytest.mark.parametrize("kw", [
    {"proof_result": "ok"}, {"prover_result": "maybe"}, {"ceiling_hit": "true"},
    {"tightener_proposed": 1}, {"schema_version": "v 1"}, {"schema_version": "x" * 65},
    {"tip_hash": "A" * 64}, {"tip_hash": "a" * 63}, {"tip_hash": TIP + "\n"}, {"loaded_hash": "/etc/passwd"},
    {"loaded_hash": SECRET},
])
def test_sandbox_assurance_rejects_bad_input_and_writes_nothing(tracing, kw):
    tracer, exporter = tracing
    args = dict(proof_result="pass", tip_hash=TIP)
    args.update(kw)
    with tracer.start_as_current_span("sandbox_load") as span:
        with pytest.raises(ValueError):
            mark_sandbox_assurance(span, **args)
    assert dict(_attrs(exporter)) == {}


def test_sandbox_assurance_has_no_counterexample_key():
    assert "trustabl.sandbox.prover_counterexample" not in {
        v for v in vars(keys).values() if isinstance(v, str)}


# ---- Contract-Drift

def test_contract_drift_labels(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("drift_check") as span:
        mark_contract_drift(span, agent_id="agent-7", detected=True, pep="openshell",
                            goal=False, ceiling_narrowed=True)
    a = _attrs(exporter)
    assert a["trustabl.drift.detected"] is True
    assert a["trustabl.drift.pep"] == "openshell"
    assert a["trustabl.drift.goal"] is False
    assert a["trustabl.drift.ceiling_narrowed"] is True
    assert a["gen_ai.agent.id"] == "agent-7"


def test_contract_drift_omits_what_was_not_given(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("drift_check") as span:
        mark_contract_drift(span, detected=True)
    assert dict(_attrs(exporter)) == {"trustabl.drift.detected": True}


@pytest.mark.parametrize("kw", [
    {"pep": "firewall"}, {"pep": "hooks"}, {"detected": "true"}, {"goal": 0},
    {"ceiling_narrowed": "no"}, {"agent_id": ""},
])
def test_contract_drift_rejects_bad_input_and_writes_nothing(tracing, kw):
    tracer, exporter = tracing
    args = dict(detected=True, pep="gateway")
    args.update(kw)
    with tracer.start_as_current_span("drift_check") as span:
        with pytest.raises(ValueError):
            mark_contract_drift(span, **args)
    assert dict(_attrs(exporter)) == {}


# ---- Fleet Watch

def test_fleet_watch_labels(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("fleet_incident") as span:
        mark_fleet_watch(span, agent_id="agent-7", incident_id="inc_01",
                         top_correlation="file:3fa9c2", correlation_rank=1, also_exposed=4,
                         blacklist_active=True)
    a = _attrs(exporter)
    assert a["trustabl.fleet.incident_id"] == "inc_01"
    assert a["trustabl.fleet.top_correlation"] == "file:3fa9c2"
    assert a["trustabl.fleet.correlation_rank"] == 1
    assert a["trustabl.fleet.also_exposed"] == 4
    assert a["trustabl.fleet.blacklist_active"] is True
    assert a["gen_ai.agent.id"] == "agent-7"


@pytest.mark.parametrize("value", ["file:3fa9c2", "host:h_01", "class+multi-identity"])
def test_fleet_watch_accepts_the_three_correlation_shapes(tracing, value):
    tracer, exporter = tracing
    with tracer.start_as_current_span("fleet_incident") as span:
        mark_fleet_watch(span, top_correlation=value)
    assert _attrs(exporter)["trustabl.fleet.top_correlation"] == value


def test_fleet_watch_zero_also_exposed_is_written(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("fleet_incident") as span:
        mark_fleet_watch(span, also_exposed=0)
    assert _attrs(exporter)["trustabl.fleet.also_exposed"] == 0


def test_fleet_watch_omits_what_was_not_given(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("fleet_incident") as span:
        mark_fleet_watch(span, incident_id="inc_01")
    assert dict(_attrs(exporter)) == {"trustabl.fleet.incident_id": "inc_01"}


@pytest.mark.parametrize("kw", [
    {"incident_id": ""}, {"incident_id": "inc 01"}, {"incident_id": "inc_01\n"}, {"incident_id": "x" * 65},
    {"top_correlation": "file:/etc/passwd"}, {"top_correlation": "host:db.internal.example.com"},
    {"top_correlation": "file:"}, {"top_correlation": "user:abc"}, {"top_correlation": SECRET},
    {"top_correlation": "class+multi-identity "}, {"top_correlation": 5},
    {"correlation_rank": 0}, {"correlation_rank": True}, {"correlation_rank": "1"},
    {"also_exposed": -1}, {"also_exposed": 1.5}, {"also_exposed": False},
    {"blacklist_active": "true"}, {"agent_id": ""},
])
def test_fleet_watch_rejects_bad_input_and_writes_nothing(tracing, kw):
    tracer, exporter = tracing
    args = dict(incident_id="inc_01", also_exposed=2)
    args.update(kw)
    with tracer.start_as_current_span("fleet_incident") as span:
        with pytest.raises(ValueError):
            mark_fleet_watch(span, **args)
    assert dict(_attrs(exporter)) == {}


# ---- Shared: no-op without a usable span, no content, enums pinned to the manifest

def _call_all(span):
    mark_containment(span, containment_level="isolate", hook_status="enabled", goal_blocked=True)
    mark_sandbox_assurance(span, proof_result="fail", tip_hash=TIP, loaded_hash=LOADED)
    mark_contract_drift(span, detected=True, pep="mxc")
    mark_fleet_watch(span, incident_id="inc_01", top_correlation="host:h1", also_exposed=3)


def test_feature_helpers_are_no_ops_without_a_usable_span(tracing):
    tracer, exporter = tracing
    _call_all(None)
    _call_all(trace.INVALID_SPAN)
    with tracer.start_as_current_span("ended") as span:
        pass
    _call_all(span)  # ended: not recording
    assert dict(exporter.get_finished_spans()[0].attributes) == {}


def test_feature_helpers_do_not_raise_on_a_bad_value_without_a_usable_span():
    # Absent tracing must never crash the workload; bad input surfaces when tracing is on.
    mark_containment(None, containment_level="nonsense")
    mark_sandbox_assurance(trace.INVALID_SPAN, tip_hash="not a hash")
    mark_contract_drift(None, pep="nonsense")
    mark_fleet_watch(trace.INVALID_SPAN, top_correlation="/etc/passwd")


def test_no_free_text_reaches_a_feature_label(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("everything") as span:
        _call_all(span)
        for call in (
            lambda: mark_fleet_watch(span, top_correlation=SECRET),
            lambda: mark_fleet_watch(span, incident_id=SECRET),
            lambda: mark_sandbox_assurance(span, schema_version=SECRET),
            lambda: mark_containment(span, agent_id=SECRET),
        ):
            with pytest.raises(ValueError):
                call()
    written = json.dumps(dict(_attrs(exporter)), default=str)
    assert SECRET not in written and "Jane Doe" not in written


def test_feature_label_values_are_bounded_in_length(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("everything") as span:
        _call_all(span)
    for key, value in _attrs(exporter).items():
        if isinstance(value, str):
            assert len(value) <= 64, f"{key} is unbounded"


def test_feature_enums_match_the_manifest():
    m = json.loads(MANIFEST.read_text())["enums"]
    assert set(m["hook_status"]) == set(keys.HOOK_STATUSES)
    assert set(m["containment_level"]) == set(keys.CONTAINMENT_LEVELS)
    assert list(keys.CONTAINMENT_LEVEL_ORDER) == m["containment_level"]
    assert set(m["proof_result"]) == set(keys.PROOF_RESULTS)
    assert set(m["prover_result"]) == set(keys.PROVER_RESULTS)
    assert set(m["drift_pep"]) == set(keys.DRIFT_PEPS)
    assert set(m["fleet_correlation_kind"]) == set(keys.FLEET_CORRELATION_KINDS)


def test_feature_labels_a_are_in_the_manifest_attributes():
    batch = json.loads(MANIFEST.read_text())["feature_labels_a"]["features"]
    attributes = set(json.loads(MANIFEST.read_text())["attributes"])
    listed = {k for keys_ in batch.values() for k in keys_}
    assert listed <= attributes
    assert len(listed) == 22

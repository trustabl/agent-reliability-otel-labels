"""Company Policy, Budget, Spending, Catalog and Obligation labels. Same invariants as the other
helpers: absent beats wrong, bad input is rejected only when tracing is on, no content reaches a
span. Also pins the enums to spec/keys.json."""

import json
import pathlib

import pytest
from opentelemetry import trace

from agent_reliability_otel_labels import (
    keys, mark_budget, mark_catalog_launch, mark_company_policy, mark_obligation, mark_spend,
)

MANIFEST = pathlib.Path(__file__).resolve().parents[2] / "spec" / "keys.json"
SECRET = "patient Jane Doe, SSN 123-45-6789"
H = "ab" * 32


def _attrs(exporter):
    spans = exporter.get_finished_spans()
    assert len(spans) == 1
    return spans[0].attributes


def test_company_policy_labels(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("policy_check") as span:
        mark_company_policy(span, version="v12", hash=H, rule_id="data.copy_out_forbidden",
                            enforcement="block", stage="production", grace_remaining_days=0,
                            waiver_id="wvr_01", security_rule=False, agent_id="agent-7")
    a = _attrs(exporter)
    assert a["trustabl.company_policy.version"] == "v12"
    assert a["trustabl.company_policy.hash"] == H
    assert a["trustabl.company_policy.rule_id"] == "data.copy_out_forbidden"
    assert a["trustabl.company_policy.enforcement"] == "block"
    assert a["trustabl.company_policy.stage"] == "production"
    assert a["trustabl.company_policy.grace_remaining_days"] == 0  # zero is a real answer
    assert a["trustabl.company_policy.waiver_id"] == "wvr_01"
    assert a["trustabl.company_policy.security_rule"] is False
    assert a["gen_ai.agent.id"] == "agent-7"


def test_company_policy_omits_what_was_not_given(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("policy_check") as span:
        mark_company_policy(span, version="v12")
    assert set(_attrs(exporter)) == {"trustabl.company_policy.version"}


def test_budget_labels(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("budget") as span:
        mark_budget(span, pack_id="customer-facing-v3", meter="money", remaining_pct=0,
                    response="pause_hitl", agent_id="agent-7")
    a = _attrs(exporter)
    assert a["trustabl.budget.pack_id"] == "customer-facing-v3"
    assert a["trustabl.budget.meter"] == "money"
    assert a["trustabl.budget.remaining_pct"] == 0
    assert a["trustabl.budget.response"] == "pause_hitl"
    assert a["gen_ai.agent.id"] == "agent-7"


def test_spend_labels(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("spend") as span:
        mark_spend(span, reservation_id="rsv_01", function_tag="airline", wallet_delta=0.8,
                   hitl_required=True, slush_allocated=5.0, residual_returned=0)
    a = _attrs(exporter)
    assert a["trustabl.spend.reservation_id"] == "rsv_01"
    assert a["trustabl.spend.function_tag"] == "airline"
    assert a["trustabl.spend.wallet_delta"] == 0.8
    assert a["trustabl.spend.hitl_required"] is True
    assert a["trustabl.spend.slush_allocated"] == 5.0
    assert a["trustabl.spend.residual_returned"] == 0


def test_catalog_launch_labels(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("launch") as span:
        mark_catalog_launch(span, entry_id="cat_01", pinned_version="v7", grant_type="role",
                            launch_result="failed", break_glass=False, chief_of_staff=True,
                            agent_id="agent-7")
    a = _attrs(exporter)
    assert a["trustabl.catalog.entry_id"] == "cat_01"
    assert a["trustabl.catalog.pinned_version"] == "v7"
    assert a["trustabl.catalog.grant_type"] == "role"
    assert a["trustabl.catalog.launch_result"] == "failed"
    assert a["trustabl.catalog.break_glass"] is False
    assert a["trustabl.catalog.chief_of_staff"] is True


def test_obligation_labels(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("obligation") as span:
        mark_obligation(span, obligation_id="obl_01", status="fulfilled", trigger="otel_rule",
                        blocking=False, evidence_hash=H, agent_id="agent-7")
    a = _attrs(exporter)
    assert a["trustabl.obligation.id"] == "obl_01"
    assert a["trustabl.obligation.status"] == "fulfilled"
    assert a["trustabl.obligation.trigger"] == "otel_rule"
    assert a["trustabl.obligation.blocking"] is False
    assert a["trustabl.obligation.evidence_hash"] == H
    assert "trustabl.obligation.protection" not in a
    assert "trustabl.obligation.path" not in a


def test_obligation_protection_and_path_labels(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("execute_tool upload") as span:
        mark_obligation(span, obligation_id="obl_scan_01", status="pending",
                        protection="scan", path="substitute")
    a = _attrs(exporter)
    assert a["trustabl.obligation.protection"] == "scan"
    assert a["trustabl.obligation.path"] == "substitute"
    assert a["trustabl.obligation.status"] == "pending"


def test_evidence_hash_needs_a_fulfilled_obligation(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("obligation") as span:
        with pytest.raises(ValueError):
            mark_obligation(span, obligation_id="obl_01", status="pending", evidence_hash=H)
    assert "trustabl.obligation.id" not in _attrs(exporter)


class _OpaqueSpan:
    """A recording span that does not expose its attributes, which the
    OpenTelemetry API allows: reading them is an SDK affordance."""

    def __init__(self):
        self.written = {}

    def is_recording(self):
        return True

    def set_attribute(self, key, value):
        self.written[key] = value


def _two_calls(tracing, first, second):
    tracer, exporter = tracing
    with tracer.start_as_current_span("execute_tool upload") as span:
        mark_obligation(span, obligation_id="obl_scan_01", **first)
        mark_obligation(span, obligation_id="obl_scan_01", **second)
    return _attrs(exporter)


@pytest.mark.parametrize("first,second,kept", [
    ("substitute", "planned", "substitute"), ("substitute", "unknown", "substitute"),
    ("substitute", None, "substitute"), ("unknown", "planned", "unknown"),
    ("planned", "unknown", "unknown"), ("planned", "substitute", "substitute"),
])
def test_a_repeat_obligation_call_keeps_the_riskiest_path(tracing, first, second, kept):
    a = _two_calls(tracing, {"status": "pending", "path": first},
                   {"status": "pending", "path": second})
    assert a["trustabl.obligation.path"] == kept


def test_a_fulfilled_call_after_a_recorded_path_is_written_as_given(tracing):
    """Only path is merged: status and evidence_hash are written as given."""
    a = _two_calls(tracing, {"status": "pending", "protection": "scan", "path": "substitute"},
                   {"status": "fulfilled", "evidence_hash": H})
    assert a["trustabl.obligation.status"] == "fulfilled"
    assert a["trustabl.obligation.evidence_hash"] == H
    assert a["trustabl.obligation.path"] == "substitute"


@pytest.mark.parametrize("first,second", [
    ("timed_out", "pending"), ("pending", "timed_out"),
    ("fulfilled", "pending"), ("timed_out", "fulfilled"),
])
def test_status_is_last_call_wins_even_with_a_recorded_path(tracing, first, second):
    a = _two_calls(tracing, {"status": first, "path": "planned"}, {"status": second})
    assert a["trustabl.obligation.status"] == second


def test_a_different_obligation_on_the_span_takes_its_own_path(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("execute_tool upload") as span:
        mark_obligation(span, obligation_id="obl_A", status="pending", path="substitute")
        mark_obligation(span, obligation_id="obl_B", status="pending", path="planned")
    a = _attrs(exporter)
    assert a["trustabl.obligation.id"] == "obl_B"
    assert a["trustabl.obligation.path"] == "planned"


def test_without_a_recorded_path_a_repeat_obligation_call_is_written_as_given(tracing):
    """Lifecycle spans keep the existing behaviour: the last call wins."""
    a = _two_calls(tracing, {"status": "pending"},
                   {"status": "fulfilled", "evidence_hash": H, "protection": "scan",
                    "path": "planned"})
    assert a["trustabl.obligation.status"] == "fulfilled"
    assert a["trustabl.obligation.evidence_hash"] == H
    assert a["trustabl.obligation.path"] == "planned"


@pytest.mark.parametrize("obligation_id,path", [
    ("obl_scan_01", ["substitute"]), ("obl_scan_01", 5), ("obl_scan_01", "detour"),
    (1, "substitute"), (["obl_scan_01"], "substitute"),
])
def test_a_recorded_obligation_id_or_path_of_the_wrong_type_is_ignored(tracing, obligation_id, path):
    """A recorded path that is not a known string counts as absent (a list
    holding "substitute" is no snapshot), and a recorded id that is not a
    string is no match: the given path is written."""
    tracer, exporter = tracing
    with tracer.start_as_current_span("execute_tool upload") as span:
        span.set_attributes({"trustabl.obligation.id": obligation_id,
                             "trustabl.obligation.path": path})
        mark_obligation(span, obligation_id="obl_scan_01", status="pending", path="planned")
    assert _attrs(exporter)["trustabl.obligation.path"] == "planned"


def test_an_explicit_null_protection_or_path_is_not_written(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("execute_tool upload") as span:
        mark_obligation(span, obligation_id="obl_scan_01", status="pending",
                        protection=None, path=None)
    a = _attrs(exporter)
    assert "trustabl.obligation.protection" not in a
    assert "trustabl.obligation.path" not in a


def test_an_unreadable_span_takes_each_obligation_call_as_given():
    """A limit, not a goal: with nothing to merge with, a later call
    overwrites. Real SDK spans are readable."""
    span = _OpaqueSpan()
    mark_obligation(span, obligation_id="obl_scan_01", status="pending", path="substitute")
    mark_obligation(span, obligation_id="obl_scan_01", status="fulfilled", path="planned")
    assert span.written["trustabl.obligation.status"] == "fulfilled"
    assert span.written["trustabl.obligation.path"] == "planned"


def test_obligation_path_is_a_no_op_on_a_non_recording_span_even_with_bad_input():
    written = []

    class _Spy(trace.NonRecordingSpan):
        def set_attributes(self, attributes):
            written.append(attributes)

        def set_attribute(self, key, value):
            written.append({key: value})

    mark_obligation(_Spy(trace.INVALID_SPAN_CONTEXT), obligation_id="obl_scan_01",
                    status="pending", protection=["scan"], path="detour")
    assert written == []


CALLS = [
    (mark_company_policy, {"version": "v12"}),
    (mark_budget, {"pack_id": "p1"}),
    (mark_spend, {"reservation_id": "rsv_01"}),
    (mark_catalog_launch, {"entry_id": "cat_01"}),
    (mark_obligation, {"obligation_id": "obl_01", "status": "pending"}),
]


@pytest.mark.parametrize("fn,args", CALLS)
def test_helpers_no_op_without_a_recording_span(fn, args):
    fn(None, **args)
    fn(trace.NonRecordingSpan(trace.INVALID_SPAN_CONTEXT), **args)


@pytest.mark.parametrize("fn,args", CALLS)
def test_bad_input_is_not_raised_when_tracing_is_off(fn, args):
    fn(None, **{**args, "agent_id": SECRET})


@pytest.mark.parametrize("fn,kw", [
    (mark_company_policy, {"hash": "abc"}), (mark_company_policy, {"hash": H.upper()}),
    (mark_company_policy, {"enforcement": "hard"}), (mark_company_policy, {"stage": "prod"}),
    (mark_company_policy, {"grace_remaining_days": -1}),
    (mark_company_policy, {"grace_remaining_days": True}),
    (mark_company_policy, {"grace_remaining_days": 2.5}),
    (mark_company_policy, {"security_rule": "true"}), (mark_company_policy, {"rule_id": SECRET}),
    (mark_company_policy, {"version": ""}), (mark_company_policy, {"version": "v" * 65}),
    (mark_company_policy, {"agent_id": ""}), (mark_company_policy, {}),
    (mark_budget, {"meter": "cpu"}), (mark_budget, {"response": "kill"}),
    (mark_budget, {"remaining_pct": -1}), (mark_budget, {"remaining_pct": 101}),
    (mark_budget, {"remaining_pct": float("nan")}), (mark_budget, {"remaining_pct": "18"}),
    (mark_budget, {"remaining_pct": True}), (mark_budget, {}),
    (mark_spend, {"wallet_delta": float("inf")}), (mark_spend, {"slush_allocated": -5}),
    (mark_spend, {"residual_returned": "0.2"}), (mark_spend, {"hitl_required": 1}),
    (mark_spend, {"function_tag": SECRET}), (mark_spend, {"reservation_id": None, }),
    (mark_catalog_launch, {"grant_type": "everyone"}),
    (mark_catalog_launch, {"launch_result": "ok"}), (mark_catalog_launch, {"break_glass": "yes"}),
    (mark_catalog_launch, {"chief_of_staff": 1}), (mark_catalog_launch, {"entry_id": ""}),
    (mark_obligation, {"status": "open"}), (mark_obligation, {"trigger": "manual"}),
    (mark_obligation, {"blocking": 1}), (mark_obligation, {"obligation_id": None}),
    (mark_obligation, {"status": "fulfilled", "evidence_hash": "xyz"}),
    (mark_obligation, {"status": ["pending"]}),
    (mark_obligation, {"protection": "virus"}), (mark_obligation, {"path": "detour"}),
    (mark_obligation, {"protection": ["scan"]}), (mark_obligation, {"path": {"p": "planned"}}),
    (mark_obligation, {"protection": True}), (mark_obligation, {"path": ""}),
    (mark_obligation, {"protection": ""}),
])
def test_bad_input_is_rejected_and_writes_nothing(tracing, fn, kw):
    tracer, exporter = tracing
    base = {mark_company_policy: {"version": "v12"}, mark_budget: {"pack_id": "p1"},
            mark_spend: {"reservation_id": "rsv_01"}, mark_catalog_launch: {"entry_id": "cat_01"},
            mark_obligation: {"obligation_id": "obl_01", "status": "pending"}}[fn]
    args = dict(base)
    args.update(kw)
    if not kw:  # "at least one label" for the optional-only helpers
        args = {}
    with tracer.start_as_current_span("x") as span:
        with pytest.raises(ValueError):
            fn(span, **args)
    assert not _attrs(exporter)


def test_no_content_reaches_a_span(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("x") as span:
        for fn, kw in [(mark_company_policy, {"rule_id": SECRET}), (mark_spend, {"function_tag": SECRET}),
                       (mark_catalog_launch, {"entry_id": SECRET}),
                       (mark_obligation, {"obligation_id": SECRET, "status": "pending"})]:
            with pytest.raises(ValueError):
                fn(span, **kw)
    assert SECRET not in json.dumps(dict(_attrs(exporter)))


def test_governance_enums_match_the_manifest():
    m = json.loads(MANIFEST.read_text())["enums"]
    assert set(m["company_policy_enforcement"]) == set(keys.COMPANY_POLICY_ENFORCEMENTS)
    assert set(m["company_policy_stage"]) == set(keys.COMPANY_POLICY_STAGES)
    assert set(m["budget_meter"]) == set(keys.BUDGET_METERS)
    assert set(m["budget_response"]) == set(keys.BUDGET_RESPONSES)
    assert set(m["catalog_grant_type"]) == set(keys.CATALOG_GRANT_TYPES)
    assert set(m["catalog_launch_result"]) == set(keys.CATALOG_LAUNCH_RESULTS)
    assert set(m["obligation_status"]) == set(keys.OBLIGATION_STATUSES)
    assert set(m["obligation_trigger"]) == set(keys.OBLIGATION_TRIGGERS)
    assert set(m["obligation_protection"]) == set(keys.OBLIGATION_PROTECTIONS)
    assert set(m["obligation_path"]) == set(keys.OBLIGATION_PATHS)


def test_feature_groups_in_the_manifest_match_the_keys_module():
    m = json.loads(MANIFEST.read_text())
    grouped = {k for name in ("company_policy", "budget", "spend", "catalog", "obligation")
               for k in m["feature_labels_b"][name]}
    assert grouped <= set(m["attributes"])
    defined = {v for v in vars(keys).values() if isinstance(v, str)}
    assert grouped <= defined


def test_the_obligation_path_group_is_in_the_manifest_and_the_keys_module():
    m = json.loads(MANIFEST.read_text())
    group = set(m["obligation_path"]["attributes"])
    assert group == {"trustabl.obligation.protection", "trustabl.obligation.path"}
    assert group <= set(m["attributes"])
    assert group <= {v for v in vars(keys).values() if isinstance(v, str)}

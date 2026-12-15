"""Company Policy, Budget, Spending Controls, Catalog and Obligations labels.

Emitted by the control plane (or the Console) on spans it already creates.
Nothing here starts a span. The agent is identified by gen_ai.agent.id (the
`agent_id` argument), not by a trustabl.* key. Ids, hashes, enums, numbers and
booleans only: no policy text, no prompts, no amounts' purpose, no error
messages. Every name and enum value is from sections 2.3, 2.9, 2.11 and 2.16 of
the Trustabl OTEL Labels and Rules Complete Collection; see spec/keys.json,
"feature_labels_b".

A label that is not given is not written: absent beats wrong. Bad input is
rejected only when tracing is on, like every other helper in this library.
"""

import math
import re

from agent_reliability_otel_labels import keys
from agent_reliability_otel_labels.spans import _existing, _unusable

AGENT_ID = "gen_ai.agent.id"

# Ids, versions and tags are short and carry no whitespace, so prose cannot
# travel in one. The library's hygiene test bounds every string at 64.
_ID = re.compile(r"[A-Za-z0-9][A-Za-z0-9_.:/-]{0,63}")
_SHA256 = re.compile(r"[0-9a-f]{64}")


def _check_enum(label, value, allowed):
    # A list or dict is unhashable: test the type first so it is a ValueError.
    if not isinstance(value, str) or value not in allowed:
        raise ValueError(f"{label} must be one of {sorted(allowed)}, got {value!r}")


def _check_id(label, value):
    if not isinstance(value, str) or not _ID.fullmatch(value):
        raise ValueError(f"{label} must be an id of 1-64 characters (letters, digits, _ . : / -), "
                         f"got {value!r}")


def _check_hash(label, value):
    if not isinstance(value, str) or not _SHA256.fullmatch(value):
        raise ValueError(f"{label} must be a lowercase sha256 hex digest (64 chars)")


def _check_bool(label, value):
    if not isinstance(value, bool):
        raise ValueError(f"{label} must be a bool, got {value!r}")


def _check_number(label, value, minimum=0, maximum=None):
    if (isinstance(value, bool) or not isinstance(value, (int, float))
            or not math.isfinite(value)
            or (minimum is not None and value < minimum)
            or (maximum is not None and value > maximum)):
        bound = f">= {minimum}" if maximum is None else f"between {minimum} and {maximum}"
        raise ValueError(f"{label} must be a finite number {bound}, got {value!r}")


def _check_days(label, value):
    if isinstance(value, bool) or not isinstance(value, int) or value < 0:
        raise ValueError(f"{label} must be an integer >= 0, got {value!r}")


def _write(span, pairs, agent_id):
    """Write the non-None pairs. Called only after every value has validated."""
    for key, value in pairs:
        if value is not None:
            span.set_attribute(key, value)
    if agent_id is not None:
        span.set_attribute(AGENT_ID, agent_id)


def _need_one(name, pairs):
    if all(v is None for _, v in pairs):
        raise ValueError(f"{name} needs at least one label")


def mark_company_policy(span, *, version=None, hash=None, rule_id=None, enforcement=None,
                        stage=None, grace_remaining_days=None, waiver_id=None,
                        security_rule=None, agent_id=None):
    """Label the span with the Company Policy that applied.

    version is the exact live policy, hash its sha256 (drift detection), rule_id
    the policy rule that fired, enforcement "block", "warn" or "off", stage
    "development" or "production", grace_remaining_days the grace an agent has
    left (0 is written), waiver_id the active waiver, security_rule whether the
    rule is a security rule (False is a real answer). agent_id is gen_ai.agent.id.
    """
    if _unusable(span):
        return
    pairs = [
        (keys.COMPANY_POLICY_VERSION, version), (keys.COMPANY_POLICY_HASH, hash),
        (keys.COMPANY_POLICY_RULE_ID, rule_id), (keys.COMPANY_POLICY_ENFORCEMENT, enforcement),
        (keys.COMPANY_POLICY_STAGE, stage),
        (keys.COMPANY_POLICY_GRACE_REMAINING_DAYS, grace_remaining_days),
        (keys.COMPANY_POLICY_WAIVER_ID, waiver_id), (keys.COMPANY_POLICY_SECURITY_RULE, security_rule),
    ]
    _need_one("mark_company_policy", pairs)
    if version is not None:
        _check_id("version", version)
    if hash is not None:
        _check_hash("hash", hash)
    if rule_id is not None:
        _check_id("rule_id", rule_id)
    if enforcement is not None:
        _check_enum("enforcement", enforcement, keys.COMPANY_POLICY_ENFORCEMENTS)
    if stage is not None:
        _check_enum("stage", stage, keys.COMPANY_POLICY_STAGES)
    if grace_remaining_days is not None:
        _check_days("grace_remaining_days", grace_remaining_days)
    if waiver_id is not None:
        _check_id("waiver_id", waiver_id)
    if security_rule is not None:
        _check_bool("security_rule", security_rule)
    if agent_id is not None:
        _check_id("agent_id", agent_id)
    _write(span, pairs, agent_id)


def mark_budget(span, *, pack_id=None, meter=None, remaining_pct=None, response=None,
                agent_id=None):
    """Label the span with the Budget Policy state.

    pack_id is the bound template, meter the closest ceiling family ("money",
    "tokens", "tool_calls" or "fan_out"), remaining_pct how much of that closest
    cap is left (0 to 100; 0 is written), response the template's decision
    ("alert", "degrade", "pause_hitl" or "stop"). agent_id is gen_ai.agent.id.
    """
    if _unusable(span):
        return
    pairs = [(keys.BUDGET_PACK_ID, pack_id), (keys.BUDGET_METER, meter),
             (keys.BUDGET_REMAINING_PCT, remaining_pct), (keys.BUDGET_RESPONSE, response)]
    _need_one("mark_budget", pairs)
    if pack_id is not None:
        _check_id("pack_id", pack_id)
    if meter is not None:
        _check_enum("meter", meter, keys.BUDGET_METERS)
    if remaining_pct is not None:
        _check_number("remaining_pct", remaining_pct, 0, 100)
    if response is not None:
        _check_enum("response", response, keys.BUDGET_RESPONSES)
    if agent_id is not None:
        _check_id("agent_id", agent_id)
    _write(span, pairs, agent_id)


def mark_spend(span, *, reservation_id=None, function_tag=None, wallet_delta=None,
               hitl_required=None, slush_allocated=None, residual_returned=None, agent_id=None):
    """Label the span with a Spending Controls step.

    reservation_id is the ownership token, function_tag the category,
    wallet_delta a partial top-up, hitl_required whether review is needed before
    the transaction (False is a real answer), slush_allocated the principal's
    daily authority, residual_returned the residual swept back. Amounts are
    plain numbers; the collection names no currency. Zero is written. agent_id
    is gen_ai.agent.id.
    """
    if _unusable(span):
        return
    pairs = [
        (keys.SPEND_RESERVATION_ID, reservation_id), (keys.SPEND_FUNCTION_TAG, function_tag),
        (keys.SPEND_WALLET_DELTA, wallet_delta), (keys.SPEND_HITL_REQUIRED, hitl_required),
        (keys.SPEND_SLUSH_ALLOCATED, slush_allocated),
        (keys.SPEND_RESIDUAL_RETURNED, residual_returned),
    ]
    _need_one("mark_spend", pairs)
    if reservation_id is not None:
        _check_id("reservation_id", reservation_id)
    if function_tag is not None:
        _check_id("function_tag", function_tag)
    if wallet_delta is not None:
        _check_number("wallet_delta", wallet_delta)
    if hitl_required is not None:
        _check_bool("hitl_required", hitl_required)
    if slush_allocated is not None:
        _check_number("slush_allocated", slush_allocated)
    if residual_returned is not None:
        _check_number("residual_returned", residual_returned)
    if agent_id is not None:
        _check_id("agent_id", agent_id)
    _write(span, pairs, agent_id)


def mark_catalog_launch(span, *, entry_id, pinned_version=None, grant_type=None,
                        launch_result=None, break_glass=None, chief_of_staff=None,
                        agent_id=None):
    """Label the span for a one-click launch of an Agent Catalog entry.

    entry_id is the approved binding launched, pinned_version the version
    actually run, grant_type why the entry is visible ("role", "personal" or
    "all_employees"), launch_result "chat_ready" or "failed", break_glass an
    emergency grant was used, chief_of_staff the launch was mediated (False is a
    real answer for both). agent_id is gen_ai.agent.id.
    """
    if _unusable(span):
        return
    _check_id("entry_id", entry_id)
    if pinned_version is not None:
        _check_id("pinned_version", pinned_version)
    if grant_type is not None:
        _check_enum("grant_type", grant_type, keys.CATALOG_GRANT_TYPES)
    if launch_result is not None:
        _check_enum("launch_result", launch_result, keys.CATALOG_LAUNCH_RESULTS)
    if break_glass is not None:
        _check_bool("break_glass", break_glass)
    if chief_of_staff is not None:
        _check_bool("chief_of_staff", chief_of_staff)
    if agent_id is not None:
        _check_id("agent_id", agent_id)
    _write(span, [
        (keys.CATALOG_ENTRY_ID, entry_id), (keys.CATALOG_PINNED_VERSION, pinned_version),
        (keys.CATALOG_GRANT_TYPE, grant_type), (keys.CATALOG_LAUNCH_RESULT, launch_result),
        (keys.CATALOG_BREAK_GLASS, break_glass), (keys.CATALOG_CHIEF_OF_STAFF, chief_of_staff),
    ], agent_id)


#: Riskiest last. A recorded path or status is never replaced by a lower one.
_PATH_RISK = {"planned": 0, "unknown": 1, "substitute": 2}
_STATUS_RISK = {"fulfilled": 0, "pending": 1, "timed_out": 2}


def _recorded(span, key, rank):
    """The value already on the span if it is one of rank's strings, else None."""
    value = _existing(span, key)
    return value if isinstance(value, str) and value in rank else None


def _riskier(recorded, given, rank):
    if recorded is None or (given is not None and rank[given] >= rank[recorded]):
        return given
    return recorded


def mark_obligation(span, *, obligation_id, status, trigger=None, blocking=None,
                    evidence_hash=None, protection=None, path=None, agent_id=None):
    """Label the span with an Obligation's lifecycle state.

    status is "pending", "fulfilled" or "timed_out". trigger says what created
    it ("policy_verdict", "otel_rule" or "ceiling_hit"), blocking whether it is
    gating now, evidence_hash the sha256 proof of discharge, refused unless the
    status is "fulfilled". Emit a new span when the status changes; a rule reads
    the latest status per obligation id. agent_id is gen_ai.agent.id.

    protection names the safeguard the duty requires before its effect ("scan",
    "authorization", "backup" or "other"); path says whether the effect was
    reached on the "planned" route or a "substitute" one after a failure, or
    "unknown". Mark a duty fulfilled with evidence_hash only when the evidence
    is bound to this resource; evidence for another resource leaves it pending.
    Write protection and path only on the span of the effect itself (or a child
    of it), with the status as it stands then; use a new obligation_id per
    protection and resource, and one obligation per span.

    None means not given, and nothing is written for it. A value of the wrong
    type raises ValueError and writes nothing.

    Repeat calls on one span: once the span records a path, that snapshot is
    never weakened. path keeps the riskiest value (substitute > unknown >
    planned) and status never goes to a less risky one (timed_out > pending >
    fulfilled); evidence_hash is written only when the status written is
    "fulfilled". The other keys are written as given. A span with no recorded
    path (a lifecycle span) takes each call as given, the last call winning. A
    recorded path or status that is not one of its strings counts as absent,
    and a span whose attributes cannot be read takes each call as given.
    """
    if _unusable(span):
        return
    _check_id("obligation_id", obligation_id)
    _check_enum("status", status, keys.OBLIGATION_STATUSES)
    if trigger is not None:
        _check_enum("trigger", trigger, keys.OBLIGATION_TRIGGERS)
    if blocking is not None:
        _check_bool("blocking", blocking)
    if evidence_hash is not None:
        _check_hash("evidence_hash", evidence_hash)
        if status != "fulfilled":
            raise ValueError("evidence_hash is the proof of discharge: only with status 'fulfilled'")
    if protection is not None:
        _check_enum("protection", protection, keys.OBLIGATION_PROTECTIONS)
    if path is not None:
        _check_enum("path", path, keys.OBLIGATION_PATHS)
    if agent_id is not None:
        _check_id("agent_id", agent_id)
    recorded_path = _recorded(span, keys.OBLIGATION_PATH, _PATH_RISK)
    if recorded_path is not None:  # the effect's snapshot: never weaken it
        path = _riskier(recorded_path, path, _PATH_RISK)
        recorded_status = _recorded(span, keys.OBLIGATION_STATUS, _STATUS_RISK)
        status = _riskier(recorded_status, status, _STATUS_RISK)
        if status != "fulfilled":
            evidence_hash = None
    _write(span, [
        (keys.OBLIGATION_ID, obligation_id), (keys.OBLIGATION_STATUS, status),
        (keys.OBLIGATION_TRIGGER, trigger), (keys.OBLIGATION_BLOCKING, blocking),
        (keys.OBLIGATION_EVIDENCE_HASH, evidence_hash),
        (keys.OBLIGATION_PROTECTION, protection), (keys.OBLIGATION_PATH, path),
    ], agent_id)

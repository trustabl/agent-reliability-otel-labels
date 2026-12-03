"""Agentic Identity, Admitter, Bound Estate, Collaboration and Intent labels.

Emitted by the control plane (or a PEP) on spans it already creates. Nothing
here starts a span. The agent is gen_ai.agent.id (the `agent_id` argument).
Ids, hashes, enums, counts and booleans only: no prompts, no contract text.
Names and enum values are from sections 2.2, 2.8, 2.10, 2.18 and 2.19 of the
Trustabl OTEL Labels and Rules Complete Collection; see spec/keys.json,
"feature_labels_d" (two labels are renamed, one is skipped, and why).

No helper writes a key the spec lists under "not_emitted_here" (trustabl.
contract_id, contract_hash, agent.id, bind.method, verdict, constraint.id).

A label that is not given is not written: absent beats wrong. Bad input is
rejected only when tracing is on, like every other helper in this library.
"""

import re

from agent_reliability_otel_labels import keys
from agent_reliability_otel_labels.spans import _unusable

AGENT_ID = "gen_ai.agent.id"

_ID = re.compile(r"[A-Za-z0-9][A-Za-z0-9_.:/-]{0,63}")
_SHA256 = re.compile(r"[0-9a-f]{64}")
_PROFILE = re.compile(r"[A-Za-z0-9][A-Za-z0-9_.:/@+-]{0,63}")
_EXTRACTOR = re.compile(r"[A-Za-z0-9][A-Za-z0-9_.:/-]{0,40}( [A-Za-z0-9][A-Za-z0-9_.:/+-]{0,40})?")


def _id(label, v):
    if not isinstance(v, str) or not _ID.fullmatch(v):
        raise ValueError(f"{label} must be an id of 1-64 characters (letters, digits, _ . : / -), "
                         f"got {v!r}")


def _hash(label, v):
    if not isinstance(v, str) or not _SHA256.fullmatch(v):
        raise ValueError(f"{label} must be a lowercase sha256 hex digest (64 chars)")


def _bool(label, v):
    if not isinstance(v, bool):
        raise ValueError(f"{label} must be a bool, got {v!r}")


def _flag(label, v):
    if v is not True:
        raise ValueError(f"{label} is a flag: only True is accepted (absent means false), got {v!r}")


def _count(label, v):
    if isinstance(v, bool) or not isinstance(v, int) or v < 0:
        raise ValueError(f"{label} must be an integer >= 0, got {v!r}")


def _enum(allowed):
    def check(label, v):
        if v not in allowed:
            raise ValueError(f"{label} must be one of {sorted(allowed)}, got {v!r}")
    return check


def _pattern(rx, what):
    def check(label, v):
        if not isinstance(v, str) or not rx.fullmatch(v) or len(v) > 64:
            raise ValueError(f"{label} must be {what}, got {v!r}")
    return check


_profile = _pattern(_PROFILE, "a profile token of 1-64 characters (letters, digits, _ . : / @ + -)")
_extractor = _pattern(_EXTRACTOR, "a name, optionally followed by one space and a version")


def _emit(fn, span, fields, agent_id, required=()):
    """fields: (kwarg, key, checker, value). Validate all, then write the given ones."""
    if _unusable(span):
        return
    given = [(n, k, c, v) for n, k, c, v in fields if v is not None]
    for name in required:
        if not any(n == name for n, _, _, _ in given):
            raise ValueError(f"{fn} needs {name}")
    if not given:
        raise ValueError(f"{fn} needs at least one label")
    for n, _, c, v in given:
        c(n, v)
    if agent_id is not None:
        _id("agent_id", agent_id)
    for _, k, _, v in given:
        span.set_attribute(k, v)
    if agent_id is not None:
        span.set_attribute(AGENT_ID, agent_id)


def mark_identity(span, *, delegator_id=None, snapshot_minted_at=None, snapshot_hash=None,
                  binding_kind=None, child_within_parent=None, debt_code=None,
                  ans_binding=None, mismatch=None, agent_id=None):
    """Label the span with the Agentic Identity state.

    delegator_id is who the agent acts for, snapshot_minted_at when the
    DelegationRecord was minted (integer Unix epoch seconds), snapshot_hash its
    sha256, binding_kind the ceiling's source ("okta_user", "entra_agent_id",
    "ans", "ad" or "aws_role"), child_within_parent whether the child is inside
    its parent's ceiling (False is a real answer), debt_code "IDENTITY_STALE",
    "IDENTITY_NEQ_RUNTIME" or "CEILING_UNKNOWN". ans_binding and mismatch are
    flags: only True is accepted. agent_id is gen_ai.agent.id.
    """
    _emit("mark_identity", span, [
        ("delegator_id", keys.IDENTITY_DELEGATOR_ID, _id, delegator_id),
        ("snapshot_minted_at", keys.IDENTITY_SNAPSHOT_MINTED_AT, _count, snapshot_minted_at),
        ("snapshot_hash", keys.IDENTITY_SNAPSHOT_HASH, _hash, snapshot_hash),
        ("binding_kind", keys.IDENTITY_BINDING_KIND, _enum(keys.IDENTITY_BINDING_KINDS), binding_kind),
        ("child_within_parent", keys.IDENTITY_CHILD_WITHIN_PARENT, _bool, child_within_parent),
        ("debt_code", keys.IDENTITY_DEBT_CODE, _enum(keys.IDENTITY_DEBT_CODES), debt_code),
        ("ans_binding", keys.IDENTITY_ANS_BINDING, _flag, ans_binding),
        ("mismatch", keys.IDENTITY_MISMATCH, _flag, mismatch),
    ], agent_id)


def mark_admission(span, *, verdict=None, expansion_reason=None, cert_id=None,
                   cert_policy_hash=None, session_band=None, obligations_pending=None,
                   dspm_graph_epoch=None, dspm_residual_verdict=None, probe_pattern=None,
                   payload_type=None, agent_id=None):
    """Label the span with an Admitter outcome and session risk state.

    verdict is "allow", "allow_obligations", "deny" or "escalate";
    expansion_reason the refused emergent path (an id such as
    "joint_capability_crm_to_email"); cert_id the leaf certificate and
    cert_policy_hash the policy it is bound to; session_band "baseline" or
    "elevated"; obligations_pending the count of unsatisfied duties (0 is
    written); dspm_graph_epoch the DSPM epoch (integer Unix epoch seconds);
    dspm_residual_verdict "deny" or "abstain"; probe_pattern "ceiling_probe" or
    "distributed_probe"; payload_type "handle", "predicate-result" or "raw".
    agent_id is gen_ai.agent.id.
    """
    _emit("mark_admission", span, [
        ("verdict", keys.ADMIT_VERDICT, _enum(keys.ADMIT_VERDICTS), verdict),
        ("expansion_reason", keys.ADMIT_EXPANSION_REASON, _id, expansion_reason),
        ("cert_id", keys.CERT_ID, _id, cert_id),
        ("cert_policy_hash", keys.CERT_POLICY_HASH, _hash, cert_policy_hash),
        ("session_band", keys.SESSION_BAND, _enum(keys.SESSION_BANDS), session_band),
        ("obligations_pending", keys.SESSION_OBLIGATIONS_PENDING, _count, obligations_pending),
        ("dspm_graph_epoch", keys.DSPM_GRAPH_EPOCH, _count, dspm_graph_epoch),
        ("dspm_residual_verdict", keys.DSPM_RESIDUAL_VERDICT,
         _enum(keys.DSPM_RESIDUAL_VERDICTS), dspm_residual_verdict),
        ("probe_pattern", keys.PROBE_PATTERN, _enum(keys.PROBE_PATTERNS), probe_pattern),
        ("payload_type", keys.PAYLOAD_TYPE, _enum(keys.PAYLOAD_TYPES), payload_type),
    ], agent_id)


def mark_bound_estate(span, *, bind_id, policy_hash=None, cert_status=None, budget_band=None,
                      agent_id=None):
    """Label the span with a Bound Estate record.

    bind_id is the estate primary key, policy_hash the accepted pack's sha256,
    cert_status "yes" or "no" (can it have sessions), budget_band "ok",
    "warn80" or "cap". trustabl.bind.method is the collector's and the runtime
    binder's key and is never written here. agent_id is gen_ai.agent.id.
    """
    _emit("mark_bound_estate", span, [
        ("bind_id", keys.BIND_ID, _id, bind_id),
        ("policy_hash", keys.BIND_POLICY_HASH, _hash, policy_hash),
        ("cert_status", keys.BIND_CERT_STATUS, _enum(keys.BIND_CERT_STATUSES), cert_status),
        ("budget_band", keys.BIND_BUDGET_BAND, _enum(keys.BIND_BUDGET_BANDS), budget_band),
    ], agent_id, required=("bind_id",))


def mark_edge(span, *, edge_type, expansion_reason=None, agent_id=None):
    """Label the span with a Composition Map edge.

    edge_type is "session", "refused", "shared_store" or "spawn";
    expansion_reason says why a "refused" edge was refused (an id such as
    "joint_capability_crm_to_email"). agent_id is gen_ai.agent.id.
    """
    _emit("mark_edge", span, [
        ("edge_type", keys.EDGE_TYPE, _enum(keys.EDGE_TYPES), edge_type),
        ("expansion_reason", keys.EDGE_EXPANSION_REASON, _id, expansion_reason),
    ], agent_id, required=("edge_type",))


def mark_collaboration(span, *, collab_contract_id=None, parent_contract_id=None,
                       message_type=None, data_class=None, visibility_scope=None, task_id=None,
                       goal_id=None, subagent=None, assessment_id=None, agent_id=None):
    """Label the span with a Collaboration Contract protocol step.

    collab_contract_id is the collaboration contract (written as
    trustabl.collab.contract_id: trustabl.contract_id is the deployment's
    compiled contract and is not written here), parent_contract_id the
    delegation parent, message_type a token such as "WorkPacket", "TaskAssign"
    or "Settle", data_class the enforced class, visibility_scope the result
    filter, task_id, goal_id and assessment_id ids. subagent is a flag: only
    True is accepted. agent_id is gen_ai.agent.id.
    """
    _emit("mark_collaboration", span, [
        ("collab_contract_id", keys.COLLAB_CONTRACT_ID, _id, collab_contract_id),
        ("parent_contract_id", keys.PARENT_CONTRACT_ID, _id, parent_contract_id),
        ("message_type", keys.MESSAGE_TYPE, _id, message_type),
        ("data_class", keys.DATA_CLASS, _id, data_class),
        ("visibility_scope", keys.VISIBILITY_SCOPE, _id, visibility_scope),
        ("task_id", keys.TASK_ID, _id, task_id),
        ("goal_id", keys.GOAL_ID, _id, goal_id),
        ("subagent", keys.SUBAGENT, _flag, subagent),
        ("assessment_id", keys.ASSESSMENT_ID, _id, assessment_id),
    ], agent_id)


def mark_intent(span, *, rule_id=None, rule_source=None, task_profile=None,
                enforcement_strength=None, extractor_version=None, agent_id=None):
    """Label the span with Intent Extractor provenance.

    rule_id is the deciding rule (written as trustabl.intent.rule_id, an id
    such as "r-017"), rule_source "config", "observed", "owner", "baseline" or
    "analyzer", task_profile the narrowing profile (such as "repo-work@2"),
    enforcement_strength an integer >= 0 (0 is written), extractor_version the
    extractor and version (such as "config-parser 0.3.1"). The approved
    contract hash is trustabl.contract_hash, set by the deployment; it is not
    written here. agent_id is gen_ai.agent.id.
    """
    _emit("mark_intent", span, [
        ("rule_id", keys.INTENT_RULE_ID, _id, rule_id),
        ("rule_source", keys.RULE_SOURCE, _enum(keys.RULE_SOURCES), rule_source),
        ("task_profile", keys.TASK_PROFILE, _profile, task_profile),
        ("enforcement_strength", keys.ENFORCEMENT_STRENGTH, _count, enforcement_strength),
        ("extractor_version", keys.EXTRACTOR_VERSION, _extractor, extractor_version),
    ], agent_id)

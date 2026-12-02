"""CoT Evidence, Digital Twin / RSI, Parameterized Template, Data-Aware and Handshake labels.

Emitted by the control plane, a PEP or an endpoint agent on spans it already
creates. Nothing here starts a span. The agent is identified by gen_ai.agent.id
(the `agent_id` argument), not by a trustabl.* key. Ids, hashes, enums, numbers
and booleans only: no chain-of-thought text, no detected values, no prompts, no
policy text. Every name and enum value is from sections 2.12 to 2.15 and 2.17
of the Trustabl OTEL Labels and Rules Complete Collection; see spec/keys.json,
"feature_labels_c".

A label that is not given is not written: absent beats wrong. Bad input is
rejected only when tracing is on, like every other helper in this library.
"""

import math
import re

from agent_reliability_otel_labels import keys
from agent_reliability_otel_labels.fingerprint import canonical_fp
from agent_reliability_otel_labels.spans import _unusable

AGENT_ID = "gen_ai.agent.id"

# Ids and tags are short and carry no whitespace, so prose cannot travel in one.
# The library's hygiene test bounds every string at 64.
_ID = re.compile(r"[A-Za-z0-9][A-Za-z0-9_.:/-]{0,63}")
_TAG = re.compile(r"[a-z][a-z0-9_]{0,63}")
_SHA256 = re.compile(r"[0-9a-f]{64}")
# A standard entity class (US_SSN). A customer-defined entity is never written by name: the helper
# writes "custom:" and a short fingerprint of the name (see _custom_entity).
_ENTITY = re.compile(r"[A-Z][A-Z0-9_]{0,63}")


def _check_enum(label, value, allowed):
    if value not in allowed:
        raise ValueError(f"{label} must be one of {sorted(allowed)}, got {value!r}")


def _check_id(label, value):
    if not isinstance(value, str) or not _ID.fullmatch(value):
        raise ValueError(f"{label} must be an id of 1-64 characters (letters, digits, _ . : / -), "
                         f"got {value!r}")


def _check_tag(label, value):
    if not isinstance(value, str) or not _TAG.fullmatch(value):
        raise ValueError(f"{label} must be a lower snake case tag of 1-64 characters, "
                         f"got {value!r}")


def _check_entity(label, value):
    if not isinstance(value, str) or not _ENTITY.fullmatch(value):
        raise ValueError(f"{label} must be a standard entity class such as US_SSN (upper snake "
                         f"case); pass a customer-defined entity as custom_entity, got {value!r}")


def _custom_entity(name):
    """custom: and the 16-hex fingerprint of the name, the same fingerprint style as the tool
    labels. The name itself is never written."""
    if not isinstance(name, str) or not name:
        raise ValueError("custom_entity must be a non-empty string")
    return "custom:" + canonical_fp(name)


def _check_hash(label, value):
    if not isinstance(value, str) or not _SHA256.fullmatch(value):
        raise ValueError(f"{label} must be a lowercase sha256 hex digest (64 chars)")


def _check_bool(label, value):
    if not isinstance(value, bool):
        raise ValueError(f"{label} must be a bool, got {value!r}")


def _check_number(label, value, minimum=None, maximum=None):
    if (isinstance(value, bool) or not isinstance(value, (int, float))
            or not math.isfinite(value)
            or (minimum is not None and value < minimum)
            or (maximum is not None and value > maximum)):
        if minimum is None:
            bound = "(any sign)"
        elif maximum is None:
            bound = f">= {minimum}"
        else:
            bound = f"between {minimum} and {maximum}"
        raise ValueError(f"{label} must be a finite number {bound}, got {value!r}")


def _check_count(label, value):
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


def mark_cot_evidence(span, *, present=None, faithfulness_score=None,
                      causal_load_bearing_pct=None, early_answer=None, verifier_result=None,
                      finding_id=None, risk_annotation=None, agent_id=None):
    """Label the span with a chain-of-thought interrogation result.

    present says a CoT was emitted. faithfulness_score is the behavioral
    faithfulness (0 to 1), causal_load_bearing_pct the white-box measurement
    (0 to 100), early_answer whether the answer was settled early,
    verifier_result "pass" or "fail", finding_id a qualitative finding and
    risk_annotation an emergent-risk tag such as "authority_leakage". Zero and
    False are real answers. Never pass the CoT itself. agent_id is gen_ai.agent.id.
    """
    if _unusable(span):
        return
    pairs = [
        (keys.COT_PRESENT, present), (keys.COT_FAITHFULNESS_SCORE, faithfulness_score),
        (keys.COT_CAUSAL_LOAD_BEARING_PCT, causal_load_bearing_pct),
        (keys.COT_EARLY_ANSWER, early_answer), (keys.COT_VERIFIER_RESULT, verifier_result),
        (keys.EBTE_FINDING_ID, finding_id), (keys.COMPOSITION_RISK_ANNOTATION, risk_annotation),
    ]
    _need_one("mark_cot_evidence", pairs)
    if present is not None:
        _check_bool("present", present)
    if faithfulness_score is not None:
        _check_number("faithfulness_score", faithfulness_score, 0, 1)
    if causal_load_bearing_pct is not None:
        _check_number("causal_load_bearing_pct", causal_load_bearing_pct, 0, 100)
    if early_answer is not None:
        _check_bool("early_answer", early_answer)
    if verifier_result is not None:
        _check_enum("verifier_result", verifier_result, keys.COT_VERIFIER_RESULTS)
    if finding_id is not None:
        _check_id("finding_id", finding_id)
    if risk_annotation is not None:
        _check_tag("risk_annotation", risk_annotation)
    if agent_id is not None:
        _check_id("agent_id", agent_id)
    _write(span, pairs, agent_id)


def mark_digital_twin(span, *, run_id=None, expansion_count=None, utility_delta_pct=None,
                      rsi_iteration=None, rsi_accepted=None, agent_id=None):
    """Label the span with a Digital Twin run and its RSI loop.

    run_id is the twin execution, expansion_count the unauthorized joints found
    (0 is written), utility_delta_pct the task-success change (negative when it
    fell), rsi_iteration the loop count and rsi_accepted the clean bill of health
    (False is a real answer). agent_id is gen_ai.agent.id.
    """
    if _unusable(span):
        return
    pairs = [
        (keys.TWIN_RUN_ID, run_id), (keys.TWIN_EXPANSION_COUNT, expansion_count),
        (keys.TWIN_UTILITY_DELTA_PCT, utility_delta_pct), (keys.RSI_ITERATION, rsi_iteration),
        (keys.RSI_ACCEPTED, rsi_accepted),
    ]
    _need_one("mark_digital_twin", pairs)
    if run_id is not None:
        _check_id("run_id", run_id)
    if expansion_count is not None:
        _check_count("expansion_count", expansion_count)
    if utility_delta_pct is not None:
        _check_number("utility_delta_pct", utility_delta_pct)
    if rsi_iteration is not None:
        _check_count("rsi_iteration", rsi_iteration)
    if rsi_accepted is not None:
        _check_bool("rsi_accepted", rsi_accepted)
    if agent_id is not None:
        _check_id("agent_id", agent_id)
    _write(span, pairs, agent_id)


def mark_template_binding(span, *, template_id=None, version=None, specialization_hash=None,
                          build_time=None, exception_clause_id=None, agent_id=None):
    """Label the span with the Parameterized Template an agent was bound from.

    template_id and version name the template at bind, specialization_hash is the
    sha256 of the canonical specialization bundle, build_time is True when it was
    pinned at build and False when pinned at launch, exception_clause_id the
    explicit exception that applied. agent_id is gen_ai.agent.id.
    """
    if _unusable(span):
        return
    pairs = [
        (keys.TEMPLATE_ID, template_id), (keys.TEMPLATE_VERSION, version),
        (keys.SPECIALIZATION_HASH, specialization_hash),
        (keys.SPECIALIZATION_BUILD_TIME, build_time),
        (keys.EXCEPTION_CLAUSE_ID, exception_clause_id),
    ]
    _need_one("mark_template_binding", pairs)
    if template_id is not None:
        _check_id("template_id", template_id)
    if version is not None:
        _check_id("version", version)
    if specialization_hash is not None:
        _check_hash("specialization_hash", specialization_hash)
    if build_time is not None:
        _check_bool("build_time", build_time)
    if exception_clause_id is not None:
        _check_id("exception_clause_id", exception_clause_id)
    if agent_id is not None:
        _check_id("agent_id", agent_id)
    _write(span, pairs, agent_id)


def mark_data_policy(span, *, detected_entity=None, custom_entity=None, action=None,
                     routing_target=None, confidence=None, source=None, agent_id=None):
    """Label the span with a Data-Aware Policy decision.

    detected_entity is a standard entity class ("US_SSN"). custom_entity is the
    NAME of a customer-defined entity: it is never written; the helper writes
    "custom:" and a 16-hex fingerprint of it, so the same name always gives the
    same value. Pass one of the two, not both. Never the value found. action is "mask",
    "redact", "block" or "route_local", routing_target "local_model" or "public",
    confidence the detection confidence (0 to 1; 0 is written) and source
    "presidio", "purview" or "schema". agent_id is gen_ai.agent.id.
    """
    if _unusable(span):
        return
    if detected_entity is not None and custom_entity is not None:
        raise ValueError("pass detected_entity or custom_entity, not both")
    entity = detected_entity
    if custom_entity is not None and not _unusable(span):
        entity = _custom_entity(custom_entity)
    pairs = [
        (keys.DATA_DETECTED_ENTITY, entity), (keys.DATA_ACTION, action),
        (keys.DATA_ROUTING_TARGET, routing_target), (keys.DATA_CONFIDENCE, confidence),
        (keys.DATA_SOURCE, source),
    ]
    _need_one("mark_data_policy", pairs)
    if detected_entity is not None:
        _check_entity("detected_entity", detected_entity)
    if action is not None:
        _check_enum("action", action, keys.DATA_ACTIONS)
    if routing_target is not None:
        _check_enum("routing_target", routing_target, keys.DATA_ROUTING_TARGETS)
    if confidence is not None:
        _check_number("confidence", confidence, 0, 1)
    if source is not None:
        _check_enum("source", source, keys.DATA_SOURCES)
    if agent_id is not None:
        _check_id("agent_id", agent_id)
    _write(span, pairs, agent_id)


def mark_attestation(span, *, jti=None, constraints_hash=None, handoff_mode=None,
                     good_citizen_policy_hash=None, confirmation_hitl=None, agent_id=None):
    """Label the span with a Handshake / cross-org attestation.

    jti is the revocation id, constraints_hash the sha256 of the disclosed
    bounds, handoff_mode the boundary stop (a lower snake case tag such as
    "threshold"), good_citizen_policy_hash the sha256 of the pinned provider terms
    and confirmation_hitl whether the private-key step required a human in the
    loop (False is a real answer). agent_id is gen_ai.agent.id.
    """
    if _unusable(span):
        return
    pairs = [
        (keys.ATTESTATION_JTI, jti), (keys.ATTESTATION_CONSTRAINTS_HASH, constraints_hash),
        (keys.HANDOFF_MODE, handoff_mode),
        (keys.GOOD_CITIZEN_POLICY_HASH, good_citizen_policy_hash),
        (keys.CONFIRMATION_HITL, confirmation_hitl),
    ]
    _need_one("mark_attestation", pairs)
    if jti is not None:
        _check_id("jti", jti)
    if constraints_hash is not None:
        _check_hash("constraints_hash", constraints_hash)
    if handoff_mode is not None:
        _check_tag("handoff_mode", handoff_mode)
    if good_citizen_policy_hash is not None:
        _check_hash("good_citizen_policy_hash", good_citizen_policy_hash)
    if confirmation_hitl is not None:
        _check_bool("confirmation_hitl", confirmation_hitl)
    if agent_id is not None:
        _check_id("agent_id", agent_id)
    _write(span, pairs, agent_id)

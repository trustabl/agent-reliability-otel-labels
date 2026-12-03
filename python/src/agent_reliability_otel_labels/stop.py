"""Stop Everywhere labels: a stop command, each PEP's result, residual activity, resume.

Emitted by the Console, endpoint agent, hooks or launcher on spans they already
create. Nothing here starts a span. The stopped agent is identified by
gen_ai.agent.id (the `agent_id` argument), not by a trustabl.* key. Ids and
enums only: no tool arguments, prompts, policy text or error messages.

trustabl.stop.command_id, .scope, .pep_status, .reversible and trustabl.pep
come from the Complete Collection (section 2.7). trustabl.stop.pep_reason,
.duration_s, .residual_activity and .resumed are PROPOSED and not yet in the
attribute spec; see spec/keys.json, "stop_everywhere".
"""

import math

from agent_reliability_otel_labels import keys
from agent_reliability_otel_labels.spans import _unusable

AGENT_ID = "gen_ai.agent.id"


def _check_enum(label, value, allowed):
    if value not in allowed:
        raise ValueError(f"{label} must be one of {sorted(allowed)}, got {value!r}")


def _check_id(label, value):
    if not isinstance(value, str) or not value:
        raise ValueError(f"{label} must be a non-empty string, got {value!r}")


def _check_duration(duration_s):
    if (isinstance(duration_s, bool) or not isinstance(duration_s, (int, float))
            or not math.isfinite(duration_s) or duration_s < 0):
        raise ValueError(f"duration_s must be a finite number of seconds >= 0, got {duration_s!r}")


def mark_stop_command(span, *, command_id, scope, reversible=None, agent_id=None,
                      duration_s=None):
    """Label the span for one stop command.

    scope is "instance", "class" or "owner". reversible is written when given
    (True or False are both real answers). duration_s is the PROPOSED overall
    time to stop, in seconds; it belongs on the command span, which carries no
    trustabl.pep. agent_id is the stopped agent (gen_ai.agent.id).
    """
    if _unusable(span):
        return
    _check_id("command_id", command_id)
    _check_enum("scope", scope, keys.STOP_SCOPES)
    if reversible is not None and not isinstance(reversible, bool):
        raise ValueError(f"reversible must be a bool, got {reversible!r}")
    if duration_s is not None:
        _check_duration(duration_s)
    if agent_id is not None:
        _check_id("agent_id", agent_id)

    span.set_attribute(keys.STOP_COMMAND_ID, command_id)
    span.set_attribute(keys.STOP_SCOPE, scope)
    if reversible is not None:
        span.set_attribute(keys.STOP_REVERSIBLE, reversible)
    if duration_s is not None:
        span.set_attribute(keys.STOP_DURATION_S, float(duration_s))
    if agent_id is not None:
        span.set_attribute(AGENT_ID, agent_id)


def mark_stop_pep(span, *, command_id, pep, status, agent_id=None, reason=None,
                  duration_s=None):
    """Label one enforcement point's result for a stop command.

    status is "acked", "failed" or "pending". reason (PROPOSED) says why a PEP
    is pending or failed - "offline", "already_disabled" or "error" - and is
    refused with "acked", where there is nothing to explain. duration_s
    (PROPOSED) is this PEP's time to stop, in seconds. agent_id is the stopped
    agent (gen_ai.agent.id). Emit a new span or event when a pending PEP later
    acks; a rule reads the latest status per command and PEP.
    """
    if _unusable(span):
        return
    _check_id("command_id", command_id)
    _check_enum("pep", pep, keys.PEPS)
    _check_enum("status", status, keys.STOP_PEP_STATUSES)
    if reason is not None:
        _check_enum("reason", reason, keys.STOP_PEP_REASONS)
        if status == "acked":
            raise ValueError("reason is for a pending or failed PEP, not an acked one")
    if duration_s is not None:
        _check_duration(duration_s)
    if agent_id is not None:
        _check_id("agent_id", agent_id)

    span.set_attribute(keys.STOP_COMMAND_ID, command_id)
    span.set_attribute(keys.PEP, pep)
    span.set_attribute(keys.STOP_PEP_STATUS, status)
    if reason is not None:
        span.set_attribute(keys.STOP_PEP_REASON, reason)
    if duration_s is not None:
        span.set_attribute(keys.STOP_DURATION_S, float(duration_s))
    if agent_id is not None:
        span.set_attribute(AGENT_ID, agent_id)


def mark_stop_residual(span, *, command_id, agent_id=None):
    """PROPOSED. Flag a span as activity by an agent after its stop was confirmed."""
    if _unusable(span):
        return
    _check_id("command_id", command_id)
    if agent_id is not None:
        _check_id("agent_id", agent_id)
    span.set_attribute(keys.STOP_COMMAND_ID, command_id)
    span.set_attribute(keys.STOP_RESIDUAL_ACTIVITY, True)
    if agent_id is not None:
        span.set_attribute(AGENT_ID, agent_id)


def mark_stop_resumed(span, *, command_id, agent_id=None):
    """PROPOSED. Flag the span that resumes (reverses) a stop command."""
    if _unusable(span):
        return
    _check_id("command_id", command_id)
    if agent_id is not None:
        _check_id("agent_id", agent_id)
    span.set_attribute(keys.STOP_COMMAND_ID, command_id)
    span.set_attribute(keys.STOP_RESUMED, True)
    if agent_id is not None:
        span.set_attribute(AGENT_ID, agent_id)

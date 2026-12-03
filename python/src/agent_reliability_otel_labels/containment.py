"""Graduated Containment labels: hook status, containment level, ceiling hits, goal blocked.

Emitted by the endpoint hooks or local supervisor (Local) and the control plane (CP) on spans
they already create. Nothing here starts a span. The agent is identified by gen_ai.agent.id (the
`agent_id` argument), not by a trustabl.* key. Booleans and enums only: no prompts, paths, tool
arguments or policy text. Names are from section 2.1 of the Complete Collection.

Each label is written only when given. True and False are both real answers for a boolean.
"""

from agent_reliability_otel_labels import keys
from agent_reliability_otel_labels._validate import check_agent_id, check_bool, check_enum
from agent_reliability_otel_labels.spans import _unusable

AGENT_ID = "gen_ai.agent.id"


def mark_containment(span, *, agent_id=None, containment_level=None, hook_status=None,
                     policy_ceiling_hit=None, unsandboxed_run=None, bridge_access=None,
                     goal_blocked=None):
    """Label a span with the agent's containment state.

    containment_level is "discover", "constrain", "isolate" or "graduate" (the control plane
    writes it). hook_status is "enabled" or "disabled" (the endpoint writes it). The rest are
    booleans: policy_ceiling_hit (the agent tried to exceed its ceiling), unsandboxed_run (it ran
    outside any sandbox), bridge_access (the Level-3 file bridge was used) and goal_blocked (a
    constrained agent could not reach a goal it could when only discovered).
    """
    if _unusable(span):
        return
    if agent_id is not None:
        check_agent_id(agent_id)
    if containment_level is not None:
        check_enum("containment_level", containment_level, keys.CONTAINMENT_LEVELS)
    if hook_status is not None:
        check_enum("hook_status", hook_status, keys.HOOK_STATUSES)
    flags = (
        (keys.POLICY_CEILING_HIT, "policy_ceiling_hit", policy_ceiling_hit),
        (keys.UNSANDBOXED_RUN, "unsandboxed_run", unsandboxed_run),
        (keys.BRIDGE_ACCESS, "bridge_access", bridge_access),
        (keys.GOAL_BLOCKED, "goal_blocked", goal_blocked),
    )
    for _, label, value in flags:
        if value is not None:
            check_bool(label, value)

    if agent_id is not None:
        span.set_attribute(AGENT_ID, agent_id)
    if containment_level is not None:
        span.set_attribute(keys.CONTAINMENT_LEVEL, containment_level)
    if hook_status is not None:
        span.set_attribute(keys.HOOK_STATUS, hook_status)
    for key, _, value in flags:
        if value is not None:
            span.set_attribute(key, value)

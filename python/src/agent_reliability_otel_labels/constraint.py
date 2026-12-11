"""Labelling a tool call with the decision an enforcement point made about it.

The OWASP ACS Guardian answers each tool call with a trustabl_constraint
object. The host owns the execute_tool span, so the host copies that object
onto it here. Nothing is decided in this library: it only refuses to write a
value it does not recognise.
"""

from agent_reliability_otel_labels import keys
from agent_reliability_otel_labels.spans import _UNREADABLE, _existing, _unusable

#: The keys mark_constraint copies and the values each may hold. Anything else
#: in an answer is left behind.
_CONSTRAINT_VALUES = (
    (keys.CONSTRAINT_DECISION, keys.CONSTRAINT_DECISIONS),
    (keys.CONSTRAINT_KIND, keys.CONSTRAINT_KINDS),
    (keys.CONSTRAINT_REASON_CODE, keys.CONSTRAINT_REASON_CODES),
)


def mark_constraint(span, labels):
    """Copy the trustabl_constraint object from a Guardian's answer onto one
    execute_tool span.

    labels is that object as decoded from JSON. Each key is copied only when its
    value is a string the attribute spec defines; every other key and value is
    dropped, never raised, because the answer comes from another process at run
    time and a workload must not fail on it.

    Nothing is written when there is no valid decision (a kind or reason without
    its decision is half a claim), or when the span already carries a decision
    (one decision per span: mixing two answers would describe a decision nobody
    made). A missing kind stays missing: it means no check examined the call,
    and a rule reads exactly that.
    """
    if _unusable(span) or not isinstance(labels, dict) or not labels:
        return
    earlier = _existing(span, keys.CONSTRAINT_DECISION)
    if earlier is not None and earlier is not _UNREADABLE:
        return
    attrs = {}
    for key, allowed in _CONSTRAINT_VALUES:
        value = labels.get(key)
        if isinstance(value, str) and value in allowed:
            attrs[key] = value
    if keys.CONSTRAINT_DECISION not in attrs:
        return
    span.set_attributes(attrs)

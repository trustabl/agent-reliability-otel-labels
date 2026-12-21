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

    trustabl.constraint.data_class may be one class or a list of them; it is
    written as a sorted list of the classes the spec defines, each once, and left
    off when none is.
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
    classes = _data_classes(labels.get(keys.CONSTRAINT_DATA_CLASS))
    if classes:
        attrs[keys.CONSTRAINT_DATA_CLASS] = classes
    span.set_attributes(attrs)


#: The error.type mark_guardian_unreachable writes.
ERROR_TYPE_GUARDIAN_UNREACHABLE = "guardian_unreachable"

#: OpenTelemetry's error.type, not a trustabl.* key.
_ERROR_TYPE = "error.type"


def mark_guardian_unreachable(span):
    """Label one execute_tool span: a tool call the host refused because it asked
    the Guardian and got no answer (OWASP ACS on_decision_failure: deny). It writes
    trustabl.constraint.decision "deny" and reason_code GUARDIAN_UNREACHABLE, so
    the rules count an outage apart from a policy denial, and OpenTelemetry's
    error.type "guardian_unreachable" when the span has none and its attributes
    can be read (error.type is OTel's key, so one already there is never
    overwritten). The cause of the failure is not written: a timeout or
    connection message can name a host. Nothing is written when the span already
    carries a decision.
    """
    if _unusable(span):
        return
    earlier = _existing(span, keys.CONSTRAINT_DECISION)
    if earlier is not None and earlier is not _UNREADABLE:
        return
    mark_constraint(span, {
        keys.CONSTRAINT_DECISION: "deny",
        keys.CONSTRAINT_REASON_CODE: keys.REASON_GUARDIAN_UNREACHABLE,
    })
    if _existing(span, _ERROR_TYPE) is None:
        span.set_attribute(_ERROR_TYPE, ERROR_TYPE_GUARDIAN_UNREACHABLE)


def _data_classes(value):
    """Read the data class from an answer: a string or a list of strings, as JSON
    decodes it. Keep the classes the spec defines, each once, sorted, so one set
    of classes is always written the same way."""
    if isinstance(value, str):
        value = [value]
    if not isinstance(value, (list, tuple)):
        return []
    return sorted({c for c in value if isinstance(c, str) and c in keys.CONSTRAINT_DATA_CLASSES})

"""Agent handoff, on the receiving agent's span.

Records in what form an agent took in context handed over by another agent,
and whether that context was checked on the receiving side before the
receiver generated from it. Written by the receiving host on the receiving
agent's span (its invoke_agent span, else the model call that consumed the
handed-over context) when it takes the context in, never on the sender's span.

Observe, don't infer: label what the host observed it took in (with AVP, the
negotiated SessionInfo), never the call's arguments or settings; a host that
cannot observe it does not call.

A text handoff writes medium only and rejects mapper and target_guard; any
other medium requires both. Repeat calls on one span keep the riskiest: a
text call after a non-text one writes nothing, differing non-text media
become other, mapper keeps unpinned > pinned > none, and a none target_guard
sticks. On a span whose attributes cannot be read, a text call writes nothing.

Enums only: no cache bytes, state, model hash, map id or mapper identifier.
"""

from agent_reliability_otel_labels import keys
from agent_reliability_otel_labels.spans import _UNREADABLE, _existing, _unusable

#: Riskiest wins: a translation nobody checked over a checked one over none.
_MAPPER_RISK = {"none": 0, "pinned": 1, "unpinned": 2}


def _check(name, value, allowed):
    if not isinstance(value, str) or value not in allowed:
        raise ValueError(f"agent handoff {name} must be one of {sorted(allowed)}, got {value!r}")


def _known(span, key, allowed):
    """The recorded value when it is one of its strings, else None."""
    value = _existing(span, key)
    return value if isinstance(value, str) and value in allowed else None


def mark_agent_handoff(span, *, medium, mapper=None, target_guard=None) -> None:
    """Record how the receiving agent took in handed-over context.

    Call it on the span of the agent that received the work (its invoke_agent
    span, else the model call that consumed the context), when it takes the
    context in. Label what you observed you took in, never what you asked
    for: with AVP, read the negotiated SessionInfo after the handshake, not
    cross_model=. If you cannot observe it, do not call this.

    medium is "text", "kv_cache", "hidden_state" or "other". A "text"
    handoff writes medium only, and passing mapper or target_guard with it
    raises. Any other medium needs both: mapper is "none" (no translation:
    the same model on both sides), "pinned" (you checked, before use, that
    the translation was the one fixed ahead of time) or "unpinned";
    target_guard is "applied" (a check ran on the received state itself
    before the receiver generated from it) or "none". An invalid or
    non-string value raises ValueError and writes nothing.

    Repeat calls on one span keep the riskiest: a "text" call after a
    non-text one writes nothing, a non-text call after "text" writes its
    three values, two non-text calls keep a medium they agree on and turn
    differing media into "other", mapper keeps "unpinned" over "pinned" over
    "none", and a "none" target_guard sticks. A recorded value that is not
    one of its strings counts as absent. A span whose attributes cannot be
    read has nothing to merge with: each non-text call is written as given,
    and a "text" call writes nothing, since it might hide an earlier non-text
    one it cannot see.
    """
    if _unusable(span):
        return
    _check("medium", medium, keys.AGENT_HANDOFF_MEDIUMS)
    if mapper is not None:
        _check("mapper", mapper, keys.AGENT_HANDOFF_MAPPERS)
    if target_guard is not None:
        _check("target_guard", target_guard, keys.AGENT_HANDOFF_TARGET_GUARDS)
    if medium == "text":
        if mapper is not None or target_guard is not None:
            raise ValueError("agent handoff medium 'text' takes no mapper or target_guard")
    elif mapper is None or target_guard is None:
        raise ValueError(f"agent handoff medium {medium!r} needs both mapper and target_guard")

    blind = _existing(span, keys.AGENT_HANDOFF_MEDIUM) is _UNREADABLE
    # Nothing to merge with on an unreadable span: a non-text call is written as given.
    earlier = None if blind else _known(span, keys.AGENT_HANDOFF_MEDIUM, keys.AGENT_HANDOFF_MEDIUMS)
    if medium == "text":
        if earlier is None and not blind:
            span.set_attributes({keys.AGENT_HANDOFF_MEDIUM: "text"})
        return  # a text call never lowers a recorded medium, even one it cannot see
    if earlier not in (None, "text"):
        if earlier != medium:
            medium = "other"
        recorded = _known(span, keys.AGENT_HANDOFF_MAPPER, keys.AGENT_HANDOFF_MAPPERS)
        if recorded is not None and _MAPPER_RISK[recorded] > _MAPPER_RISK[mapper]:
            mapper = recorded
        if _known(span, keys.AGENT_HANDOFF_TARGET_GUARD, keys.AGENT_HANDOFF_TARGET_GUARDS) == "none":
            target_guard = "none"
    span.set_attributes({
        keys.AGENT_HANDOFF_MEDIUM: medium,
        keys.AGENT_HANDOFF_MAPPER: mapper,
        keys.AGENT_HANDOFF_TARGET_GUARD: target_guard,
    })

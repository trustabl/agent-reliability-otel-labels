"""Bridge detection: is the current span one the rule queries already read?

Principle (design note v2 section 3.1): label the current span if it IS the span the
queries read (a GenAI-convention span with the wanted operation name), otherwise create
our own. No vendor list is needed for that decision. Scope names are only used to know
which bridge is present (diagnostics, and whether it supplies `chat` spans).
"""

from typing import Optional

OWN_SCOPE = "agent_reliability_otel_instrumentation"

#: instrumentation-scope prefix -> bridge name
KNOWN_BRIDGES = {
    "opentelemetry.instrumentation.openai_agents": "openllmetry",
    "openlit.instrumentation.openai_agents": "openlit",
    "openinference.instrumentation.openai_agents": "openinference",
}
#: bridges whose chat spans we must not duplicate (openlit: its own `openai`
#: instrumentation owns chat, so under auto we do not create them).
NO_OWN_CHAT = {"openllmetry", "openlit"}


def scope_name(span) -> Optional[str]:
    # API-only spans have no instrumentation_scope.
    scope = getattr(span, "instrumentation_scope", None)
    return getattr(scope, "name", None)


def bridge_of(span) -> Optional[str]:
    name = scope_name(span)
    if not name:
        return None
    for prefix, bridge in KNOWN_BRIDGES.items():
        if name == prefix or name.startswith(prefix + "."):
            return bridge
    return None


def is_ours(span, own_ids) -> bool:
    if scope_name(span) == OWN_SCOPE:
        return True
    try:
        return span.get_span_context().span_id in own_ids
    except Exception:
        return False


def labelable(span, op: str, own_ids) -> bool:
    """A recording, non-own span whose gen_ai.operation.name is `op`."""
    try:
        if span is None or not span.is_recording() or is_ours(span, own_ids):
            return False
        attrs = getattr(span, "attributes", None)
        return attrs is not None and attrs.get("gen_ai.operation.name") == op
    except Exception:
        return False

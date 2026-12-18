"""Trace context at a hop, on the caller's client span.

Records what trace context the caller's own request to an MCP server,
integration platform or gateway carried, and to what kind of hop. Caller side
only: it says nothing about what the hop did with the context, and whether the
hop joined the trace is read from the trace itself, not from a label.

Repeat calls on one span keep the carrier highest in tool_arguments >
mcp_meta > vendor_header > http_header > none, whatever the hop, and turn
differing hops into other. Enums only: no propagation value, trace or span
id, header name, host or URL.
"""

from agent_reliability_otel_labels import keys
from agent_reliability_otel_labels.spans import _existing, _unusable

#: Highest wins. A misplaced carrier is never hidden; anything sent beats none;
#: among sent carriers, the one the hop's own protocol defines is kept.
_RANK = {"none": 0, "http_header": 1, "vendor_header": 2, "mcp_meta": 3, "tool_arguments": 4}


def _check(name, value, allowed):
    if not isinstance(value, str) or value not in allowed:
        raise ValueError(f"trace context {name} must be one of {sorted(allowed)}, got {value!r}")


def mark_trace_context(span, *, hop, carrier) -> None:
    """Record which kind of hop a call went to and where it carried trace context.

    Call it on the caller's client span for the hop call: the MCP tools/call
    client span, else the execute_tool span that wraps the call. Label what
    the request carried as sent, from a transport hook or the client's send
    hook, never from library settings. If you did not observe the request,
    do not call this: absent is not a guessed "none".

    hop is "mcp_server", "integration_platform", "gateway" or "other".
    carrier is "mcp_meta", "http_header" (any trace-propagation header on the
    HTTP request, W3C or another propagator's), "vendor_header" (a header only
    one platform reads), "tool_arguments" or "none". Both are required; an
    invalid value raises ValueError and writes nothing.

    Repeat calls on one span keep the carrier highest in tool_arguments >
    mcp_meta > vendor_header > http_header > none, whatever the hop; hop stays
    when the calls agree and becomes "other" when they differ. One request can
    carry two carriers (MCP over an instrumented HTTP client): call once per
    carrier. An earlier value that is not one of the strings counts as
    absent. A span whose attributes cannot be read has nothing to merge with,
    so each call is written as given.
    """
    if _unusable(span):
        return
    _check("hop", hop, keys.TRACE_CONTEXT_HOPS)
    _check("carrier", carrier, keys.TRACE_CONTEXT_CARRIERS)
    earlier_hop = _existing(span, keys.TRACE_CONTEXT_HOP)
    if isinstance(earlier_hop, str) and earlier_hop in keys.TRACE_CONTEXT_HOPS and earlier_hop != hop:
        hop = "other"
    earlier = _existing(span, keys.TRACE_CONTEXT_CARRIER)
    if isinstance(earlier, str) and _RANK.get(earlier, -1) > _RANK[carrier]:
        carrier = earlier
    span.set_attributes({keys.TRACE_CONTEXT_HOP: hop, keys.TRACE_CONTEXT_CARRIER: carrier})

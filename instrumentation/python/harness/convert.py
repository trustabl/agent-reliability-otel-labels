"""Span -> otel_traces row, the way the OTel Collector ClickHouse exporter writes it.

TIER 1 STAND-IN. There is no Collector here; this function plays its part. The Collector tier
will replace it and check it: send the same spans through a real Collector + ClickHouse exporter
and compare the rows. Until then this mapping is an assumption, and the places where the
exporter's exact output is not verified are marked ASSUMED below.

Mapping (column <- span):
  Timestamp          <- start_time (ns), written as epoch "sec.nanos"
  TraceId / SpanId   <- 32 / 16 lowercase hex
  ParentSpanId       <- 16 hex, or '' for a root
  TraceState         <- context.trace_state rendered as "k=v,k=v" ('' if none)
  SpanName           <- name
  SpanKind           <- ptrace SpanKind.String(): Internal, Server, Client, Producer, Consumer   (ASSUMED)
  ServiceName        <- resource attribute service.name ('' if absent)
  ResourceAttributes <- all resource attributes (service.name included), stringified
  ScopeName/Version  <- instrumentation scope
  SpanAttributes     <- all span attributes, stringified (the exporter's Map(String,String))
  Duration           <- end_time - start_time, ns
  StatusCode         <- ptrace StatusCode.String(): Unset, Ok, Error                              (ASSUMED)
  StatusMessage      <- status.description
  Events.*           <- parallel arrays: event time, name, stringified attributes
  Links.*            <- parallel arrays: trace id, span id, trace state, stringified attributes

Attribute stringification (pcommon Value.AsString): str as is; bool "true"/"false"; int decimal;
float shortest round-trip; sequences and mappings as compact JSON; bytes as base64.
"""

import base64
import json

_KIND = {"INTERNAL": "Internal", "SERVER": "Server", "CLIENT": "Client",
         "PRODUCER": "Producer", "CONSUMER": "Consumer"}
_STATUS = {"UNSET": "Unset", "OK": "Ok", "ERROR": "Error"}


def as_string(v):
    if isinstance(v, bool):
        return "true" if v else "false"
    if isinstance(v, str):
        return v
    if isinstance(v, (bytes, bytearray)):
        return base64.b64encode(bytes(v)).decode()
    if isinstance(v, (int, float)):
        return repr(v)
    if isinstance(v, (list, tuple)):
        return json.dumps([_jsonable(x) for x in v], separators=(",", ":"))
    return str(v)


def _jsonable(x):
    return list(x) if isinstance(x, tuple) else x


def attrs(mapping):
    return {str(k): as_string(v) for k, v in (mapping or {}).items()}


def _epoch(ns):
    return f"{ns // 10**9}.{ns % 10**9:09d}"


def _hex(n, width):
    return format(n, f"0{width}x")


def _trace_state(ctx):
    ts = ctx.trace_state
    return ",".join(f"{k}={v}" for k, v in ts.items()) if ts else ""


def span_to_row(span):
    ctx = span.context
    res = attrs(span.resource.attributes)
    scope = span.instrumentation_scope
    start, end = span.start_time, span.end_time
    events = list(span.events)
    links = list(span.links)
    return {
        "Timestamp": _epoch(start),
        "TraceId": _hex(ctx.trace_id, 32),
        "SpanId": _hex(ctx.span_id, 16),
        "ParentSpanId": _hex(span.parent.span_id, 16) if span.parent is not None else "",
        "TraceState": _trace_state(ctx),
        "SpanName": span.name,
        "SpanKind": _KIND[span.kind.name],
        "ServiceName": res.get("service.name", ""),
        "ResourceAttributes": res,
        "ScopeName": scope.name if scope else "",
        "ScopeVersion": (scope.version or "") if scope else "",
        "SpanAttributes": attrs(span.attributes),
        "Duration": max(end - start, 0),
        "StatusCode": _STATUS[span.status.status_code.name],
        "StatusMessage": span.status.description or "",
        "Events.Timestamp": [_epoch(e.timestamp) for e in events],
        "Events.Name": [e.name for e in events],
        "Events.Attributes": [attrs(e.attributes) for e in events],
        "Links.TraceId": [_hex(l.context.trace_id, 32) for l in links],
        "Links.SpanId": [_hex(l.context.span_id, 16) for l in links],
        "Links.TraceState": [_trace_state(l.context) for l in links],
        "Links.Attributes": [attrs(l.attributes) for l in links],
    }

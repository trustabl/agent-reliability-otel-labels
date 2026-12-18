/**
 * Trace context at a hop, on the caller's client span.
 *
 * Records what trace context the caller's own request to an MCP server,
 * integration platform or gateway carried, and to what kind of hop. Caller
 * side only: it says nothing about what the hop did with the context, and
 * whether the hop joined the trace is read from the trace itself, not from a
 * label. Enums only: no propagation value, trace or span id, header name,
 * host or URL.
 */

import type { Span } from "@opentelemetry/api";

import {
  TRACE_CONTEXT_CARRIER,
  TRACE_CONTEXT_CARRIERS,
  TRACE_CONTEXT_HOP,
  TRACE_CONTEXT_HOPS,
  type TraceContextCarrier,
  type TraceContextHop,
} from "./keys.js";
import { checkEnum, existing, isUnusable } from "./spans.js";

/**
 * Highest wins. A misplaced carrier is never hidden; anything sent beats none;
 * among sent carriers, the one the hop's own protocol defines is kept.
 */
const RANK: Readonly<Record<string, number>> = {
  none: 0,
  http_header: 1,
  vendor_header: 2,
  mcp_meta: 3,
  tool_arguments: 4,
};

export interface TraceContextSent {
  /** The kind of middleman the request went to. */
  readonly hop: TraceContextHop;
  /**
   * Where the request carried trace context, as sent: "http_header" is any
   * trace-propagation header on the HTTP request (W3C or another
   * propagator's), "vendor_header" a header only one platform reads.
   */
  readonly carrier: TraceContextCarrier;
}

/**
 * Record which kind of hop a call went to and where it carried trace context.
 *
 * Call it on the caller's client span for the hop call: the MCP tools/call
 * client span, else the execute_tool span that wraps the call. Label what the
 * request carried as sent, from a transport hook or the client's send hook,
 * never from library settings. If you did not observe the request, do not
 * call this: absent is not a guessed "none". Both values are required; an
 * invalid one throws RangeError and writes nothing.
 *
 * Repeat calls on one span keep the carrier highest in tool_arguments >
 * mcp_meta > vendor_header > http_header > none, whatever the hop; hop stays
 * when the calls agree and becomes "other" when they differ. One request can
 * carry two carriers (MCP over an instrumented HTTP client): call once per
 * carrier. An earlier value that is not one of the strings counts as absent.
 * A span whose attributes cannot be read has nothing to merge with, so each
 * call is written as given.
 */
export function markTraceContext(span: Span | undefined, s: TraceContextSent): void {
  if (isUnusable(span)) return;
  let hop: string = s.hop;
  let carrier: string = s.carrier;
  checkEnum("trace context hop", hop, TRACE_CONTEXT_HOPS);
  checkEnum("trace context carrier", carrier, TRACE_CONTEXT_CARRIERS);
  const earlierHop = existing(span, TRACE_CONTEXT_HOP);
  if (typeof earlierHop === "string" && TRACE_CONTEXT_HOPS.has(earlierHop) && earlierHop !== hop) hop = "other";
  const earlier = existing(span, TRACE_CONTEXT_CARRIER);
  if (typeof earlier === "string" && Object.hasOwn(RANK, earlier) && RANK[earlier] > RANK[carrier]) {
    carrier = earlier;
  }
  span.setAttributes({ [TRACE_CONTEXT_HOP]: hop, [TRACE_CONTEXT_CARRIER]: carrier });
}

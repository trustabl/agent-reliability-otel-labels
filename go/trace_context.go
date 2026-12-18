package otellabels

// Trace context at a hop, on the caller's client span. Records what trace
// context the caller's own request to an MCP server, integration platform or
// gateway carried, and to what kind of hop. Caller side only: it says nothing
// about what the hop did with the context, and whether the hop joined the
// trace is read from the trace itself, not from a label. Enums only: no
// propagation value, trace or span id, header name, host or URL.

import (
	"slices"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// carrierRank orders the carriers, highest wins. A misplaced carrier is never
// hidden; anything sent beats none; among sent carriers, the one the hop's own
// protocol defines is kept.
var carrierRank = map[string]int{
	string(CarrierNone):          0,
	string(CarrierHTTPHeader):    1,
	string(CarrierVendorHeader):  2,
	string(CarrierMCPMeta):       3,
	string(CarrierToolArguments): 4,
}

// TraceContextSent is what one request to a hop carried. It is not
// go.opentelemetry.io/otel/propagation.TraceContext, the W3C propagator.
type TraceContextSent struct {
	// Hop is the kind of middleman the request went to.
	Hop TraceContextHop
	// Carrier is where the request carried trace context, as sent:
	// CarrierHTTPHeader is any trace-propagation header on the HTTP request
	// (W3C or another propagator's), CarrierVendorHeader a header only one
	// platform reads.
	Carrier TraceContextCarrier
}

// MarkTraceContext records which kind of hop a call went to and where it
// carried trace context.
//
// Call it on the caller's client span for the hop call: the MCP tools/call
// client span, else the execute_tool span that wraps the call. Label what the
// request carried as sent, from a transport hook or the client's send hook,
// never from library settings. If you did not observe the request, do not
// call this: absent is not a guessed none. Both fields are required; an
// invalid value returns an error and writes nothing.
//
// Repeat calls on one span keep the carrier highest in tool_arguments >
// mcp_meta > vendor_header > http_header > none, whatever the hop; Hop stays
// when the calls agree and becomes HopOther when they differ. One request can
// carry two carriers (MCP over an instrumented HTTP client): call once per
// carrier. An earlier value that is not one of the strings counts as absent.
// A span whose attributes cannot be read has nothing to merge with, so each
// call is written as given.
func MarkTraceContext(span trace.Span, s TraceContextSent) error {
	if unusable(span) {
		return nil
	}
	if err := checkEnum("trace context hop", s.Hop, traceContextHops); err != nil {
		return err
	}
	if err := checkEnum("trace context carrier", s.Carrier, traceContextCarriers); err != nil {
		return err
	}
	hop, carrier := string(s.Hop), string(s.Carrier)
	if v, ok, _ := existing(span, KeyTraceContextHop); ok && v.Type() == attribute.STRING &&
		v.AsString() != hop && slices.Contains(traceContextHops, TraceContextHop(v.AsString())) {
		hop = string(HopOther)
	}
	if v, ok, _ := existing(span, KeyTraceContextCarrier); ok && v.Type() == attribute.STRING {
		if earlier, known := carrierRank[v.AsString()]; known && earlier > carrierRank[carrier] {
			carrier = v.AsString()
		}
	}
	safely(func() {
		span.SetAttributes(attribute.String(KeyTraceContextHop, hop), attribute.String(KeyTraceContextCarrier, carrier))
	})
	return nil
}

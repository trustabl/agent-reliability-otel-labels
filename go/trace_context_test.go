package otellabels

// Trace context at a hop: what the caller's request to an MCP server,
// integration platform or gateway carried, and to what kind of hop. Mirrors
// python/tests/test_trace_context.py. TestNoActiveSpanIsASilentNoOp lives in
// noop_test.go.
//
// Strands harness-sdk #6598 put the context in the tool's arguments;
// OpenLLMetry #4809 sent none; Workato reads only its own header.

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

// traceContextPrecedence is D8's carrier order, highest first.
var traceContextPrecedence = []TraceContextCarrier{CarrierToolArguments, CarrierMCPMeta, CarrierVendorHeader, CarrierHTTPHeader, CarrierNone}

// traceContextAfter marks each call in order on one span and returns the
// finished span's hop and carrier.
func traceContextAfter(t *testing.T, calls ...TraceContextSent) (hop, carrier string) {
	t.Helper()
	tracer, exporter := tracing(t)
	withSpan(tracer, "tools/call search", func(span trace.Span) {
		for _, c := range calls {
			if err := MarkTraceContext(span, c); err != nil {
				t.Errorf("MarkTraceContext(%+v) = %v", c, err)
			}
		}
	})
	return traceContextPair(t, exporter)
}

func traceContextPair(t *testing.T, exporter *tracetest.InMemoryExporter) (hop, carrier string) {
	t.Helper()
	a := attrs(finished(t, exporter).Attributes)
	h, c := a[KeyTraceContextHop], a[KeyTraceContextCarrier]
	if h.Type() != attribute.STRING || c.Type() != attribute.STRING {
		t.Fatalf("hop = %v, carrier = %v, want two strings", h.Emit(), c.Emit())
	}
	return h.AsString(), c.AsString()
}

func TestWritesBothTraceContextLabels(t *testing.T) {
	h, c := traceContextAfter(t, TraceContextSent{Hop: HopMCPServer, Carrier: CarrierMCPMeta})
	if h != "mcp_server" || c != "mcp_meta" {
		t.Errorf("got %s/%s, want mcp_server/mcp_meta", h, c)
	}
}

func TestRejectsAnInvalidTraceContextValue(t *testing.T) {
	// Go's types rule out Python's list and dict cases: both fields are
	// strings. A field left out is "", rejected like Python's None.
	for name, c := range map[string]struct {
		field string
		call  TraceContextSent
	}{
		"hop mcp":                 {"hop", TraceContextSent{Hop: "mcp", Carrier: CarrierMCPMeta}},
		"hop MCP_SERVER":          {"hop", TraceContextSent{Hop: "MCP_SERVER", Carrier: CarrierMCPMeta}},
		"carrier traceparent":     {"carrier", TraceContextSent{Hop: HopMCPServer, Carrier: "traceparent"}},
		"carrier w3c_traceparent": {"carrier", TraceContextSent{Hop: HopMCPServer, Carrier: "w3c_traceparent"}},
		"hop missing":             {"hop", TraceContextSent{Carrier: CarrierMCPMeta}},
		"carrier missing":         {"carrier", TraceContextSent{Hop: HopMCPServer}},
	} {
		t.Run(name, func(t *testing.T) {
			tracer, exporter := tracing(t)
			withSpan(tracer, "tools/call search", func(span trace.Span) {
				err := MarkTraceContext(span, c.call)
				if err == nil || !strings.Contains(err.Error(), "trace context "+c.field) {
					t.Errorf("err = %v, want one naming trace context %s", err, c.field)
				}
			})
			for k := range attrs(finished(t, exporter).Attributes) {
				if strings.HasPrefix(k, "trustabl.trace_context.") {
					t.Errorf("%s written for an invalid call", k)
				}
			}
		})
	}
}

func TestAMisplacedCarrierSticksOnOneSpan(t *testing.T) {
	h, c := traceContextAfter(t,
		TraceContextSent{Hop: HopMCPServer, Carrier: CarrierToolArguments},
		TraceContextSent{Hop: HopMCPServer, Carrier: CarrierMCPMeta})
	if h != "mcp_server" || c != "tool_arguments" {
		t.Errorf("got %s/%s, want mcp_server/tool_arguments", h, c)
	}
}

func TestASentCarrierReplacesNone(t *testing.T) {
	h, c := traceContextAfter(t,
		TraceContextSent{Hop: HopGateway, Carrier: CarrierNone},
		TraceContextSent{Hop: HopGateway, Carrier: CarrierHTTPHeader})
	if h != "gateway" || c != "http_header" {
		t.Errorf("got %s/%s, want gateway/http_header", h, c)
	}
}

func TestTheHopsOwnCarrierWinsAmongSentOnes(t *testing.T) {
	for _, tc := range []struct {
		hop TraceContextHop
		own TraceContextCarrier
	}{{HopMCPServer, CarrierMCPMeta}, {HopIntegrationPlatform, CarrierVendorHeader}} {
		t.Run(string(tc.hop), func(t *testing.T) {
			h, c := traceContextAfter(t,
				TraceContextSent{Hop: tc.hop, Carrier: CarrierHTTPHeader},
				TraceContextSent{Hop: tc.hop, Carrier: tc.own})
			if h != string(tc.hop) || c != string(tc.own) {
				t.Errorf("got %s/%s, want %s/%s", h, c, tc.hop, tc.own)
			}
		})
	}
}

func TestACallForAnotherHopKeepsTheMisplacedCarrier(t *testing.T) {
	h, c := traceContextAfter(t,
		TraceContextSent{Hop: HopMCPServer, Carrier: CarrierToolArguments},
		TraceContextSent{Hop: HopGateway, Carrier: CarrierHTTPHeader})
	if h != "other" || c != "tool_arguments" {
		t.Errorf("got %s/%s, want other/tool_arguments", h, c)
	}
}

func TestDifferingHopsOnOneSpanBecomeOther(t *testing.T) {
	h, c := traceContextAfter(t,
		TraceContextSent{Hop: HopMCPServer, Carrier: CarrierMCPMeta},
		TraceContextSent{Hop: HopGateway, Carrier: CarrierHTTPHeader},
		TraceContextSent{Hop: HopMCPServer, Carrier: CarrierMCPMeta})
	if h != "other" || c != "mcp_meta" {
		t.Errorf("got %s/%s, want other/mcp_meta", h, c)
	}
}

func TestTraceContextMergeDoesNotDependOnCallOrder(t *testing.T) {
	var calls []TraceContextSent
	for _, h := range sortedStrings(traceContextHops) {
		for _, c := range sortedStrings(traceContextCarriers) {
			calls = append(calls, TraceContextSent{Hop: TraceContextHop(h), Carrier: TraceContextCarrier(c)})
		}
	}
	for _, a := range calls {
		for _, b := range calls {
			wantHop := string(HopOther)
			if a.Hop == b.Hop {
				wantHop = string(a.Hop)
			}
			wantCarrier := a.Carrier
			if slices.Index(traceContextPrecedence, b.Carrier) < slices.Index(traceContextPrecedence, a.Carrier) {
				wantCarrier = b.Carrier
			}
			for _, order := range [][2]TraceContextSent{{a, b}, {b, a}} {
				h, c := traceContextAfter(t, order[0], order[1])
				if h != wantHop || c != string(wantCarrier) {
					t.Errorf("%+v then %+v = %s/%s, want %s/%s", order[0], order[1], h, c, wantHop, wantCarrier)
				}
			}
		}
	}
}

func TestAWrongTypeEarlierCarrierIsIgnored(t *testing.T) {
	// An earlier value that is not one of the strings counts as absent.
	for name, earlier := range map[string][]attribute.KeyValue{
		"slices": {
			attribute.StringSlice(KeyTraceContextHop, []string{"gateway"}),
			attribute.StringSlice(KeyTraceContextCarrier, []string{"tool_arguments"}),
		},
		"unknown strings": {
			attribute.String(KeyTraceContextHop, "kong"),
			attribute.String(KeyTraceContextCarrier, "w3c_traceparent"),
		},
	} {
		t.Run(name, func(t *testing.T) {
			tracer, exporter := tracing(t)
			withSpan(tracer, "tools/call search", func(span trace.Span) {
				span.SetAttributes(earlier...)
				if err := MarkTraceContext(span, TraceContextSent{Hop: HopMCPServer, Carrier: CarrierMCPMeta}); err != nil {
					t.Error(err)
				}
			})
			if h, c := traceContextPair(t, exporter); h != "mcp_server" || c != "mcp_meta" {
				t.Errorf("got %s/%s, want mcp_server/mcp_meta", h, c)
			}
		})
	}
}

func TestAnUnreadableSpanTakesEachTraceContextCallAsGiven(t *testing.T) {
	span := newOpaqueSpan()
	for _, c := range []TraceContextSent{
		{Hop: HopMCPServer, Carrier: CarrierToolArguments},
		{Hop: HopGateway, Carrier: CarrierNone},
	} {
		if err := MarkTraceContext(span, c); err != nil {
			t.Fatal(err)
		}
	}
	w := span.written
	if len(w) != 2 || w[KeyTraceContextHop].AsString() != "gateway" || w[KeyTraceContextCarrier].AsString() != "none" {
		t.Errorf("written = %v, want the second call as given", w)
	}
}

func TestTraceContextIsANoOpOnANonRecordingSpanEvenWithBadInput(t *testing.T) {
	span := &attrSpySpan{}
	if err := MarkTraceContext(span, TraceContextSent{Hop: "mcp", Carrier: "x"}); err != nil {
		t.Error(err)
	}
	if len(span.written) != 0 {
		t.Errorf("attributes written: %v", span.written)
	}
}

func TestTraceContextGroupInTheManifestMatchesTheKeysModule(t *testing.T) {
	m := evManifest(t)
	var group struct {
		Attributes []string `json:"attributes"`
	}
	if err := json.Unmarshal(m["trace_context"], &group); err != nil {
		t.Fatal(err)
	}
	want := []string{KeyTraceContextHop, KeyTraceContextCarrier}
	if !slices.Equal(group.Attributes, want) {
		t.Errorf("trace_context.attributes = %v, want %v", group.Attributes, want)
	}
	var attrsList []string
	if err := json.Unmarshal(m["attributes"], &attrsList); err != nil {
		t.Fatal(err)
	}
	for _, k := range want {
		if !slices.Contains(attrsList, k) {
			t.Errorf("%s is not in the manifest attributes", k)
		}
	}
	var defined []string
	for _, s := range definedStrings(t) {
		if strings.HasPrefix(s, "trustabl.trace_context.") {
			defined = append(defined, s)
		}
	}
	slices.Sort(defined)
	sortedWant := slices.Sorted(slices.Values(want))
	if !slices.Equal(defined, sortedWant) {
		t.Errorf("keys.go defines %v, want %v", defined, sortedWant)
	}
}

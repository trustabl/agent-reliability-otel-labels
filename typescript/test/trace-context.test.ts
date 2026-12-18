/**
 * Trace context at a hop: what the caller's request to an MCP server,
 * integration platform or gateway carried, and to what kind of hop.
 * Mirrors python/tests/test_trace_context.py.
 *
 * Strands harness-sdk #6598 put the context in the tool's arguments;
 * OpenLLMetry #4809 sent none; Workato reads only its own header.
 */

import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { INVALID_SPAN_CONTEXT, type Span, trace } from "@opentelemetry/api";
import { expect, it } from "vitest";

import { keys, markTraceContext, type TraceContextSent } from "../src/index.js";
import { finished, tracing, withSpan } from "./tracing.js";

const MANIFEST = fileURLToPath(new URL("../../spec/keys.json", import.meta.url));
const HOP = "trustabl.trace_context.hop";
const CARRIER = "trustabl.trace_context.carrier";
/** D8, highest first. */
const PRECEDENCE = ["tool_arguments", "mcp_meta", "vendor_header", "http_header", "none"];

function after(...calls: Array<[string, string]>): [unknown, unknown] {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "tools/call search", (span) => {
    for (const [hop, carrier] of calls) markTraceContext(span, { hop, carrier } as TraceContextSent);
  });
  const a = finished(exporter).attributes;
  return [a[HOP], a[CARRIER]];
}

/** A recording span that does not expose its attributes, as the API's Span does not. */
function opaqueSpan(): { span: Span; written: Record<string, unknown> } {
  const written: Record<string, unknown> = {};
  const span = {
    isRecording: () => true,
    setAttributes(values: Record<string, unknown>) {
      Object.assign(written, values);
      return span;
    },
  } as unknown as Span;
  return { span, written };
}

it("test_writes_both_trace_context_labels", () => {
  expect(after(["mcp_server", "mcp_meta"])).toEqual(["mcp_server", "mcp_meta"]);
});

it.each([
  ["hop", "mcp"], ["hop", "MCP_SERVER"], ["carrier", "traceparent"], ["carrier", "w3c_traceparent"],
  ["hop", undefined], ["carrier", undefined], ["hop", ["mcp_server"]], ["carrier", {}],
])("test_rejects_an_invalid_trace_context_value %s=%s", (field, value) => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "tools/call search", (span) => {
    const s = { hop: "mcp_server", carrier: "mcp_meta", [field]: value } as never;
    expect(() => markTraceContext(span, s)).toThrow(RangeError);
    expect(() => markTraceContext(span, s)).toThrow(`trace context ${field}`);
  });
  const a = finished(exporter).attributes;
  expect(Object.keys(a).filter((k) => k.startsWith("trustabl.trace_context."))).toEqual([]);
});

it("test_a_misplaced_carrier_sticks_on_one_span", () => {
  expect(after(["mcp_server", "tool_arguments"], ["mcp_server", "mcp_meta"])).toEqual([
    "mcp_server",
    "tool_arguments",
  ]);
});

it("test_a_sent_carrier_replaces_none", () => {
  expect(after(["gateway", "none"], ["gateway", "http_header"])).toEqual(["gateway", "http_header"]);
});

it.each([
  ["mcp_server", "mcp_meta"],
  ["integration_platform", "vendor_header"],
])("test_the_hops_own_carrier_wins_among_sent_ones %s", (hop, own) => {
  expect(after([hop, "http_header"], [hop, own])).toEqual([hop, own]);
});

it("test_a_call_for_another_hop_keeps_the_misplaced_carrier", () => {
  expect(after(["mcp_server", "tool_arguments"], ["gateway", "http_header"])).toEqual(["other", "tool_arguments"]);
});

it("test_differing_hops_on_one_span_become_other", () => {
  expect(after(["mcp_server", "mcp_meta"], ["gateway", "http_header"], ["mcp_server", "mcp_meta"])).toEqual([
    "other",
    "mcp_meta",
  ]);
});

it("test_trace_context_merge_does_not_depend_on_call_order", () => {
  const { tracer } = tracing();
  const calls: Array<[string, string]> = [];
  for (const h of [...keys.TRACE_CONTEXT_HOPS].sort()) {
    for (const c of [...keys.TRACE_CONTEXT_CARRIERS].sort()) calls.push([h, c]);
  }
  const merged = (first: [string, string], second: [string, string]): [unknown, unknown] => {
    let got: [unknown, unknown] = [undefined, undefined];
    withSpan(tracer, "tools/call search", (span) => {
      for (const [hop, carrier] of [first, second]) markTraceContext(span, { hop, carrier } as TraceContextSent);
      const live = (span as unknown as { attributes: Record<string, unknown> }).attributes;
      got = [live[HOP], live[CARRIER]];
    });
    return got;
  };
  for (const a of calls) {
    for (const b of calls) {
      const hop = a[0] === b[0] ? a[0] : "other";
      const carrier = PRECEDENCE.indexOf(a[1]) <= PRECEDENCE.indexOf(b[1]) ? a[1] : b[1];
      expect(merged(a, b), `${a} then ${b}`).toEqual([hop, carrier]);
      expect(merged(b, a), `${b} then ${a}`).toEqual([hop, carrier]);
    }
  }
});

it.each([
  [["gateway"], ["tool_arguments"]],
  ["kong", "w3c_traceparent"],
])("test_a_wrong_type_earlier_carrier_is_ignored %s %s", (earlierHop, earlierCarrier) => {
  // An earlier value that is not one of the strings counts as absent.
  const { tracer, exporter } = tracing();
  withSpan(tracer, "tools/call search", (span) => {
    span.setAttributes({ [HOP]: earlierHop, [CARRIER]: earlierCarrier });
    markTraceContext(span, { hop: "mcp_server", carrier: "mcp_meta" });
  });
  const a = finished(exporter).attributes;
  expect([a[HOP], a[CARRIER]]).toEqual(["mcp_server", "mcp_meta"]);
});

it("test_an_unreadable_span_takes_each_trace_context_call_as_given", () => {
  const { span, written } = opaqueSpan();
  markTraceContext(span, { hop: "mcp_server", carrier: "tool_arguments" });
  markTraceContext(span, { hop: "gateway", carrier: "none" });
  expect(written).toEqual({ [HOP]: "gateway", [CARRIER]: "none" });
});

it("test_no_active_span_is_a_silent_no_op", () => {
  markTraceContext(undefined, { hop: "mcp_server", carrier: "none" });
});

it("test_trace_context_is_a_no_op_on_a_non_recording_span_even_with_bad_input", () => {
  const span = trace.wrapSpanContext(INVALID_SPAN_CONTEXT);
  const written: unknown[] = [];
  span.setAttributes = (values) => {
    written.push(values);
    return span;
  };
  span.setAttribute = (key, value) => {
    written.push({ [key]: value });
    return span;
  };
  markTraceContext(span, { hop: "mcp", carrier: ["none"] } as never);
  expect(written).toEqual([]);
});

it("test_trace_context_group_in_the_manifest_matches_the_keys_module", () => {
  const m = JSON.parse(readFileSync(MANIFEST, "utf8"));
  const group = m.trace_context.attributes as string[];
  expect(group).toEqual([keys.TRACE_CONTEXT_HOP, keys.TRACE_CONTEXT_CARRIER]);
  for (const name of group) expect(m.attributes).toContain(name);
  const defined = Object.entries(keys)
    .filter(([k, v]) => k.startsWith("TRACE_CONTEXT_") && typeof v === "string")
    .map(([, v]) => v);
  expect(new Set(defined)).toEqual(new Set(group));
});

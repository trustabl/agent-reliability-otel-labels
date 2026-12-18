/**
 * Render events: one per display. Mirrors python/tests/test_render.py.
 */

import { INVALID_SPAN_CONTEXT, trace } from "@opentelemetry/api";
import type { InMemorySpanExporter } from "@opentelemetry/sdk-trace-base";
import { expect, it } from "vitest";

import { markRender } from "../src/index.js";
import { finished, tracing, withSpan } from "./tracing.js";

const events = (exporter: InMemorySpanExporter) => finished(exporter).events;

it("test_writes_one_render_event", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "chat_turn", (span) =>
    markRender(span, { surface: "chat_final", origin: "model_output", mode: "raw_html", rendererPrivilege: "node_integration" }));
  const evs = events(exporter);
  expect(evs).toHaveLength(1);
  expect(evs[0].name).toBe("trustabl.render");
  expect(evs[0].attributes).toEqual({
    "trustabl.render.surface": "chat_final",
    "trustabl.render.origin": "model_output",
    "trustabl.render.mode": "raw_html",
    "trustabl.render.renderer_privilege": "node_integration",
  });
});

it("test_optional_render_labels_are_left_out_when_not_given", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "chat_turn", (span) => markRender(span, { surface: "chat_stream", origin: "model_output", mode: "text" }));
  const attrs = events(exporter)[0].attributes ?? {};
  expect(attrs).not.toHaveProperty("trustabl.render.link_scheme");
  expect(attrs).not.toHaveProperty("trustabl.render.renderer_privilege");
});

it("test_each_display_is_its_own_render_event", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "chat_turn", (span) => {
    markRender(span, { surface: "chat_stream", origin: "model_output", mode: "text" });
    markRender(span, { surface: "chat_final", origin: "model_output", mode: "raw_html" });
  });
  expect(events(exporter).map((e) => e.attributes?.["trustabl.render.mode"])).toEqual(["text", "raw_html"]);
});

it("test_a_status_link_records_its_scheme_check", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "chat_turn", (span) =>
    markRender(span, { surface: "status_link", origin: "agent_reported", mode: "text", linkScheme: "unchecked" }));
  expect(events(exporter)[0].attributes?.["trustabl.render.link_scheme"]).toBe("unchecked");
});

it.each([
  ["surface", "sidebar"], ["origin", "operator"], ["mode", "html"],
  ["linkScheme", "javascript"], ["rendererPrivilege", "root"],
  ["surface", undefined], ["origin", undefined], ["mode", undefined],
  ["linkScheme", ""], ["surface", ["chat_final"]],
])("test_rejects_an_unknown_render_value %s=%s", (field, value) => {
  const { tracer, exporter } = tracing();
  const args = { surface: "chat_final", origin: "model_output", mode: "text", [field]: value };
  withSpan(tracer, "chat_turn", (span) => {
    expect(() => markRender(span, args as never)).toThrow(RangeError);
  });
  expect(events(exporter)).toEqual([]);
});

it("test_no_active_span_is_a_silent_no_op", () => {
  markRender(undefined, { surface: "chat_final", origin: "model_output", mode: "raw_html" });
});

it("test_no_op_on_a_non_recording_span_even_with_bad_input", () => {
  const span = trace.wrapSpanContext(INVALID_SPAN_CONTEXT);
  const written: string[] = [];
  span.addEvent = (name: string) => {
    written.push(name);
    return span;
  };
  markRender(span, {
    surface: "sidebar", origin: "operator", mode: "html", linkScheme: "javascript", rendererPrivilege: "root",
  } as never);
  expect(written).toEqual([]);
});

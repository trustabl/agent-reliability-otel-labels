/**
 * Template evaluation: did a template engine evaluate outside text, and how
 * many times? Mirrors python/tests/test_template_eval.py.
 */

import type { Span } from "@opentelemetry/api";
import type { InMemorySpanExporter } from "@opentelemetry/sdk-trace-base";
import { expect, it } from "vitest";

import { type TemplateEval, markTemplateEval } from "../src/index.js";
import { finished, tracing, withSpan } from "./tracing.js";

const OK: TemplateEval = { inputOrigin: "operator", renderPasses: 1, renderer: "task_runner", contextSecrets: false };

const attrs = (exporter: InMemorySpanExporter) => finished(exporter).attributes;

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

it("test_writes_the_four_template_eval_labels", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "execute_task", (span) =>
    markTemplateEval(span, { inputOrigin: "external_content", renderPasses: 2, renderer: "task_runner", contextSecrets: true }));
  const a = attrs(exporter);
  expect(a["trustabl.template_eval.input_origin"]).toBe("external_content");
  expect(a["trustabl.template_eval.render_passes"]).toBe(2);
  expect(a["trustabl.template_eval.renderer"]).toBe("task_runner");
  expect(a["trustabl.template_eval.context_secrets"]).toBe(true);
});

it.each([
  ["inputOrigin", "user"], ["renderer", "jinja"], ["renderPasses", 0],
  ["renderPasses", 1.5], ["renderPasses", true], ["contextSecrets", "yes"],
  ["inputOrigin", undefined], ["renderer", undefined], ["renderPasses", undefined],
  ["contextSecrets", undefined],
])("test_rejects_an_invalid_template_eval_value %s=%s", (field, value) => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "execute_task", (span) => {
    expect(() => markTemplateEval(span, { ...OK, [field]: value } as never)).toThrow(RangeError);
  });
  expect(Object.keys(attrs(exporter)).filter((k) => k.startsWith("trustabl.template_eval."))).toEqual([]);
});

it("test_a_second_field_merges_into_the_span", () => {
  // Differing origins become mixed, passes keep the highest, secrets stick, the renderer with more passes stays.
  const { tracer, exporter } = tracing();
  withSpan(tracer, "execute_task", (span) => {
    markTemplateEval(span, { inputOrigin: "operator", renderPasses: 2, renderer: "task_runner", contextSecrets: true });
    markTemplateEval(span, { inputOrigin: "model_output", renderPasses: 1, renderer: "decorator", contextSecrets: false });
  });
  const a = attrs(exporter);
  expect(a["trustabl.template_eval.input_origin"]).toBe("mixed");
  expect(a["trustabl.template_eval.render_passes"]).toBe(2);
  expect(a["trustabl.template_eval.context_secrets"]).toBe(true);
  expect(a["trustabl.template_eval.renderer"]).toBe("task_runner");
});

it("test_the_same_origin_twice_stays_that_origin", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "execute_task", (span) => {
    markTemplateEval(span, { ...OK, inputOrigin: "run_conf" });
    markTemplateEval(span, { ...OK, inputOrigin: "run_conf", renderPasses: 3 });
  });
  const a = attrs(exporter);
  expect(a["trustabl.template_eval.input_origin"]).toBe("run_conf");
  expect(a["trustabl.template_eval.render_passes"]).toBe(3);
});

it("test_the_renderer_that_ran_the_extra_pass_is_kept", () => {
  // Airflow CVE-2026-120353: the runner rendered once, the decorator again.
  const { tracer, exporter } = tracing();
  withSpan(tracer, "execute_task", (span) => {
    markTemplateEval(span, OK);
    markTemplateEval(span, { ...OK, renderPasses: 2, renderer: "decorator" });
  });
  const a = attrs(exporter);
  expect(a["trustabl.template_eval.render_passes"]).toBe(2);
  expect(a["trustabl.template_eval.renderer"]).toBe("decorator");
});

it("test_a_tie_on_passes_keeps_the_earlier_renderer", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "execute_task", (span) => {
    markTemplateEval(span, { ...OK, renderPasses: 2 });
    markTemplateEval(span, { ...OK, renderPasses: 2, renderer: "harness" });
  });
  const a = attrs(exporter);
  expect(a["trustabl.template_eval.render_passes"]).toBe(2);
  expect(a["trustabl.template_eval.renderer"]).toBe("task_runner");
});

it("test_a_span_whose_attributes_cannot_be_read_takes_each_call_as_given", () => {
  // A limit, not a goal: with nothing to merge with, a later call overwrites.
  const { span, written } = opaqueSpan();
  markTemplateEval(span, { inputOrigin: "model_output", renderPasses: 2, renderer: "decorator", contextSecrets: true });
  markTemplateEval(span, OK);
  expect(written).toEqual({
    "trustabl.template_eval.input_origin": "operator",
    "trustabl.template_eval.render_passes": 1,
    "trustabl.template_eval.renderer": "task_runner",
    "trustabl.template_eval.context_secrets": false,
  });
});

it("test_no_active_span_is_a_silent_no_op", () => {
  markTemplateEval(undefined, OK);
});

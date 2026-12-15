/**
 * Template evaluation: did a template engine evaluate outside text, and how
 * many times? Mirrors python/tests/test_template_eval.py.
 */

import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { INVALID_SPAN_CONTEXT, type Span, trace } from "@opentelemetry/api";
import type { InMemorySpanExporter } from "@opentelemetry/sdk-trace-base";
import { expect, it } from "vitest";

import { type TemplateEval, keys, markTemplateEval } from "../src/index.js";
import { finished, tracing, withSpan } from "./tracing.js";

const MANIFEST = fileURLToPath(new URL("../../spec/keys.json", import.meta.url));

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
  ["contextSecrets", undefined], ["inputOrigin", ["operator"]], ["renderer", {}],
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

it("test_three_calls_merge_into_one_answer", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "execute_task", (span) => {
    markTemplateEval(span, { inputOrigin: "operator", renderPasses: 1, renderer: "task_runner", contextSecrets: false });
    markTemplateEval(span, { inputOrigin: "operator", renderPasses: 2, renderer: "decorator", contextSecrets: false });
    markTemplateEval(span, { inputOrigin: "run_conf", renderPasses: 2, renderer: "harness", contextSecrets: true });
  });
  const a = attrs(exporter);
  expect(a["trustabl.template_eval.input_origin"]).toBe("mixed");
  expect(a["trustabl.template_eval.render_passes"]).toBe(2);
  expect(a["trustabl.template_eval.renderer"]).toBe("decorator");
  expect(a["trustabl.template_eval.context_secrets"]).toBe(true);
});

it("test_mixed_stays_mixed_when_an_earlier_origin_returns", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "execute_task", (span) => {
    markTemplateEval(span, OK);
    markTemplateEval(span, { ...OK, inputOrigin: "run_conf" });
    markTemplateEval(span, OK);
  });
  expect(attrs(exporter)["trustabl.template_eval.input_origin"]).toBe("mixed");
});

it("test_a_wrong_type_earlier_pass_count_is_ignored", () => {
  // An earlier pass count that is not an integer counts as absent: the new call's passes and renderer win.
  const { tracer, exporter } = tracing();
  withSpan(tracer, "execute_task", (span) => {
    span.setAttributes({
      "trustabl.template_eval.input_origin": "operator",
      "trustabl.template_eval.render_passes": 2.5,
      "trustabl.template_eval.renderer": "task_runner",
    });
    markTemplateEval(span, { ...OK, renderPasses: 2, renderer: "decorator" });
  });
  const a = attrs(exporter);
  expect(a["trustabl.template_eval.render_passes"]).toBe(2);
  expect(a["trustabl.template_eval.renderer"]).toBe("decorator");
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

it("test_template_eval_is_a_no_op_on_a_non_recording_span_even_with_bad_input", () => {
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
  markTemplateEval(span, { inputOrigin: "user", renderPasses: 0, renderer: "jinja", contextSecrets: "yes" } as never);
  expect(written).toEqual([]);
});

it("test_template_eval_group_in_the_manifest_matches_the_keys_module", () => {
  const m = JSON.parse(readFileSync(MANIFEST, "utf8"));
  const group = m.template_eval.attributes as string[];
  expect(group).toEqual([
    keys.TEMPLATE_EVAL_INPUT_ORIGIN, keys.TEMPLATE_EVAL_RENDER_PASSES,
    keys.TEMPLATE_EVAL_RENDERER, keys.TEMPLATE_EVAL_CONTEXT_SECRETS,
  ]);
  for (const name of group) expect(m.attributes).toContain(name);
  const defined = Object.entries(keys)
    .filter(([k, v]) => k.startsWith("TEMPLATE_EVAL_") && typeof v === "string")
    .map(([, v]) => v);
  expect(new Set(defined)).toEqual(new Set(group));
});

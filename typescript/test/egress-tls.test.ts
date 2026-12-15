/**
 * Egress TLS posture: was the certificate checked on the connection that
 * carried a model or tool request, and did a retry drop the check?
 * Mirrors python/tests/test_egress_tls.py.
 */

import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { INVALID_SPAN_CONTEXT, type Span, trace } from "@opentelemetry/api";
import type { InMemorySpanExporter } from "@opentelemetry/sdk-trace-base";
import { expect, it } from "vitest";

import { keys, markEgressTls } from "../src/index.js";
import { finished, tracing, withSpan } from "./tracing.js";

const MANIFEST = fileURLToPath(new URL("../../spec/keys.json", import.meta.url));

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

it("test_writes_both_egress_tls_labels", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "chat gpt", (span) => markEgressTls(span, { verify: "off", downgrade: "retry_unverified" }));
  const a = attrs(exporter);
  expect(a["trustabl.egress.tls_verify"]).toBe("off");
  expect(a["trustabl.egress.tls_downgrade"]).toBe("retry_unverified");
});

it("test_downgrade_defaults_to_none", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "chat gpt", (span) => markEgressTls(span, { verify: "full" }));
  const a = attrs(exporter);
  expect(a["trustabl.egress.tls_verify"]).toBe("full");
  expect(a["trustabl.egress.tls_downgrade"]).toBe("none");
});

it.each([null, undefined])("test_a_missing_downgrade_means_none %s", (missing) => {
  // null and undefined are "not given", as Python's None and Go's "" are.
  const { tracer, exporter } = tracing();
  withSpan(tracer, "chat gpt", (span) => markEgressTls(span, { verify: "off", downgrade: missing } as never));
  const a = attrs(exporter);
  expect(a["trustabl.egress.tls_verify"]).toBe("off");
  expect(a["trustabl.egress.tls_downgrade"]).toBe("none");
});

it.each([
  ["verify", "yes"], ["downgrade", "retry"], ["verify", "FULL"], ["verify", undefined],
  ["verify", ["full"]], ["downgrade", {}], ["verify", {}], ["downgrade", ["none"]],
])("test_rejects_an_invalid_egress_tls_value %s=%s", (field, value) => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "chat gpt", (span) => {
    expect(() => markEgressTls(span, { verify: "off", [field]: value } as never)).toThrow(RangeError);
    expect(() => markEgressTls(span, { verify: "off", [field]: value } as never)).toThrow(`egress tls ${field}`);
  });
  expect(Object.keys(attrs(exporter)).filter((k) => k.startsWith("trustabl.egress."))).toEqual([]);
});

it.each(["full", "custom_ca"] as const)("test_an_unverified_retry_on_one_span_is_a_downgrade %s", (verified) => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "chat gpt", (span) => {
    markEgressTls(span, { verify: verified });
    markEgressTls(span, { verify: "off" });
  });
  const a = attrs(exporter);
  expect(a["trustabl.egress.tls_verify"]).toBe("off");
  expect(a["trustabl.egress.tls_downgrade"]).toBe("retry_unverified");
});

it("test_a_stronger_later_call_keeps_the_weaker_posture", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "chat gpt", (span) => {
    markEgressTls(span, { verify: "off", downgrade: "retry_unverified" });
    markEgressTls(span, { verify: "full" });
  });
  const a = attrs(exporter);
  expect(a["trustabl.egress.tls_verify"]).toBe("off");
  expect(a["trustabl.egress.tls_downgrade"]).toBe("retry_unverified");
});

it("test_a_custom_ca_call_after_a_full_one_is_not_a_downgrade", () => {
  // Both were checked: the weaker posture is kept, but nothing was dropped.
  const { tracer, exporter } = tracing();
  withSpan(tracer, "chat gpt", (span) => {
    markEgressTls(span, { verify: "full" });
    markEgressTls(span, { verify: "custom_ca" });
  });
  const a = attrs(exporter);
  expect(a["trustabl.egress.tls_verify"]).toBe("custom_ca");
  expect(a["trustabl.egress.tls_downgrade"]).toBe("none");
});

it("test_an_explicit_retry_unverified_sticks", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "chat gpt", (span) => {
    markEgressTls(span, { verify: "off", downgrade: "retry_unverified" });
    markEgressTls(span, { verify: "off" });
  });
  const a = attrs(exporter);
  expect(a["trustabl.egress.tls_verify"]).toBe("off");
  expect(a["trustabl.egress.tls_downgrade"]).toBe("retry_unverified");
});

it("test_a_verified_call_after_a_downgrade_does_not_undo_it", () => {
  // full, then off (detected), then full again: the span still says off and retry_unverified.
  const { tracer, exporter } = tracing();
  withSpan(tracer, "chat gpt", (span) => {
    markEgressTls(span, { verify: "full" });
    markEgressTls(span, { verify: "off" });
    markEgressTls(span, { verify: "full" });
  });
  const a = attrs(exporter);
  expect(a["trustabl.egress.tls_verify"]).toBe("off");
  expect(a["trustabl.egress.tls_downgrade"]).toBe("retry_unverified");
});

it("test_a_switch_to_plain_http_is_not_a_downgrade", () => {
  // A router falling back to a local http:// server is a new URL, not a retry.
  const { tracer, exporter } = tracing();
  withSpan(tracer, "chat gpt", (span) => {
    markEgressTls(span, { verify: "full" });
    markEgressTls(span, { verify: "not_tls" });
  });
  const a = attrs(exporter);
  expect(a["trustabl.egress.tls_verify"]).toBe("not_tls");
  expect(a["trustabl.egress.tls_downgrade"]).toBe("none");
});

it("test_a_later_off_after_not_tls_is_not_a_downgrade", () => {
  // Nothing was verified to drop: not_tls is kept and no downgrade is invented.
  const { tracer, exporter } = tracing();
  withSpan(tracer, "chat gpt", (span) => {
    markEgressTls(span, { verify: "not_tls" });
    markEgressTls(span, { verify: "off" });
  });
  const a = attrs(exporter);
  expect(a["trustabl.egress.tls_verify"]).toBe("not_tls");
  expect(a["trustabl.egress.tls_downgrade"]).toBe("none");
});

it("test_an_earlier_unverified_posture_means_a_later_off_is_not_a_downgrade", () => {
  // The span keeps no call history, only the weakest posture so far: after
  // full then not_tls it is not_tls, which is unverified, so a later off is
  // not detected as a downgrade.
  const { tracer, exporter } = tracing();
  withSpan(tracer, "chat gpt", (span) => {
    markEgressTls(span, { verify: "full" });
    markEgressTls(span, { verify: "not_tls" });
    markEgressTls(span, { verify: "off" });
  });
  const a = attrs(exporter);
  expect(a["trustabl.egress.tls_verify"]).toBe("not_tls");
  expect(a["trustabl.egress.tls_downgrade"]).toBe("none");
});

it("test_an_explicit_retry_with_not_tls_is_accepted", () => {
  // A caller that knows its plain-HTTP call is a retry says so itself.
  const { tracer, exporter } = tracing();
  withSpan(tracer, "chat gpt", (span) => markEgressTls(span, { verify: "not_tls", downgrade: "retry_unverified" }));
  const a = attrs(exporter);
  expect(a["trustabl.egress.tls_verify"]).toBe("not_tls");
  expect(a["trustabl.egress.tls_downgrade"]).toBe("retry_unverified");
});

it.each(["full", "custom_ca"] as const)("test_rejects_a_verified_call_marked_as_a_downgrade %s", (verified) => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "chat gpt", (span) => {
    expect(() => markEgressTls(span, { verify: verified, downgrade: "retry_unverified" })).toThrow(RangeError);
  });
  expect(Object.keys(attrs(exporter)).filter((k) => k.startsWith("trustabl.egress."))).toEqual([]);
});

it.each(["full", "not_tls"])("test_a_wrong_type_earlier_egress_tls_value_is_ignored %s", (earlier) => {
  // An earlier value that is not a string counts as absent: an array holding
  // "full" is not a verified call, so off after it is not a downgrade, and an
  // array holding "not_tls" is not a weaker posture to keep.
  const { tracer, exporter } = tracing();
  withSpan(tracer, "chat gpt", (span) => {
    span.setAttributes({
      "trustabl.egress.tls_verify": [earlier],
      "trustabl.egress.tls_downgrade": ["retry_unverified"],
    });
    markEgressTls(span, { verify: "off" });
  });
  const a = attrs(exporter);
  expect(a["trustabl.egress.tls_verify"]).toBe("off");
  expect(a["trustabl.egress.tls_downgrade"]).toBe("none");
});

it("test_an_unreadable_span_takes_each_egress_tls_call_as_given", () => {
  // A limit, not a goal: with nothing to merge with, a later call overwrites
  // and a downgrade can't be detected. Real SDK spans are readable.
  const { span, written } = opaqueSpan();
  markEgressTls(span, { verify: "full" });
  markEgressTls(span, { verify: "off" });
  expect(written).toEqual({ "trustabl.egress.tls_verify": "off", "trustabl.egress.tls_downgrade": "none" });
});

it("test_no_active_span_is_a_silent_no_op", () => {
  markEgressTls(undefined, { verify: "off" });
});

it("test_egress_tls_is_a_no_op_on_a_non_recording_span_even_with_bad_input", () => {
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
  markEgressTls(span, { verify: "yes", downgrade: ["retry"] } as never);
  expect(written).toEqual([]);
});

it("test_egress_group_in_the_manifest_matches_the_keys_module", () => {
  const m = JSON.parse(readFileSync(MANIFEST, "utf8"));
  const group = m.egress.attributes as string[];
  expect(group).toEqual([keys.EGRESS_TLS_VERIFY, keys.EGRESS_TLS_DOWNGRADE]);
  for (const name of group) expect(m.attributes).toContain(name);
  const defined = Object.entries(keys)
    .filter(([k, v]) => k.startsWith("EGRESS_") && typeof v === "string")
    .map(([, v]) => v);
  expect(new Set(defined)).toEqual(new Set(group));
});

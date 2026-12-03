/**
 * Batch A labels: Graduated Containment, Sandbox Policy Assurance, Contract-Drift, Fleet Watch.
 * Mirrors python/tests/test_feature_labels_a.py.
 */

import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { INVALID_SPAN_CONTEXT, trace } from "@opentelemetry/api";
import { expect, it } from "vitest";

import {
  keys,
  markContainment,
  markContractDrift,
  markFleetWatch,
  markSandboxAssurance,
} from "../src/index.js";
import { finished, tracing, withSpan } from "./tracing.js";

const MANIFEST = fileURLToPath(new URL("../../spec/keys.json", import.meta.url));
const SECRET = "patient Jane Doe, SSN 123-45-6789";
const TIP = "a".repeat(64);
const LOADED = "b".repeat(64);

// Deliberately loosely typed: the cases below pass values a JavaScript caller could.
type Loose = Record<string, unknown>;
const loose = <T>(o: Loose): T => o as T;

// ---- Graduated Containment

it("test_containment_labels", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "agent_session", (span) =>
    markContainment(span, {
      agentId: "agent-7",
      containmentLevel: "constrain",
      hookStatus: "disabled",
      policyCeilingHit: true,
      unsandboxedRun: true,
      bridgeAccess: true,
      goalBlocked: true,
    }),
  );
  const a = finished(exporter).attributes;
  expect(a["gen_ai.agent.id"]).toBe("agent-7");
  expect(a["trustabl.containment_level"]).toBe("constrain");
  expect(a["trustabl.hook.status"]).toBe("disabled");
  for (const k of [
    "trustabl.policy.ceiling_hit",
    "trustabl.unsandboxed_run",
    "trustabl.bridge_access",
    "trustabl.goal_blocked",
  ]) {
    expect(a[k]).toBe(true);
  }
});

it("test_containment_omits_what_was_not_given", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "agent_session", (span) => markContainment(span, { hookStatus: "enabled" }));
  expect({ ...finished(exporter).attributes }).toEqual({ "trustabl.hook.status": "enabled" });
});

it("test_containment_false_is_a_real_answer", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "agent_session", (span) =>
    markContainment(span, { goalBlocked: false, bridgeAccess: false }),
  );
  const a = finished(exporter).attributes;
  expect(a["trustabl.goal_blocked"]).toBe(false);
  expect(a["trustabl.bridge_access"]).toBe(false);
});

it.each([
  { containmentLevel: "locked" },
  { hookStatus: "off" },
  { goalBlocked: "true" },
  { goalBlocked: 1 },
  { unsandboxedRun: "yes" },
  { agentId: "" },
  { agentId: "two words" },
  { agentId: "agent-7\n" },
  { agentId: "a\u2003b" },
  { agentId: 7 },
])("test_containment_rejects_bad_input_and_writes_nothing %j", (kw) => {
  const { tracer, exporter } = tracing();
  const args = { containmentLevel: "constrain", hookStatus: "enabled", bridgeAccess: true, ...kw };
  withSpan(tracer, "agent_session", (span) => {
    expect(() => markContainment(span, loose(args))).toThrow(RangeError);
  });
  expect({ ...finished(exporter).attributes }).toEqual({});
});

// ---- Sandbox Policy Assurance

it("test_sandbox_assurance_labels", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "sandbox_load", (span) =>
    markSandboxAssurance(span, {
      agentId: "agent-7",
      proofResult: "pass",
      proverResult: "unsat",
      ceilingHit: false,
      tightenerProposed: true,
      schemaVersion: "openshell-1.2",
      tipHash: TIP,
      loadedHash: LOADED,
    }),
  );
  const a = finished(exporter).attributes;
  expect(a["trustabl.sandbox.proof_result"]).toBe("pass");
  expect(a["trustabl.sandbox.prover_result"]).toBe("unsat");
  expect(a["trustabl.sandbox.ceiling_hit"]).toBe(false);
  expect(a["trustabl.sandbox.tightener_proposed"]).toBe(true);
  expect(a["trustabl.sandbox.schema_version"]).toBe("openshell-1.2");
  expect(a["trustabl.sandbox.tip_hash"]).toBe(TIP);
  expect(a["trustabl.sandbox.loaded_hash"]).toBe(LOADED);
  expect(a["gen_ai.agent.id"]).toBe("agent-7");
});

it("test_sandbox_assurance_omits_what_was_not_given", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "sandbox_load", (span) => markSandboxAssurance(span, { proverResult: "disabled" }));
  expect({ ...finished(exporter).attributes }).toEqual({
    "trustabl.sandbox.prover_result": "disabled",
  });
});

it.each([
  { proofResult: "ok" },
  { proverResult: "maybe" },
  { ceilingHit: "true" },
  { tightenerProposed: 1 },
  { schemaVersion: "v 1" },
  { schemaVersion: "x".repeat(65) },
  { tipHash: "A".repeat(64) },
  { tipHash: "a".repeat(63) },
  { tipHash: `${TIP}\n` },
  { loadedHash: "/etc/passwd" },
  { loadedHash: SECRET },
])("test_sandbox_assurance_rejects_bad_input_and_writes_nothing %j", (kw) => {
  const { tracer, exporter } = tracing();
  const args = { proofResult: "pass", tipHash: TIP, ...kw };
  withSpan(tracer, "sandbox_load", (span) => {
    expect(() => markSandboxAssurance(span, loose(args))).toThrow(RangeError);
  });
  expect({ ...finished(exporter).attributes }).toEqual({});
});

it("test_sandbox_assurance_has_no_counterexample_key", () => {
  const defined = (Object.values(keys) as unknown[]).filter((v) => typeof v === "string");
  expect(defined).not.toContain("trustabl.sandbox.prover_counterexample");
});

// ---- Contract-Drift

it("test_contract_drift_labels", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "drift_check", (span) =>
    markContractDrift(span, {
      agentId: "agent-7",
      detected: true,
      pep: "openshell",
      goal: false,
      ceilingNarrowed: true,
    }),
  );
  const a = finished(exporter).attributes;
  expect(a["trustabl.drift.detected"]).toBe(true);
  expect(a["trustabl.drift.pep"]).toBe("openshell");
  expect(a["trustabl.drift.goal"]).toBe(false);
  expect(a["trustabl.drift.ceiling_narrowed"]).toBe(true);
  expect(a["gen_ai.agent.id"]).toBe("agent-7");
});

it("test_contract_drift_omits_what_was_not_given", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "drift_check", (span) => markContractDrift(span, { detected: true }));
  expect({ ...finished(exporter).attributes }).toEqual({ "trustabl.drift.detected": true });
});

it.each([
  { pep: "firewall" },
  { pep: "hooks" },
  { detected: "true" },
  { goal: 0 },
  { ceilingNarrowed: "no" },
  { agentId: "" },
])("test_contract_drift_rejects_bad_input_and_writes_nothing %j", (kw) => {
  const { tracer, exporter } = tracing();
  const args = { detected: true, pep: "gateway", ...kw };
  withSpan(tracer, "drift_check", (span) => {
    expect(() => markContractDrift(span, loose(args))).toThrow(RangeError);
  });
  expect({ ...finished(exporter).attributes }).toEqual({});
});

// ---- Fleet Watch

it("test_fleet_watch_labels", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "fleet_incident", (span) =>
    markFleetWatch(span, {
      agentId: "agent-7",
      incidentId: "inc_01",
      topCorrelation: "file:3fa9c2",
      correlationRank: 1,
      alsoExposed: 4,
      blacklistActive: true,
    }),
  );
  const a = finished(exporter).attributes;
  expect(a["trustabl.fleet.incident_id"]).toBe("inc_01");
  expect(a["trustabl.fleet.top_correlation"]).toBe("file:3fa9c2");
  expect(a["trustabl.fleet.correlation_rank"]).toBe(1);
  expect(a["trustabl.fleet.also_exposed"]).toBe(4);
  expect(a["trustabl.fleet.blacklist_active"]).toBe(true);
  expect(a["gen_ai.agent.id"]).toBe("agent-7");
});

it.each(["file:3fa9c2", "host:h_01", "class+multi-identity"])(
  "test_fleet_watch_accepts_the_three_correlation_shapes %s",
  (value) => {
    const { tracer, exporter } = tracing();
    withSpan(tracer, "fleet_incident", (span) => markFleetWatch(span, { topCorrelation: value }));
    expect(finished(exporter).attributes["trustabl.fleet.top_correlation"]).toBe(value);
  },
);

it("test_fleet_watch_zero_also_exposed_is_written", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "fleet_incident", (span) => markFleetWatch(span, { alsoExposed: 0 }));
  expect(finished(exporter).attributes["trustabl.fleet.also_exposed"]).toBe(0);
});

it("test_fleet_watch_omits_what_was_not_given", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "fleet_incident", (span) => markFleetWatch(span, { incidentId: "inc_01" }));
  expect({ ...finished(exporter).attributes }).toEqual({ "trustabl.fleet.incident_id": "inc_01" });
});

it.each([
  { incidentId: "" },
  { incidentId: "inc 01" },
  { incidentId: "inc_01\n" },
  { incidentId: "x".repeat(65) },
  { topCorrelation: "file:/etc/passwd" },
  { topCorrelation: "host:db.internal.example.com" },
  { topCorrelation: "file:" },
  { topCorrelation: "user:abc" },
  { topCorrelation: SECRET },
  { topCorrelation: "class+multi-identity " },
  { topCorrelation: 5 },
  { correlationRank: 0 },
  { correlationRank: true },
  { correlationRank: "1" },
  { alsoExposed: -1 },
  { alsoExposed: 1.5 },
  { alsoExposed: false },
  { blacklistActive: "true" },
  { agentId: "" },
])("test_fleet_watch_rejects_bad_input_and_writes_nothing %j", (kw) => {
  const { tracer, exporter } = tracing();
  const args = { incidentId: "inc_01", alsoExposed: 2, ...kw };
  withSpan(tracer, "fleet_incident", (span) => {
    expect(() => markFleetWatch(span, loose(args))).toThrow(RangeError);
  });
  expect({ ...finished(exporter).attributes }).toEqual({});
});

// ---- Shared: no-op without a usable span, no content, enums pinned to the manifest

function callAll(span: Parameters<typeof markContainment>[0]): void {
  markContainment(span, { containmentLevel: "isolate", hookStatus: "enabled", goalBlocked: true });
  markSandboxAssurance(span, { proofResult: "fail", tipHash: TIP, loadedHash: LOADED });
  markContractDrift(span, { detected: true, pep: "mxc" });
  markFleetWatch(span, { incidentId: "inc_01", topCorrelation: "host:h1", alsoExposed: 3 });
}

it("test_feature_helpers_are_no_ops_without_a_usable_span", () => {
  const { tracer, exporter } = tracing();
  callAll(undefined);
  callAll(trace.wrapSpanContext(INVALID_SPAN_CONTEXT));
  const span = tracer.startSpan("ended");
  span.end();
  callAll(span); // ended: not recording
  expect({ ...exporter.getFinishedSpans()[0].attributes }).toEqual({});
});

it("test_feature_helpers_do_not_raise_on_a_bad_value_without_a_usable_span", () => {
  // Absent tracing must never crash the workload; bad input surfaces when tracing is on.
  const inert = trace.wrapSpanContext(INVALID_SPAN_CONTEXT);
  markContainment(undefined, loose({ containmentLevel: "nonsense" }));
  markSandboxAssurance(inert, loose({ tipHash: "not a hash" }));
  markContractDrift(undefined, loose({ pep: "nonsense" }));
  markFleetWatch(inert, loose({ topCorrelation: "/etc/passwd" }));
});

it("test_no_free_text_reaches_a_feature_label", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "everything", (span) => {
    callAll(span);
    expect(() => markFleetWatch(span, { topCorrelation: SECRET })).toThrow(RangeError);
    expect(() => markFleetWatch(span, { incidentId: SECRET })).toThrow(RangeError);
    expect(() => markSandboxAssurance(span, { schemaVersion: SECRET })).toThrow(RangeError);
    expect(() => markContainment(span, { agentId: SECRET })).toThrow(RangeError);
  });
  const written = JSON.stringify(finished(exporter).attributes);
  expect(written).not.toContain(SECRET);
  expect(written).not.toContain("Jane Doe");
});

it("test_feature_label_values_are_bounded_in_length", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "everything", (span) => callAll(span));
  for (const [key, value] of Object.entries(finished(exporter).attributes)) {
    if (typeof value === "string") expect(value.length, `${key} is unbounded`).toBeLessThanOrEqual(64);
  }
});

it("test_feature_enums_match_the_manifest", () => {
  const m = JSON.parse(readFileSync(MANIFEST, "utf8")).enums;
  const sorted = (values: Iterable<string>) => [...values].sort();
  expect(sorted(keys.HOOK_STATUSES)).toEqual(sorted(m.hook_status));
  expect(sorted(keys.CONTAINMENT_LEVELS)).toEqual(sorted(m.containment_level));
  expect([...keys.CONTAINMENT_LEVEL_ORDER]).toEqual(m.containment_level);
  expect(sorted(keys.PROOF_RESULTS)).toEqual(sorted(m.proof_result));
  expect(sorted(keys.PROVER_RESULTS)).toEqual(sorted(m.prover_result));
  expect(sorted(keys.DRIFT_PEPS)).toEqual(sorted(m.drift_pep));
  expect(sorted(keys.FLEET_CORRELATION_KINDS)).toEqual(sorted(m.fleet_correlation_kind));
});

it("test_feature_labels_a_are_in_the_manifest_attributes", () => {
  const manifest = JSON.parse(readFileSync(MANIFEST, "utf8"));
  const listed = new Set<string>(Object.values(manifest.feature_labels_a.features).flat() as string[]);
  const attributes = new Set<string>(manifest.attributes);
  expect([...listed].filter((k) => !attributes.has(k))).toEqual([]);
  expect(listed.size).toBe(22);
});

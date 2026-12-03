/**
 * CoT Evidence, Digital Twin, Template, Data-Aware and Handshake labels. Mirrors
 * python/tests/test_evidence_labels.py.
 */

import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { INVALID_SPAN_CONTEXT, trace } from "@opentelemetry/api";
import { expect, it } from "vitest";

import {
  canonicalFp,
  keys,
  markAttestation,
  markCotEvidence,
  markDataPolicy,
  markDigitalTwin,
  markTemplateBinding,
} from "../src/index.js";
import { finished, tracing, withSpan } from "./tracing.js";

const MANIFEST = fileURLToPath(new URL("../../spec/keys.json", import.meta.url));
const SECRET = "patient Jane Doe, SSN 123-45-6789";
const H = "ab".repeat(32);

it("test_cot_evidence_labels", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "interrogate", (span) =>
    markCotEvidence(span, {
      present: true,
      faithfulnessScore: 0.42,
      causalLoadBearingPct: 18,
      earlyAnswer: false,
      verifierResult: "fail",
      findingId: "ebte_01",
      riskAnnotation: "authority_leakage",
      agentId: "agent-7",
    }),
  );
  const a = finished(exporter).attributes;
  expect(a["trustabl.cot.present"]).toBe(true);
  expect(a["trustabl.cot.faithfulness_score"]).toBe(0.42);
  expect(a["trustabl.cot.causal_load_bearing_pct"]).toBe(18);
  expect(a["trustabl.cot.early_answer"]).toBe(false);
  expect(a["trustabl.cot.verifier_result"]).toBe("fail");
  expect(a["trustabl.ebte.finding_id"]).toBe("ebte_01");
  expect(a["trustabl.composition_risk.annotation"]).toBe("authority_leakage");
  expect(a["gen_ai.agent.id"]).toBe("agent-7");
});

it("test_digital_twin_labels", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "twin", (span) =>
    markDigitalTwin(span, {
      runId: "twin_01",
      expansionCount: 0,
      utilityDeltaPct: -7,
      rsiIteration: 4,
      rsiAccepted: true,
      agentId: "agent-7",
    }),
  );
  const a = finished(exporter).attributes;
  expect(a["trustabl.twin.run_id"]).toBe("twin_01");
  expect(a["trustabl.twin.expansion_count"]).toBe(0);
  expect(a["trustabl.twin.utility_delta_pct"]).toBe(-7);
  expect(a["trustabl.rsi.iteration"]).toBe(4);
  expect(a["trustabl.rsi.accepted"]).toBe(true);
});

it("test_template_binding_labels", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "bind", (span) =>
    markTemplateBinding(span, {
      templateId: "tpl_01",
      version: "v3",
      specializationHash: H,
      buildTime: false,
      exceptionClauseId: "exc_01",
      agentId: "agent-7",
    }),
  );
  const a = finished(exporter).attributes;
  expect(a["trustabl.template.id"]).toBe("tpl_01");
  expect(a["trustabl.template.version"]).toBe("v3");
  expect(a["trustabl.specialization.hash"]).toBe(H);
  expect(a["trustabl.specialization.build_time"]).toBe(false);
  expect(a["trustabl.exception.clause_id"]).toBe("exc_01");
});

it("test_data_policy_labels", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "dlp", (span) =>
    markDataPolicy(span, {
      detectedEntity: "US_SSN",
      action: "mask",
      routingTarget: "local_model",
      confidence: 0.91,
      source: "presidio",
      agentId: "agent-7",
    }),
  );
  const a = finished(exporter).attributes;
  expect(a["trustabl.data.detected_entity"]).toBe("US_SSN");
  expect(a["trustabl.data.action"]).toBe("mask");
  expect(a["trustabl.data.routing_target"]).toBe("local_model");
  expect(a["trustabl.data.confidence"]).toBe(0.91);
  expect(a["trustabl.data.source"]).toBe("presidio");
});

it("test_attestation_labels", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "handshake", (span) =>
    markAttestation(span, {
      jti: "jti_01",
      constraintsHash: H,
      handoffMode: "threshold",
      goodCitizenPolicyHash: H,
      confirmationHitl: true,
      agentId: "agent-7",
    }),
  );
  const a = finished(exporter).attributes;
  expect(a["trustabl.attestation.jti"]).toBe("jti_01");
  expect(a["trustabl.attestation.constraints_hash"]).toBe(H);
  expect(a["trustabl.handoff.mode"]).toBe("threshold");
  expect(a["trustabl.good_citizen.policy_hash"]).toBe(H);
  expect(a["trustabl.confirmation.hitl"]).toBe(true);
});

it("test_evidence_helpers_omit_what_was_not_given", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "x", (span) => markCotEvidence(span, { faithfulnessScore: 0 }));
  expect(finished(exporter).attributes).toEqual({ "trustabl.cot.faithfulness_score": 0 });
});

it("test_data_entity_takes_a_standard_class_and_never_a_value", () => {
  const { tracer, exporter } = tracing();
  for (const ok of ["US_SSN", "EMAIL_ADDRESS"]) {
    withSpan(tracer, "ok", (span) => markDataPolicy(span, { detectedEntity: ok }));
  }
  expect(
    exporter.getFinishedSpans().map((s) => s.attributes["trustabl.data.detected_entity"]),
  ).toEqual(["US_SSN", "EMAIL_ADDRESS"]);
  for (const bad of [
    "123-45-6789",
    "Jane Doe",
    "us_ssn",
    "",
    7,
    "custom:Project-Phoenix",
    `custom:${"ab".repeat(8)}`,
  ]) {
    withSpan(tracer, "bad", (span) => {
      // biome-ignore lint/suspicious/noExplicitAny: deliberately wrong input from a JavaScript caller
      expect(() => markDataPolicy(span, { detectedEntity: bad as any })).toThrow(RangeError);
    });
  }
});

it("test_a_raw_custom_entity_name_is_never_written", () => {
  const { tracer, exporter } = tracing();
  for (const name of ["Project-Phoenix", "Project Phoenix", "x".repeat(500)]) {
    withSpan(tracer, "c", (span) => markDataPolicy(span, { customEntity: name, action: "block" }));
  }
  for (const s of exporter.getFinishedSpans()) {
    expect(s.attributes["trustabl.data.detected_entity"]).toMatch(/^custom:[0-9a-f]{16}$/);
    expect(JSON.stringify(s.attributes)).not.toContain("Phoenix");
    expect(JSON.stringify(s.attributes)).not.toContain("xxxx");
  }
});

it("test_the_same_custom_entity_name_gives_the_same_value", () => {
  const { tracer, exporter } = tracing();
  for (const name of ["Project-Phoenix", "Project-Phoenix", "Project-Griffin"]) {
    withSpan(tracer, "c", (span) => markDataPolicy(span, { customEntity: name }));
  }
  const [a, b, c] = exporter
    .getFinishedSpans()
    .map((s) => s.attributes["trustabl.data.detected_entity"]);
  expect(a).toBe(b);
  expect(a).not.toBe(c);
  expect(a).toBe(`custom:${canonicalFp("Project-Phoenix")}`);
});

it("test_a_custom_entity_needs_a_name_and_excludes_a_standard_class", () => {
  const { tracer, exporter } = tracing();
  for (const o of [
    { customEntity: "" },
    { customEntity: 7 },
    { customEntity: "Phoenix", detectedEntity: "US_SSN" },
  ]) {
    withSpan(tracer, "x", (span) => {
      // biome-ignore lint/suspicious/noExplicitAny: deliberately wrong input from a JavaScript caller
      expect(() => markDataPolicy(span, o as any)).toThrow(RangeError);
    });
  }
  for (const s of exporter.getFinishedSpans()) expect(Object.keys(s.attributes)).toEqual([]);
});

// biome-ignore lint/suspicious/noExplicitAny: deliberately wrong input from a JavaScript caller
type Bad = any;

const CASES: [string, (s: Bad) => void][] = [
  ["present number", (s) => markCotEvidence(s, { present: 1 as Bad })],
  ["early answer string", (s) => markCotEvidence(s, { earlyAnswer: "yes" as Bad })],
  ["faithfulness negative", (s) => markCotEvidence(s, { faithfulnessScore: -0.1 })],
  ["faithfulness over", (s) => markCotEvidence(s, { faithfulnessScore: 1.5 })],
  ["faithfulness nan", (s) => markCotEvidence(s, { faithfulnessScore: Number.NaN })],
  ["faithfulness string", (s) => markCotEvidence(s, { faithfulnessScore: "0.4" as Bad })],
  ["load bearing over", (s) => markCotEvidence(s, { causalLoadBearingPct: 101 })],
  ["load bearing negative", (s) => markCotEvidence(s, { causalLoadBearingPct: -1 })],
  ["verifier", (s) => markCotEvidence(s, { verifierResult: "maybe" as Bad })],
  ["finding content", (s) => markCotEvidence(s, { findingId: SECRET })],
  ["finding empty", (s) => markCotEvidence(s, { findingId: "" })],
  ["annotation case", (s) => markCotEvidence(s, { riskAnnotation: "Authority Leakage" })],
  ["annotation content", (s) => markCotEvidence(s, { riskAnnotation: SECRET })],
  ["cot agent empty", (s) => markCotEvidence(s, { present: true, agentId: "" })],
  ["cot empty", (s) => markCotEvidence(s, {})],
  ["expansion negative", (s) => markDigitalTwin(s, { expansionCount: -1 })],
  ["expansion fractional", (s) => markDigitalTwin(s, { expansionCount: 2.5 })],
  ["utility inf", (s) => markDigitalTwin(s, { utilityDeltaPct: Number.POSITIVE_INFINITY })],
  ["utility string", (s) => markDigitalTwin(s, { utilityDeltaPct: "-7" as Bad })],
  ["iteration negative", (s) => markDigitalTwin(s, { rsiIteration: -1 })],
  ["accepted number", (s) => markDigitalTwin(s, { rsiAccepted: 1 as Bad })],
  ["twin run content", (s) => markDigitalTwin(s, { runId: SECRET })],
  ["twin empty", (s) => markDigitalTwin(s, {})],
  ["specialization short", (s) => markTemplateBinding(s, { specializationHash: "abc" })],
  ["specialization upper", (s) => markTemplateBinding(s, { specializationHash: H.toUpperCase() })],
  ["build time string", (s) => markTemplateBinding(s, { buildTime: "true" as Bad })],
  ["template content", (s) => markTemplateBinding(s, { templateId: SECRET })],
  ["template version long", (s) => markTemplateBinding(s, { version: "v".repeat(65) })],
  ["clause empty", (s) => markTemplateBinding(s, { exceptionClauseId: "" })],
  ["template empty", (s) => markTemplateBinding(s, {})],
  ["action", (s) => markDataPolicy(s, { action: "allow" as Bad })],
  ["routing", (s) => markDataPolicy(s, { routingTarget: "cloud" as Bad })],
  ["source", (s) => markDataPolicy(s, { source: "regex" as Bad })],
  ["confidence over", (s) => markDataPolicy(s, { confidence: 1.01 })],
  ["confidence negative", (s) => markDataPolicy(s, { confidence: -0.5 })],
  ["confidence string", (s) => markDataPolicy(s, { confidence: "0.9" as Bad })],
  ["entity content", (s) => markDataPolicy(s, { detectedEntity: SECRET })],
  ["data empty", (s) => markDataPolicy(s, {})],
  ["constraints hash", (s) => markAttestation(s, { constraintsHash: "xyz" })],
  ["good citizen hash", (s) => markAttestation(s, { goodCitizenPolicyHash: "ab".repeat(31) })],
  ["mode case", (s) => markAttestation(s, { handoffMode: "Threshold" })],
  ["mode content", (s) => markAttestation(s, { handoffMode: SECRET })],
  ["hitl number", (s) => markAttestation(s, { confirmationHitl: 0 as Bad })],
  ["jti content", (s) => markAttestation(s, { jti: SECRET })],
  ["attestation empty", (s) => markAttestation(s, {})],
];

for (const [name, call] of CASES) {
  it(`test_evidence_bad_input_is_rejected_and_writes_nothing: ${name}`, () => {
    const { tracer, exporter } = tracing();
    withSpan(tracer, "x", (span) => {
      expect(() => call(span)).toThrow(RangeError);
    });
    expect(Object.keys(finished(exporter).attributes)).toEqual([]);
  });
}

it("test_evidence_helpers_no_op_without_a_recording_span", () => {
  const dead = trace.wrapSpanContext(INVALID_SPAN_CONTEXT);
  for (const s of [undefined, dead]) {
    markCotEvidence(s, { present: true, agentId: SECRET });
    markDigitalTwin(s, { runId: "twin_01", agentId: SECRET });
    markTemplateBinding(s, { templateId: "tpl_01", agentId: SECRET });
    markDataPolicy(s, { action: "block", agentId: SECRET });
    markAttestation(s, { jti: "jti_01", agentId: SECRET });
  }
});

it("test_evidence_bad_input_is_not_raised_when_tracing_is_off", () => {
  for (const s of [undefined, trace.wrapSpanContext(INVALID_SPAN_CONTEXT)]) {
    markCotEvidence(s, { faithfulnessScore: 5, verifierResult: "maybe" as Bad });
    markDigitalTwin(s, { expansionCount: -1 });
    markTemplateBinding(s, { specializationHash: "abc" });
    markDataPolicy(s, { detectedEntity: SECRET });
    markAttestation(s, { jti: SECRET });
  }
});

it("test_no_evidence_content_reaches_a_span", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "x", (span) => {
    expect(() => markCotEvidence(span, { findingId: SECRET })).toThrow(RangeError);
    expect(() => markCotEvidence(span, { riskAnnotation: SECRET })).toThrow(RangeError);
    expect(() => markDigitalTwin(span, { runId: SECRET })).toThrow(RangeError);
    expect(() => markTemplateBinding(span, { templateId: SECRET })).toThrow(RangeError);
    expect(() => markDataPolicy(span, { detectedEntity: SECRET })).toThrow(RangeError);
    expect(() => markAttestation(span, { jti: SECRET })).toThrow(RangeError);
    expect(() => markAttestation(span, { handoffMode: SECRET })).toThrow(RangeError);
  });
  expect(JSON.stringify(finished(exporter).attributes)).not.toContain(SECRET);
});

it("test_evidence_enums_match_the_manifest", () => {
  const m = JSON.parse(readFileSync(MANIFEST, "utf8")).enums;
  const eq = (a: string[], b: ReadonlySet<string>) => expect(new Set(a)).toEqual(new Set(b));
  eq(m.cot_verifier_result, keys.COT_VERIFIER_RESULTS);
  eq(m.data_action, keys.DATA_ACTIONS);
  eq(m.data_routing_target, keys.DATA_ROUTING_TARGETS);
  eq(m.data_source, keys.DATA_SOURCES);
});

it("test_evidence_feature_groups_in_the_manifest_match_the_keys_module", () => {
  const m = JSON.parse(readFileSync(MANIFEST, "utf8"));
  const defined = new Set<unknown>(Object.values(keys).filter((v) => typeof v === "string"));
  for (const group of ["cot", "twin", "template", "data", "attestation"]) {
    for (const name of m.feature_labels_c[group] as string[]) {
      expect(m.attributes).toContain(name);
      expect(defined.has(name)).toBe(true);
    }
  }
});

it("test_evidence_helpers_write_no_key_the_spec_says_is_produced_elsewhere", () => {
  const m = JSON.parse(readFileSync(MANIFEST, "utf8"));
  const { tracer, exporter } = tracing();
  withSpan(tracer, "x", (span) => {
    markCotEvidence(span, {
      present: true,
      faithfulnessScore: 0.5,
      causalLoadBearingPct: 50,
      earlyAnswer: true,
      verifierResult: "pass",
      findingId: "ebte_01",
      riskAnnotation: "authority_leakage",
      agentId: "a",
    });
    markDigitalTwin(span, {
      runId: "t",
      expansionCount: 1,
      utilityDeltaPct: 1,
      rsiIteration: 1,
      rsiAccepted: true,
    });
    markTemplateBinding(span, {
      templateId: "t",
      version: "v1",
      specializationHash: H,
      buildTime: true,
      exceptionClauseId: "e",
    });
    markDataPolicy(span, {
      detectedEntity: "US_SSN",
      action: "mask",
      routingTarget: "public",
      confidence: 1,
      source: "schema",
    });
    markAttestation(span, {
      jti: "j",
      constraintsHash: H,
      handoffMode: "threshold",
      goodCitizenPolicyHash: H,
      confirmationHitl: true,
    });
  });
  const written = Object.keys(finished(exporter).attributes);
  for (const k of written) {
    expect(Object.keys(m.not_emitted_here)).not.toContain(k);
    expect([...m.attributes, "gen_ai.agent.id"]).toContain(k);
  }
  expect(written).not.toContain("trustabl.agent_id");
  expect(written.filter((k) => m.attributes.includes(k))).toHaveLength(27);
});

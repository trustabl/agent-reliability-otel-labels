/**
 * Agentic Identity, Admitter, Bound Estate, Collaboration and Intent labels. Mirrors
 * python/tests/test_estate_labels.py.
 */

import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { INVALID_SPAN_CONTEXT, trace } from "@opentelemetry/api";
import { expect, it } from "vitest";

import {
  keys,
  markAdmission,
  markBoundEstate,
  markCollaboration,
  markEdge,
  markIdentity,
  markIntent,
} from "../src/index.js";
import { finished, tracing, withSpan } from "./tracing.js";

const MANIFEST = fileURLToPath(new URL("../../spec/keys.json", import.meta.url));
const SECRET = "patient Jane Doe, SSN 123-45-6789";
const H = "ab".repeat(32);
// biome-ignore lint/suspicious/noExplicitAny: deliberately bad input
type Bad = any;

it("test_estate_identity_labels", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "delegate", (span) =>
    markIdentity(span, {
      delegatorId: "00u1abc",
      snapshotMintedAt: 1764374400,
      snapshotHash: H,
      bindingKind: "okta_user",
      childWithinParent: false,
      debtCode: "IDENTITY_NEQ_RUNTIME",
      ansBinding: true,
      mismatch: true,
      agentId: "agent-7",
    }),
  );
  const a = finished(exporter).attributes;
  expect(a["trustabl.identity.delegator_id"]).toBe("00u1abc");
  expect(a["trustabl.identity.snapshot_minted_at"]).toBe(1764374400);
  expect(a["trustabl.identity.snapshot_hash"]).toBe(H);
  expect(a["trustabl.identity.binding_kind"]).toBe("okta_user");
  expect(a["trustabl.identity.child_within_parent"]).toBe(false);
  expect(a["trustabl.identity.debt_code"]).toBe("IDENTITY_NEQ_RUNTIME");
  expect(a["trustabl.identity.ans_binding"]).toBe(true);
  expect(a["trustabl.identity.mismatch"]).toBe(true);
  expect(a["gen_ai.agent.id"]).toBe("agent-7");
});

it("test_estate_admission_labels", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "admit", (span) =>
    markAdmission(span, {
      verdict: "deny",
      expansionReason: "joint_capability_crm_to_email",
      certId: "cert_01",
      certPolicyHash: H,
      sessionBand: "elevated",
      obligationsPending: 0,
      dspmGraphEpoch: 1764374400,
      dspmResidualVerdict: "abstain",
      probePattern: "ceiling_probe",
      payloadType: "predicate-result",
      agentId: "agent-7",
    }),
  );
  const a = finished(exporter).attributes;
  expect(a["trustabl.admit.verdict"]).toBe("deny");
  expect(a["trustabl.admit.expansion_reason"]).toBe("joint_capability_crm_to_email");
  expect(a["trustabl.cert.id"]).toBe("cert_01");
  expect(a["trustabl.cert.policy_hash"]).toBe(H);
  expect(a["trustabl.session.band"]).toBe("elevated");
  expect(a["trustabl.session.obligations_pending"]).toBe(0);
  expect(a["trustabl.dspm.graph_epoch"]).toBe(1764374400);
  expect(a["trustabl.dspm.residual_verdict"]).toBe("abstain");
  expect(a["trustabl.probe.pattern"]).toBe("ceiling_probe");
  expect(a["trustabl.payload.type"]).toBe("predicate-result");
  expect(a["gen_ai.agent.id"]).toBe("agent-7");
});

it("test_estate_bound_estate_and_edge_labels", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "estate", (span) => {
    markBoundEstate(span, { bindId: "bnd_01", policyHash: H, certStatus: "no", budgetBand: "warn80" });
    markEdge(span, { edgeType: "refused", expansionReason: "joint_capability_crm_to_email" });
  });
  const a = finished(exporter).attributes;
  expect(a["trustabl.bind.id"]).toBe("bnd_01");
  expect(a["trustabl.bind.policy_hash"]).toBe(H);
  expect(a["trustabl.bind.cert_status"]).toBe("no");
  expect(a["trustabl.bind.budget_band"]).toBe("warn80");
  expect(a["trustabl.edge.type"]).toBe("refused");
  expect(a["trustabl.edge.expansion_reason"]).toBe("joint_capability_crm_to_email");
});

it("test_estate_collaboration_labels_use_the_renamed_contract_key", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "packet", (span) =>
    markCollaboration(span, {
      collabContractId: "cc_01",
      parentContractId: "cc_00",
      messageType: "WorkPacket",
      dataClass: "insight",
      visibilityScope: "proposer_full",
      taskId: "tsk_01",
      goalId: "goal_01",
      subagent: true,
      assessmentId: "asm_01",
      agentId: "agent-7",
    }),
  );
  const a = finished(exporter).attributes;
  expect(a["trustabl.collab.contract_id"]).toBe("cc_01");
  expect(a["trustabl.contract_id"]).toBeUndefined();
  expect(a["trustabl.collab.parent_contract_id"]).toBe("cc_00");
  expect(a["trustabl.message_type"]).toBe("WorkPacket");
  expect(a["trustabl.data_class"]).toBe("insight");
  expect(a["trustabl.visibility_scope"]).toBe("proposer_full");
  expect(a["trustabl.task_id"]).toBe("tsk_01");
  expect(a["trustabl.goal_id"]).toBe("goal_01");
  expect(a["trustabl.subagent"]).toBe(true);
  expect(a["trustabl.assessment_id"]).toBe("asm_01");
  expect(a["gen_ai.agent.id"]).toBe("agent-7");
});

it("test_estate_intent_labels_use_the_renamed_rule_key", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "decide", (span) =>
    markIntent(span, {
      ruleId: "r-017",
      ruleSource: "observed",
      taskProfile: "repo-work@2",
      enforcementStrength: 0,
      extractorVersion: "config-parser 0.3.1",
      agentId: "agent-7",
    }),
  );
  const a = finished(exporter).attributes;
  expect(a["trustabl.intent.rule_id"]).toBe("r-017");
  expect(a["trustabl.rule.id"]).toBeUndefined();
  expect(a["trustabl.constraint.id"]).toBeUndefined();
  expect(a["trustabl.intent.rule_source"]).toBe("observed");
  expect(a["trustabl.task_profile"]).toBe("repo-work@2");
  expect(a["trustabl.enforcement.strength"]).toBe(0);
  expect(a["trustabl.extractor.version"]).toBe("config-parser 0.3.1");
  expect(a["trustabl.contract_hash"]).toBeUndefined();
});

it("test_estate_omits_what_was_not_given", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "x", (span) => markIdentity(span, { debtCode: "CEILING_UNKNOWN" }));
  expect(Object.keys(finished(exporter).attributes)).toEqual(["trustabl.identity.debt_code"]);
});

const CASES: Array<[string, (span: Bad) => void]> = [
  ["identity empty", (s) => markIdentity(s, {})],
  ["identity hash", (s) => markIdentity(s, { snapshotHash: "xyz" })],
  ["identity kind", (s) => markIdentity(s, { bindingKind: "ldap" as Bad })],
  ["identity debt", (s) => markIdentity(s, { debtCode: "STALE" as Bad })],
  ["identity child", (s) => markIdentity(s, { childWithinParent: "yes" as Bad })],
  ["identity ans false", (s) => markIdentity(s, { ansBinding: false as Bad })],
  ["identity mismatch false", (s) => markIdentity(s, { mismatch: false as Bad })],
  ["identity minted negative", (s) => markIdentity(s, { snapshotMintedAt: -1 })],
  ["identity minted fraction", (s) => markIdentity(s, { snapshotMintedAt: 1.5 })],
  ["identity delegator empty", (s) => markIdentity(s, { delegatorId: "" })],
  ["admission empty", (s) => markAdmission(s, {})],
  ["admission verdict", (s) => markAdmission(s, { verdict: "maybe" as Bad })],
  ["admission band", (s) => markAdmission(s, { sessionBand: "high" as Bad })],
  ["admission pending negative", (s) => markAdmission(s, { obligationsPending: -1 })],
  ["admission pending fraction", (s) => markAdmission(s, { obligationsPending: 2.5 })],
  ["admission probe", (s) => markAdmission(s, { probePattern: "x" as Bad })],
  ["admission payload", (s) => markAdmission(s, { payloadType: "predicate_result" as Bad })],
  ["admission residual", (s) => markAdmission(s, { dspmResidualVerdict: "allow" as Bad })],
  ["admission cert hash", (s) => markAdmission(s, { certPolicyHash: "abc" })],
  ["admission reason", (s) => markAdmission(s, { expansionReason: "a b" })],
  ["estate empty id", (s) => markBoundEstate(s, { bindId: "" })],
  ["estate missing id", (s) => markBoundEstate(s, {} as Bad)],
  ["estate status", (s) => markBoundEstate(s, { bindId: "b", certStatus: "maybe" as Bad })],
  ["estate band", (s) => markBoundEstate(s, { bindId: "b", budgetBand: "warn" as Bad })],
  ["edge type", (s) => markEdge(s, { edgeType: "link" as Bad })],
  ["edge missing type", (s) => markEdge(s, {} as Bad)],
  ["collab empty", (s) => markCollaboration(s, {})],
  ["collab subagent false", (s) => markCollaboration(s, { subagent: false as Bad })],
  ["collab message type", (s) => markCollaboration(s, { messageType: "Work Packet" })],
  ["collab contract empty", (s) => markCollaboration(s, { collabContractId: "" })],
  ["intent empty", (s) => markIntent(s, {})],
  ["intent source", (s) => markIntent(s, { ruleSource: "guess" as Bad })],
  ["intent strength", (s) => markIntent(s, { enforcementStrength: -1 })],
  ["intent profile", (s) => markIntent(s, { taskProfile: "a b" })],
  ["intent extractor spaces", (s) => markIntent(s, { extractorVersion: "a b c" })],
  ["intent extractor secret", (s) => markIntent(s, { extractorVersion: SECRET })],
];

for (const [name, call] of CASES) {
  it(`test_estate_bad_input_is_rejected_and_writes_nothing: ${name}`, () => {
    const { tracer, exporter } = tracing();
    withSpan(tracer, "x", (span) => expect(() => call(span)).toThrow(RangeError));
    expect(Object.keys(finished(exporter).attributes)).toEqual([]);
  });
}

it("test_estate_a_valid_label_is_not_written_when_another_is_invalid", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "x", (span) =>
    expect(() =>
      markAdmission(span, { verdict: "deny", sessionBand: "high" as Bad, agentId: "agent-7" }),
    ).toThrow(RangeError),
  );
  expect(Object.keys(finished(exporter).attributes)).toEqual([]);
});

it("test_estate_helpers_no_op_without_a_recording_span", () => {
  const dead = trace.wrapSpanContext(INVALID_SPAN_CONTEXT);
  for (const s of [undefined, dead]) {
    markIdentity(s, { debtCode: "nope" as Bad, agentId: SECRET });
    markAdmission(s, { verdict: "nope" as Bad });
    markBoundEstate(s, { bindId: "" });
    markEdge(s, { edgeType: "nope" as Bad });
    markCollaboration(s, { subagent: false as Bad });
    markIntent(s, { ruleSource: "nope" as Bad });
  }
});

it("test_estate_no_content_reaches_a_span", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "x", (span) => {
    expect(() => markIdentity(span, { delegatorId: SECRET })).toThrow(RangeError);
    expect(() => markAdmission(span, { expansionReason: SECRET })).toThrow(RangeError);
    expect(() => markBoundEstate(span, { bindId: SECRET })).toThrow(RangeError);
    expect(() => markCollaboration(span, { dataClass: SECRET })).toThrow(RangeError);
    expect(() => markIntent(span, { extractorVersion: SECRET })).toThrow(RangeError);
    expect(() => markIntent(span, { taskProfile: SECRET })).toThrow(RangeError);
  });
  expect(JSON.stringify(finished(exporter).attributes)).not.toContain(SECRET);
});

it("test_estate_no_helper_writes_a_key_the_spec_reserves_for_another_producer", () => {
  const m = JSON.parse(readFileSync(MANIFEST, "utf8"));
  const reserved = Object.keys(m.not_emitted_here).filter((n) => n !== "$comment");
  const defined = new Set<unknown>(Object.values(keys).filter((v) => typeof v === "string"));
  for (const name of reserved) {
    expect(m.attributes).not.toContain(name);
    expect(defined.has(name)).toBe(false);
  }
  expect(m.attributes).not.toContain("trustabl.contract.hash");
});

it("test_estate_enums_match_the_manifest", () => {
  const m = JSON.parse(readFileSync(MANIFEST, "utf8")).enums;
  const eq = (a: string[], b: ReadonlySet<string>) => expect(new Set(a)).toEqual(new Set(b));
  eq(m.identity_binding_kind, keys.IDENTITY_BINDING_KINDS);
  eq(m.identity_debt_code, keys.IDENTITY_DEBT_CODES);
  eq(m.admit_verdict, keys.ADMIT_VERDICTS);
  eq(m.session_band, keys.SESSION_BANDS);
  eq(m.dspm_residual_verdict, keys.DSPM_RESIDUAL_VERDICTS);
  eq(m.probe_pattern, keys.PROBE_PATTERNS);
  eq(m.payload_type, keys.PAYLOAD_TYPES);
  eq(m.bind_cert_status, keys.BIND_CERT_STATUSES);
  eq(m.bind_budget_band, keys.BIND_BUDGET_BANDS);
  eq(m.edge_type, keys.EDGE_TYPES);
  eq(m.rule_source, keys.RULE_SOURCES);
});

it("test_estate_feature_groups_in_the_manifest_match_the_keys_module", () => {
  const m = JSON.parse(readFileSync(MANIFEST, "utf8"));
  const defined = new Set<unknown>(Object.values(keys).filter((v) => typeof v === "string"));
  for (const group of ["identity", "admit", "bound_estate", "collaboration", "intent"]) {
    for (const name of m.feature_labels_d[group] as string[]) {
      expect(m.attributes).toContain(name);
      expect(defined.has(name)).toBe(true);
    }
  }
});

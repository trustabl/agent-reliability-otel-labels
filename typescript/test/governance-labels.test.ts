/**
 * Company Policy, Budget, Spending, Catalog and Obligation labels. Mirrors
 * python/tests/test_governance_labels.py.
 */

import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { INVALID_SPAN_CONTEXT, type Span, trace } from "@opentelemetry/api";
import { expect, it } from "vitest";

import {
  keys,
  type ObligationOptions,
  type ObligationPath,
  type ObligationStatus,
  markBudget,
  markCatalogLaunch,
  markCompanyPolicy,
  markObligation,
  markSpend,
} from "../src/index.js";
import { finished, tracing, withSpan } from "./tracing.js";

const MANIFEST = fileURLToPath(new URL("../../spec/keys.json", import.meta.url));
const SECRET = "patient Jane Doe, SSN 123-45-6789";
const H = "ab".repeat(32);

it("test_company_policy_labels", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "policy_check", (span) =>
    markCompanyPolicy(span, {
      version: "v12",
      hash: H,
      ruleId: "data.copy_out_forbidden",
      enforcement: "block",
      stage: "production",
      graceRemainingDays: 0,
      waiverId: "wvr_01",
      securityRule: false,
      agentId: "agent-7",
    }),
  );
  const a = finished(exporter).attributes;
  expect(a["trustabl.company_policy.version"]).toBe("v12");
  expect(a["trustabl.company_policy.hash"]).toBe(H);
  expect(a["trustabl.company_policy.rule_id"]).toBe("data.copy_out_forbidden");
  expect(a["trustabl.company_policy.enforcement"]).toBe("block");
  expect(a["trustabl.company_policy.stage"]).toBe("production");
  expect(a["trustabl.company_policy.grace_remaining_days"]).toBe(0);
  expect(a["trustabl.company_policy.waiver_id"]).toBe("wvr_01");
  expect(a["trustabl.company_policy.security_rule"]).toBe(false);
  expect(a["gen_ai.agent.id"]).toBe("agent-7");
});

it("test_company_policy_omits_what_was_not_given", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "policy_check", (span) => markCompanyPolicy(span, { version: "v12" }));
  expect(Object.keys(finished(exporter).attributes)).toEqual(["trustabl.company_policy.version"]);
});

it("test_budget_labels", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "budget", (span) =>
    markBudget(span, {
      packId: "customer-facing-v3",
      meter: "money",
      remainingPct: 0,
      response: "pause_hitl",
      agentId: "agent-7",
    }),
  );
  const a = finished(exporter).attributes;
  expect(a["trustabl.budget.pack_id"]).toBe("customer-facing-v3");
  expect(a["trustabl.budget.meter"]).toBe("money");
  expect(a["trustabl.budget.remaining_pct"]).toBe(0);
  expect(a["trustabl.budget.response"]).toBe("pause_hitl");
  expect(a["gen_ai.agent.id"]).toBe("agent-7");
});

it("test_spend_labels", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "spend", (span) =>
    markSpend(span, {
      reservationId: "rsv_01",
      functionTag: "airline",
      walletDelta: 0.8,
      hitlRequired: true,
      slushAllocated: 5,
      residualReturned: 0,
    }),
  );
  const a = finished(exporter).attributes;
  expect(a["trustabl.spend.reservation_id"]).toBe("rsv_01");
  expect(a["trustabl.spend.function_tag"]).toBe("airline");
  expect(a["trustabl.spend.wallet_delta"]).toBe(0.8);
  expect(a["trustabl.spend.hitl_required"]).toBe(true);
  expect(a["trustabl.spend.slush_allocated"]).toBe(5);
  expect(a["trustabl.spend.residual_returned"]).toBe(0);
});

it("test_catalog_launch_labels", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "launch", (span) =>
    markCatalogLaunch(span, {
      entryId: "cat_01",
      pinnedVersion: "v7",
      grantType: "role",
      launchResult: "failed",
      breakGlass: false,
      chiefOfStaff: true,
      agentId: "agent-7",
    }),
  );
  const a = finished(exporter).attributes;
  expect(a["trustabl.catalog.entry_id"]).toBe("cat_01");
  expect(a["trustabl.catalog.pinned_version"]).toBe("v7");
  expect(a["trustabl.catalog.grant_type"]).toBe("role");
  expect(a["trustabl.catalog.launch_result"]).toBe("failed");
  expect(a["trustabl.catalog.break_glass"]).toBe(false);
  expect(a["trustabl.catalog.chief_of_staff"]).toBe(true);
});

it("test_obligation_labels", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "obligation", (span) =>
    markObligation(span, {
      obligationId: "obl_01",
      status: "fulfilled",
      trigger: "otel_rule",
      blocking: false,
      evidenceHash: H,
      agentId: "agent-7",
    }),
  );
  const a = finished(exporter).attributes;
  expect(a["trustabl.obligation.id"]).toBe("obl_01");
  expect(a["trustabl.obligation.status"]).toBe("fulfilled");
  expect(a["trustabl.obligation.trigger"]).toBe("otel_rule");
  expect(a["trustabl.obligation.blocking"]).toBe(false);
  expect(a["trustabl.obligation.evidence_hash"]).toBe(H);
  expect(Object.hasOwn(a, "trustabl.obligation.protection")).toBe(false);
  expect(Object.hasOwn(a, "trustabl.obligation.path")).toBe(false);
});

it("test_obligation_protection_and_path_labels", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "execute_tool upload", (span) =>
    markObligation(span, {
      obligationId: "obl_scan_01",
      status: "pending",
      protection: "scan",
      path: "substitute",
    }),
  );
  const a = finished(exporter).attributes;
  expect(a["trustabl.obligation.protection"]).toBe("scan");
  expect(a["trustabl.obligation.path"]).toBe("substitute");
  expect(a["trustabl.obligation.status"]).toBe("pending");
});

it("test_evidence_hash_needs_a_fulfilled_obligation", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "obligation", (span) => {
    expect(() =>
      markObligation(span, { obligationId: "obl_01", status: "pending", evidenceHash: H }),
    ).toThrow(RangeError);
  });
  expect(Object.keys(finished(exporter).attributes)).toEqual([]);
});

// biome-ignore lint/suspicious/noExplicitAny: deliberately wrong input from a JavaScript caller
type Bad = any;

const CASES: [string, (s: Bad) => void][] = [
  ["hash short", (s) => markCompanyPolicy(s, { hash: "abc" })],
  ["hash upper", (s) => markCompanyPolicy(s, { hash: H.toUpperCase() })],
  ["enforcement", (s) => markCompanyPolicy(s, { enforcement: "hard" as Bad })],
  ["stage", (s) => markCompanyPolicy(s, { stage: "prod" as Bad })],
  ["grace negative", (s) => markCompanyPolicy(s, { graceRemainingDays: -1 })],
  ["grace fractional", (s) => markCompanyPolicy(s, { graceRemainingDays: 2.5 })],
  ["security_rule string", (s) => markCompanyPolicy(s, { securityRule: "true" as Bad })],
  ["rule_id content", (s) => markCompanyPolicy(s, { ruleId: SECRET })],
  ["version long", (s) => markCompanyPolicy(s, { version: "v".repeat(65) })],
  ["agent id empty", (s) => markCompanyPolicy(s, { version: "v1", agentId: "" })],
  ["policy empty", (s) => markCompanyPolicy(s, {})],
  ["meter", (s) => markBudget(s, { meter: "cpu" as Bad })],
  ["response", (s) => markBudget(s, { response: "kill" as Bad })],
  ["pct negative", (s) => markBudget(s, { remainingPct: -1 })],
  ["pct over", (s) => markBudget(s, { remainingPct: 101 })],
  ["pct nan", (s) => markBudget(s, { remainingPct: Number.NaN })],
  ["pct string", (s) => markBudget(s, { remainingPct: "18" as Bad })],
  ["budget empty", (s) => markBudget(s, {})],
  ["delta inf", (s) => markSpend(s, { walletDelta: Number.POSITIVE_INFINITY })],
  ["slush negative", (s) => markSpend(s, { slushAllocated: -5 })],
  ["residual string", (s) => markSpend(s, { residualReturned: "0.2" as Bad })],
  ["hitl number", (s) => markSpend(s, { hitlRequired: 1 as Bad })],
  ["tag content", (s) => markSpend(s, { functionTag: SECRET })],
  ["spend empty", (s) => markSpend(s, {})],
  ["grant", (s) => markCatalogLaunch(s, { entryId: "c", grantType: "everyone" as Bad })],
  ["launch result", (s) => markCatalogLaunch(s, { entryId: "c", launchResult: "ok" as Bad })],
  ["break glass", (s) => markCatalogLaunch(s, { entryId: "c", breakGlass: "yes" as Bad })],
  ["entry empty", (s) => markCatalogLaunch(s, { entryId: "" })],
  ["status", (s) => markObligation(s, { obligationId: "o", status: "open" as Bad })],
  ["trigger", (s) => markObligation(s, { obligationId: "o", status: "pending", trigger: "x" as Bad })],
  ["blocking", (s) => markObligation(s, { obligationId: "o", status: "pending", blocking: 1 as Bad })],
  ["obligation id", (s) => markObligation(s, { obligationId: SECRET, status: "pending" })],
  ["bad evidence", (s) => markObligation(s, { obligationId: "o", status: "fulfilled", evidenceHash: "x" })],
  ["status list", (s) => markObligation(s, { obligationId: "o", status: ["pending"] as Bad })],
  ["protection", (s) => markObligation(s, { obligationId: "o", status: "pending", protection: "virus" as Bad })],
  ["path", (s) => markObligation(s, { obligationId: "o", status: "pending", path: "detour" as Bad })],
  ["protection list", (s) => markObligation(s, { obligationId: "o", status: "pending", protection: ["scan"] as Bad })],
  ["path object", (s) => markObligation(s, { obligationId: "o", status: "pending", path: { p: "planned" } as Bad })],
  ["protection boolean", (s) => markObligation(s, { obligationId: "o", status: "pending", protection: true as Bad })],
  ["path empty", (s) => markObligation(s, { obligationId: "o", status: "pending", path: "" as Bad })],
  ["protection empty", (s) => markObligation(s, { obligationId: "o", status: "pending", protection: "" as Bad })],
];

/** A recording span that does not expose its attributes, which the API allows. */
function opaqueSpan(): { span: Span; written: Record<string, unknown> } {
  const written: Record<string, unknown> = {};
  const span = {
    isRecording: () => true,
    setAttribute(key: string, value: unknown) {
      written[key] = value;
      return span;
    },
  } as unknown as Span;
  return { span, written };
}

type Call = Omit<ObligationOptions, "obligationId">;

function twoCalls(first: Call, second: Call): Record<string, unknown> {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "execute_tool upload", (span) => {
    markObligation(span, { obligationId: "obl_scan_01", ...first });
    markObligation(span, { obligationId: "obl_scan_01", ...second });
  });
  return finished(exporter).attributes;
}

const PATHS: [ObligationPath, ObligationPath | undefined, ObligationPath][] = [
  ["substitute", "planned", "substitute"],
  ["substitute", "unknown", "substitute"],
  ["substitute", undefined, "substitute"],
  ["unknown", "planned", "unknown"],
  ["planned", "unknown", "unknown"],
  ["planned", "substitute", "substitute"],
];

for (const [first, second, kept] of PATHS) {
  it(`test_a_repeat_obligation_call_keeps_the_riskiest_path: ${first}, ${second}`, () => {
    const a = twoCalls({ status: "pending", path: first }, { status: "pending", path: second });
    expect(a["trustabl.obligation.path"]).toBe(kept);
  });
}

it("test_a_fulfilled_call_after_a_recorded_path_is_written_as_given", () => {
  // Only path is merged: status and evidenceHash are written as given.
  const a = twoCalls(
    { status: "pending", protection: "scan", path: "substitute" },
    { status: "fulfilled", evidenceHash: H },
  );
  expect(a["trustabl.obligation.status"]).toBe("fulfilled");
  expect(a["trustabl.obligation.evidence_hash"]).toBe(H);
  expect(a["trustabl.obligation.path"]).toBe("substitute");
});

const STATUSES: [ObligationStatus, ObligationStatus][] = [
  ["timed_out", "pending"],
  ["pending", "timed_out"],
  ["fulfilled", "pending"],
  ["timed_out", "fulfilled"],
];

for (const [first, second] of STATUSES) {
  it(`test_status_is_last_call_wins_even_with_a_recorded_path: ${first}, ${second}`, () => {
    const a = twoCalls({ status: first, path: "planned" }, { status: second });
    expect(a["trustabl.obligation.status"]).toBe(second);
  });
}

it("test_a_different_obligation_on_the_span_takes_its_own_path", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "execute_tool upload", (span) => {
    markObligation(span, { obligationId: "obl_A", status: "pending", path: "substitute" });
    markObligation(span, { obligationId: "obl_B", status: "pending", path: "planned" });
  });
  const a = finished(exporter).attributes;
  expect(a["trustabl.obligation.id"]).toBe("obl_B");
  expect(a["trustabl.obligation.path"]).toBe("planned");
});

it("test_without_a_recorded_path_a_repeat_obligation_call_is_written_as_given", () => {
  // Lifecycle spans keep the existing behaviour: the last call wins.
  const a = twoCalls(
    { status: "pending" },
    { status: "fulfilled", evidenceHash: H, protection: "scan", path: "planned" },
  );
  expect(a["trustabl.obligation.status"]).toBe("fulfilled");
  expect(a["trustabl.obligation.evidence_hash"]).toBe(H);
  expect(a["trustabl.obligation.path"]).toBe("planned");
});

const WRONG: [unknown, unknown][] = [
  ["obl_scan_01", ["substitute"]],
  ["obl_scan_01", 5],
  ["obl_scan_01", "detour"],
  [1, "substitute"],
  [["obl_scan_01"], "substitute"],
];

for (const [id, path] of WRONG) {
  it(`test_a_recorded_obligation_id_or_path_of_the_wrong_type_is_ignored: ${JSON.stringify([id, path])}`, () => {
    // A recorded path that is not a known string counts as absent, and a
    // recorded id that is not a string is no match: the given path is written.
    const { tracer, exporter } = tracing();
    withSpan(tracer, "execute_tool upload", (span) => {
      span.setAttributes({
        "trustabl.obligation.id": id as Bad,
        "trustabl.obligation.path": path as Bad,
      });
      markObligation(span, { obligationId: "obl_scan_01", status: "pending", path: "planned" });
    });
    expect(finished(exporter).attributes["trustabl.obligation.path"]).toBe("planned");
  });
}

it("test_an_explicit_null_protection_or_path_is_not_written", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "execute_tool upload", (span) =>
    markObligation(span, {
      obligationId: "obl_scan_01",
      status: "pending",
      protection: null as Bad,
      path: null as Bad,
    }),
  );
  const a = finished(exporter).attributes;
  expect(Object.hasOwn(a, "trustabl.obligation.protection")).toBe(false);
  expect(Object.hasOwn(a, "trustabl.obligation.path")).toBe(false);
});

it("test_an_unreadable_span_takes_each_obligation_call_as_given", () => {
  // A limit, not a goal: with nothing to merge with, a later call overwrites.
  const { span, written } = opaqueSpan();
  markObligation(span, { obligationId: "obl_scan_01", status: "pending", path: "substitute" });
  markObligation(span, { obligationId: "obl_scan_01", status: "fulfilled", path: "planned" });
  expect(written["trustabl.obligation.status"]).toBe("fulfilled");
  expect(written["trustabl.obligation.path"]).toBe("planned");
});

it("test_obligation_path_is_a_no_op_on_a_non_recording_span_even_with_bad_input", () => {
  const written: unknown[] = [];
  const spy = trace.wrapSpanContext(INVALID_SPAN_CONTEXT);
  spy.setAttribute = (key, value) => {
    written.push([key, value]);
    return spy;
  };
  spy.setAttributes = (values) => {
    written.push(values);
    return spy;
  };
  markObligation(spy, {
    obligationId: "obl_scan_01",
    status: "pending",
    protection: ["scan"] as Bad,
    path: "detour" as Bad,
  });
  expect(written).toEqual([]);
});

for (const [name, call] of CASES) {
  it(`test_bad_input_is_rejected_and_writes_nothing: ${name}`, () => {
    const { tracer, exporter } = tracing();
    withSpan(tracer, "x", (span) => {
      expect(() => call(span)).toThrow(RangeError);
    });
    expect(Object.keys(finished(exporter).attributes)).toEqual([]);
  });
}

it("test_helpers_no_op_without_a_recording_span", () => {
  const dead = trace.wrapSpanContext(INVALID_SPAN_CONTEXT);
  for (const s of [undefined, dead]) {
    markCompanyPolicy(s, { version: "v12", agentId: SECRET });
    markBudget(s, { packId: "p1", agentId: SECRET });
    markSpend(s, { reservationId: "rsv_01", agentId: SECRET });
    markCatalogLaunch(s, { entryId: "cat_01", agentId: SECRET });
    markObligation(s, { obligationId: "obl_01", status: "pending", agentId: SECRET });
  }
});

it("test_bad_input_is_not_raised_when_tracing_is_off", () => {
  for (const s of [undefined, trace.wrapSpanContext(INVALID_SPAN_CONTEXT)]) {
    markCompanyPolicy(s, { version: "v12", hash: "abc", enforcement: "hard" as Bad });
    markBudget(s, { remainingPct: 500 });
    markSpend(s, { walletDelta: Number.NaN });
    markCatalogLaunch(s, { entryId: "", launchResult: "ok" as Bad });
    markObligation(s, { obligationId: SECRET, status: "open" as Bad });
  }
});

it("test_no_content_reaches_a_span", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "x", (span) => {
    expect(() => markCompanyPolicy(span, { ruleId: SECRET })).toThrow(RangeError);
    expect(() => markSpend(span, { functionTag: SECRET })).toThrow(RangeError);
    expect(() => markCatalogLaunch(span, { entryId: SECRET })).toThrow(RangeError);
    expect(() => markObligation(span, { obligationId: SECRET, status: "pending" })).toThrow(
      RangeError,
    );
  });
  expect(JSON.stringify(finished(exporter).attributes)).not.toContain(SECRET);
});

it("test_governance_enums_match_the_manifest", () => {
  const m = JSON.parse(readFileSync(MANIFEST, "utf8")).enums;
  const eq = (a: string[], b: ReadonlySet<string>) => expect(new Set(a)).toEqual(new Set(b));
  eq(m.company_policy_enforcement, keys.COMPANY_POLICY_ENFORCEMENTS);
  eq(m.company_policy_stage, keys.COMPANY_POLICY_STAGES);
  eq(m.budget_meter, keys.BUDGET_METERS);
  eq(m.budget_response, keys.BUDGET_RESPONSES);
  eq(m.catalog_grant_type, keys.CATALOG_GRANT_TYPES);
  eq(m.catalog_launch_result, keys.CATALOG_LAUNCH_RESULTS);
  eq(m.obligation_status, keys.OBLIGATION_STATUSES);
  eq(m.obligation_trigger, keys.OBLIGATION_TRIGGERS);
  eq(m.obligation_protection, keys.OBLIGATION_PROTECTIONS);
  eq(m.obligation_path, keys.OBLIGATION_PATHS);
});

it("test_feature_groups_in_the_manifest_match_the_keys_module", () => {
  const m = JSON.parse(readFileSync(MANIFEST, "utf8"));
  const defined = new Set<unknown>(Object.values(keys).filter((v) => typeof v === "string"));
  for (const group of ["company_policy", "budget", "spend", "catalog", "obligation"]) {
    for (const name of m.feature_labels_b[group] as string[]) {
      expect(m.attributes).toContain(name);
      expect(defined.has(name)).toBe(true);
    }
  }
});

it("test_the_obligation_path_group_is_in_the_manifest_and_the_keys_module", () => {
  const m = JSON.parse(readFileSync(MANIFEST, "utf8"));
  const group = new Set<string>(m.obligation_path.attributes);
  expect(group).toEqual(new Set(["trustabl.obligation.protection", "trustabl.obligation.path"]));
  const defined = new Set<unknown>(Object.values(keys).filter((v) => typeof v === "string"));
  for (const name of group) {
    expect(m.attributes).toContain(name);
    expect(defined.has(name)).toBe(true);
  }
});

/**
 * Agent handoff: in what form did an agent take in context handed over by
 * another agent, and was it checked on the receiving side before use?
 * Mirrors python/tests/test_agent_handoff.py.
 *
 * arXiv 2611.34278 ("Latent-in-the-Middle"): a target model follows injected
 * instructions far more often when its context arrives as another model's
 * translated KV cache than as text. Its mitigation is a guard on the
 * receiving side.
 */

import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { INVALID_SPAN_CONTEXT, type Span, trace } from "@opentelemetry/api";
import { expect, it } from "vitest";

import { type AgentHandoff, type AgentHandoffMapper, keys, markAgentHandoff } from "../src/index.js";
import { tracing, withSpan } from "./tracing.js";

const MANIFEST = fileURLToPath(new URL("../../spec/keys.json", import.meta.url));
const MEDIUM = "trustabl.agent_handoff.medium";
const MAPPER = "trustabl.agent_handoff.mapper";
const GUARD = "trustabl.agent_handoff.target_guard";
const UNGUARDED = { medium: "kv_cache", mapper: "none", targetGuard: "none" } as const;
const GUARDED_PROJECTION = { medium: "hidden_state", mapper: "pinned", targetGuard: "applied" } as const;

/** Every valid call: text, and each non-text medium with each mapper and guard. */
const VALID_CALLS: AgentHandoff[] = [{ medium: "text" }];
for (const medium of ["kv_cache", "hidden_state", "other"] as const) {
  for (const mapper of ["none", "pinned", "unpinned"] as const) {
    for (const targetGuard of ["applied", "none"] as const) VALID_CALLS.push({ medium, mapper, targetGuard });
  }
}

type Labels = [unknown, unknown, unknown];

/** The three labels on the last finished span; undefined where absent. */
function handoff(exporter: ReturnType<typeof tracing>["exporter"]): Labels {
  const a = exporter.getFinishedSpans().at(-1)!.attributes;
  return [a[MEDIUM], a[MAPPER], a[GUARD]];
}

/** Mark each call in order on one fresh span; return its three labels. */
function after(...calls: AgentHandoff[]): Labels {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "invoke_agent researcher", (span) => {
    for (const call of calls) markAgentHandoff(span, call);
  });
  return handoff(exporter);
}

function rejected(match: string, call: unknown): void {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "invoke_agent researcher", (span) => {
    expect(() => markAgentHandoff(span, call as AgentHandoff)).toThrow(RangeError);
    expect(() => markAgentHandoff(span, call as AgentHandoff)).toThrow(match);
  });
  expect(handoff(exporter)).toEqual([undefined, undefined, undefined]);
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

it("test_writes_all_three_agent_handoff_labels", () => {
  expect(after({ ...UNGUARDED, targetGuard: "applied" })).toEqual(["kv_cache", "none", "applied"]);
});

it("test_text_writes_only_the_medium", () => {
  expect(after({ medium: "text" })).toEqual(["text", undefined, undefined]);
});

it.each([
  ["medium", "medium", "latent"],
  ["medium", "medium", "KV_CACHE"],
  ["mapper", "mapper", "not_applicable"],
  ["targetGuard", "target_guard", "absent"],
])("test_rejects_an_invalid_agent_handoff_value %s", (field, label, value) => {
  rejected(`agent handoff ${label}`, { ...UNGUARDED, [field]: value });
});

it.each([
  ["medium", "medium", ["kv_cache"]],
  ["medium", "medium", undefined],
  ["mapper", "mapper", {}],
  ["targetGuard", "target_guard", true],
])("test_rejects_a_non_string_agent_handoff_value %s", (field, label, value) => {
  rejected(`agent handoff ${label}`, { ...UNGUARDED, [field]: value });
});

it.each([
  [{ mapper: "none" }],
  [{ targetGuard: "applied" }],
  [{ mapper: "pinned", targetGuard: "none" }],
])("test_rejects_text_with_a_mapper_or_target_guard %o", (extra) => {
  rejected("takes no mapper or target_guard", { medium: "text", ...extra });
});

it.each([
  [{ mapper: "none" }],
  [{ targetGuard: "none" }],
  [{}],
  [{ mapper: "none", target_guard: "none" }], // the Python spelling: targetGuard is still missing
])("test_rejects_a_non_text_medium_without_mapper_or_target_guard %o", (given) => {
  rejected("needs both mapper and target_guard", { medium: "hidden_state", ...given });
});

it("test_a_non_text_call_after_text_replaces_it", () => {
  const later = { medium: "hidden_state", mapper: "unpinned", targetGuard: "none" } as const;
  expect(after({ medium: "text" }, later)).toEqual(["hidden_state", "unpinned", "none"]);
});

it("test_a_text_call_after_a_non_text_one_writes_nothing", () => {
  expect(after(UNGUARDED, { medium: "text" })).toEqual(["kv_cache", "none", "none"]);
});

it("test_the_same_medium_twice_stays", () => {
  const guarded = { ...UNGUARDED, targetGuard: "applied" } as const;
  expect(after(guarded, guarded)).toEqual(["kv_cache", "none", "applied"]);
});

it("test_differing_non_text_media_become_other", () => {
  const first = { ...UNGUARDED, targetGuard: "applied" } as const;
  expect(after(first, GUARDED_PROJECTION)).toEqual(["other", "pinned", "applied"]);
});

it.each([
  ["none", "pinned", "pinned"],
  ["pinned", "unpinned", "unpinned"],
  ["unpinned", "none", "unpinned"],
] as const)("test_the_mapper_keeps_the_riskiest %s then %s", (first, second, kept) => {
  const call = (mapper: AgentHandoffMapper): AgentHandoff => ({ medium: "hidden_state", mapper, targetGuard: "applied" });
  expect(after(call(first), call(second))).toEqual(["hidden_state", kept, "applied"]);
});

it.each([
  ["none", "applied"],
  ["applied", "none"],
] as const)("test_a_none_target_guard_sticks %s then %s", (first, second) => {
  expect(after({ ...UNGUARDED, targetGuard: first }, { ...UNGUARDED, targetGuard: second })).toEqual([
    "kv_cache",
    "none",
    "none",
  ]);
});

/**
 * D7's model of two calls on one span: text is the identity; otherwise equal
 * media stay and differing ones become other, the riskier mapper wins and a
 * none guard sticks.
 */
function merged(a: AgentHandoff, b: AgentHandoff): Labels {
  if (a.medium === "text") return [b.medium, b.mapper, b.targetGuard];
  if (b.medium === "text") return [a.medium, a.mapper, a.targetGuard];
  const risk = ["none", "pinned", "unpinned"];
  return [
    a.medium === b.medium ? a.medium : "other",
    risk.indexOf(a.mapper!) >= risk.indexOf(b.mapper!) ? a.mapper : b.mapper,
    a.targetGuard === "none" || b.targetGuard === "none" ? "none" : "applied",
  ];
}

it("test_agent_handoff_merge_does_not_depend_on_call_order", () => {
  for (const a of VALID_CALLS) {
    for (const b of VALID_CALLS) {
      const want = merged(a, b);
      expect(after(a, b), `${JSON.stringify(a)} then ${JSON.stringify(b)}`).toEqual(want);
      expect(after(b, a), `${JSON.stringify(b)} then ${JSON.stringify(a)}`).toEqual(want);
    }
  }
  // Fan-in: a guarded handoff between two others never clears the unguarded one.
  const [u, p, t] = [UNGUARDED, GUARDED_PROJECTION, { medium: "text" } as const];
  for (const order of [
    [u, p, t], [u, t, p], [p, u, t], [p, t, u], [t, u, p], [t, p, u],
  ] as AgentHandoff[][]) {
    expect(after(...order), JSON.stringify(order)).toEqual(["other", "pinned", "none"]);
  }
});

it.each([
  [{ [MEDIUM]: ["kv_cache"], [MAPPER]: ["unpinned"], [GUARD]: ["none"] }],
  [{ [MEDIUM]: "kv_cache", [MAPPER]: ["unpinned"], [GUARD]: ["none"] }],
  [{ [MEDIUM]: "latent", [MAPPER]: "unpinned", [GUARD]: "none" }],
])("test_a_wrong_type_earlier_agent_handoff_value_is_ignored %o", (earlier) => {
  // A recorded value that is not one of its strings (a list, or an unknown
  // string such as "latent") counts as absent, key by key.
  const { tracer, exporter } = tracing();
  withSpan(tracer, "invoke_agent researcher", (span) => {
    span.setAttributes(earlier);
    markAgentHandoff(span, { medium: "kv_cache", mapper: "pinned", targetGuard: "applied" });
  });
  expect(handoff(exporter)).toEqual(["kv_cache", "pinned", "applied"]);
});

it("test_an_unreadable_span_takes_each_agent_handoff_call_as_given", () => {
  // A limit, not a goal: with nothing to merge with, the last non-text call
  // wins. A text call writes nothing there: it never lowers a medium, even one
  // it cannot see. Real SDK spans are readable.
  const { span, written } = opaqueSpan();
  markAgentHandoff(span, { medium: "text" });
  expect(written).toEqual({});
  markAgentHandoff(span, UNGUARDED);
  markAgentHandoff(span, GUARDED_PROJECTION);
  markAgentHandoff(span, { medium: "text" });
  expect(written).toEqual({ [MEDIUM]: "hidden_state", [MAPPER]: "pinned", [GUARD]: "applied" });
});

it("test_no_active_span_is_a_silent_no_op_for_agent_handoff", () => {
  markAgentHandoff(undefined, UNGUARDED);
});

it("test_agent_handoff_is_a_no_op_on_a_non_recording_span_even_with_bad_input", () => {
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
  markAgentHandoff(span, { medium: "latent", mapper: ["x"] } as never);
  expect(written).toEqual([]);
});

it("test_agent_handoff_group_in_the_manifest_matches_the_keys_module", () => {
  const m = JSON.parse(readFileSync(MANIFEST, "utf8"));
  const group = m.agent_handoff.attributes as string[];
  expect(group).toEqual([keys.AGENT_HANDOFF_MEDIUM, keys.AGENT_HANDOFF_MAPPER, keys.AGENT_HANDOFF_TARGET_GUARD]);
  for (const name of group) expect(m.attributes).toContain(name);
  const defined = Object.entries(keys)
    .filter(([k, v]) => k.startsWith("AGENT_HANDOFF_") && typeof v === "string")
    .map(([, v]) => v);
  expect(new Set(defined)).toEqual(new Set(group));
});

/**
 * Every language binding must emit the same key names.
 *
 * spec/keys.json is the shared source of truth the Python, TypeScript and Go
 * implementations each check themselves against. Test titles are the Python
 * test names verbatim, "python" included, so one grep finds both.
 */

import { existsSync, readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { expect, it } from "vitest";

import { keys } from "../src/index.js";

const MANIFEST = fileURLToPath(new URL("../../spec/keys.json", import.meta.url));

function manifest() {
  return JSON.parse(readFileSync(MANIFEST, "utf8"));
}

function definedStrings(): Set<string> {
  return new Set((Object.values(keys) as unknown[]).filter((v): v is string => typeof v === "string"));
}

it("test_manifest_exists", () => {
  expect(existsSync(MANIFEST), `missing shared key manifest at ${MANIFEST}`).toBe(true);
});

it("test_every_manifest_attribute_is_defined_in_python", () => {
  const defined = definedStrings();
  const missing = (manifest().attributes as string[]).filter((a) => !defined.has(a));
  expect(missing, "TypeScript is missing manifest keys").toEqual([]);
});

it("test_python_defines_no_attribute_the_manifest_does_not_name", () => {
  // Inventing a key in one binding is how the ports diverge. A new key is a
  // spec revision first, then a manifest entry, then code.
  const m = manifest();
  const declared = new Set<string>([
    ...m.attributes,
    ...m.event_attributes,
    ...Object.values(m.events as Record<string, string>),
  ]);
  const extra = [...definedStrings()].filter((v) => v.startsWith("trustabl.") && !declared.has(v));
  expect(extra, "TypeScript defines keys absent from the manifest").toEqual([]);
});

it("test_enums_match_the_manifest", () => {
  const e = manifest().enums;
  const sorted = (values: Iterable<string>) => [...values].sort();
  expect(sorted(keys.SIDE_EFFECTS)).toEqual(sorted(e.side_effect));
  expect(sorted(keys.ERROR_CLASSES)).toEqual(sorted(e.error_class));
  expect(sorted(keys.EXIT_REASONS)).toEqual(sorted(e.exit_reason));
  expect(sorted(keys.BINDING_TYPES)).toEqual(sorted(e.binding_type));
  expect(sorted(keys.BINDING_SOURCES)).toEqual(sorted(e.binding_source));
  expect(sorted(keys.COT_MODES)).toEqual(sorted(e.cot_mode));
  expect(sorted(keys.CONSTRAINT_DECISIONS)).toEqual(sorted(e.constraint_decision));
  expect(sorted(keys.CONSTRAINT_KINDS)).toEqual(sorted(e.constraint_kind));
  expect(sorted(keys.CONSTRAINT_REASON_CODES)).toEqual(sorted(e.constraint_reason_code));
  expect(sorted(keys.CONSTRAINT_DATA_CLASSES)).toEqual(sorted(e.constraint_data_class));
  expect(sorted(keys.RENDER_SURFACES)).toEqual(sorted(e.render_surface));
  expect(sorted(keys.RENDER_ORIGINS)).toEqual(sorted(e.render_origin));
  expect(sorted(keys.RENDER_MODES)).toEqual(sorted(e.render_mode));
  expect(sorted(keys.RENDER_LINK_SCHEMES)).toEqual(sorted(e.render_link_scheme));
  expect(sorted(keys.RENDER_RENDERER_PRIVILEGES)).toEqual(sorted(e.render_renderer_privilege));
  expect(sorted(keys.TEMPLATE_EVAL_INPUT_ORIGINS)).toEqual(sorted(e.template_eval_input_origin));
  expect(sorted(keys.TEMPLATE_EVAL_RENDERERS)).toEqual(sorted(e.template_eval_renderer));
  expect(sorted(keys.EGRESS_TLS_VERIFIES)).toEqual(sorted(e.egress_tls_verify));
  expect(sorted(keys.EGRESS_TLS_DOWNGRADES)).toEqual(sorted(e.egress_tls_downgrade));
  expect(sorted(keys.TRACE_CONTEXT_HOPS)).toEqual(sorted(e.trace_context_hop));
  expect(sorted(keys.TRACE_CONTEXT_CARRIERS)).toEqual(sorted(e.trace_context_carrier));
  expect(sorted(keys.AGENT_HANDOFF_MEDIUMS)).toEqual(sorted(e.agent_handoff_medium));
  expect(sorted(keys.AGENT_HANDOFF_MAPPERS)).toEqual(sorted(e.agent_handoff_mapper));
  expect(sorted(keys.AGENT_HANDOFF_TARGET_GUARDS)).toEqual(sorted(e.agent_handoff_target_guard));
});

it("test_the_token_key_we_may_fill_is_the_one_the_manifest_names", () => {
  expect(manifest().gen_ai_filled_if_absent.keys).toContain(keys.GEN_AI_REASONING_TOKENS);
});

it("test_the_profile_is_at_1_4", () => {
  expect(manifest().profile_version).toBe("1.4.0");
});

it("test_the_render_event_is_named_in_the_manifest", () => {
  const m = manifest();
  expect(m.events.render).toBe(keys.RENDER_EVENT);
  for (const k of [keys.RENDER_SURFACE, keys.RENDER_ORIGIN, keys.RENDER_MODE, keys.RENDER_LINK_SCHEME, keys.RENDER_RENDERER_PRIVILEGE]) {
    expect(m.event_attributes).toContain(k);
  }
});

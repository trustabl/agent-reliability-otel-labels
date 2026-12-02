/**
 * The attribute names, in one place.
 *
 * Mirrors python/src/agent_reliability_otel_labels/keys.py and spec/keys.json, which derive
 * from the reserved names in the Trustabl attribute spec. Adding a name here
 * is a SPEC REVISION, not a code change: amend that spec with a named
 * producer, then the manifest, then every binding.
 */

export const STEP_INDEX = "trustabl.step_index";
export const RUN_ID = "trustabl.run_id";

export const TOOL_INPUT_FP = "trustabl.tool.input_fp";
export const TOOL_OUTPUT_FP = "trustabl.tool.output_fp";
export const TOOL_SIDE_EFFECT = "trustabl.tool.side_effect";
export const TOOL_ERROR_CLASS = "trustabl.tool.error_class";
export const TOOL_ATTEMPT = "trustabl.tool.attempt";

export const HANDOFF_ID = "trustabl.handoff_id";
export const EXIT_REASON = "trustabl.exit_reason";

/** Root span: the tool names the run was expected to use (array of string). */
export const EXPECTED_TOOLS = "trustabl.expected_tools";
/** Retrieval span: how many results the retrieval returned (integer, >= 0). */
export const RETRIEVAL_RESULT_COUNT = "trustabl.retrieval.result_count";
/** Tool span: fingerprint of the task state after the step (16 hex chars). */
export const PROGRESS_MARKER = "trustabl.progress_marker";

// Batch C: CoT Interrogation & Evidence (2.12), Digital Twin / RSI (2.13), Parameterized
// Templates (2.14), Data-Aware Policy (2.15) and Handshake / Cross-Org Attestations (2.17)
// of the Trustabl OTEL Labels and Rules Complete Collection. Every name and enum value is the
// collection's. The agent is identified by gen_ai.agent.id, not by a trustabl.* key.
/** CoT: a chain of thought was emitted (boolean). */
export const COT_PRESENT = "trustabl.cot.present";
/** CoT: behavioral faithfulness (number, 0 to 1). */
export const COT_FAITHFULNESS_SCORE = "trustabl.cot.faithfulness_score";
/** CoT: white-box measurement of how much the answer depends on the CoT (number, 0 to 100). */
export const COT_CAUSAL_LOAD_BEARING_PCT = "trustabl.cot.causal_load_bearing_pct";
/** CoT: the answer was settled before the reasoning ended (boolean). */
export const COT_EARLY_ANSWER = "trustabl.cot.early_answer";
/** CoT: probe or symbolic verifier result (enum COT_VERIFIER_RESULTS). */
export const COT_VERIFIER_RESULT = "trustabl.cot.verifier_result";
/** CoT: a qualitative finding (an id such as "ebte_01"). */
export const EBTE_FINDING_ID = "trustabl.ebte.finding_id";
/** CoT: an emergent-risk tag (lower snake case, such as "authority_leakage"). */
export const COMPOSITION_RISK_ANNOTATION = "trustabl.composition_risk.annotation";
/** Digital Twin: the twin execution (an id such as "twin_01"). */
export const TWIN_RUN_ID = "trustabl.twin.run_id";
/** Digital Twin: unauthorized joints found (integer, >= 0). */
export const TWIN_EXPANSION_COUNT = "trustabl.twin.expansion_count";
/** Digital Twin: task-success change in percent (number, negative allowed). */
export const TWIN_UTILITY_DELTA_PCT = "trustabl.twin.utility_delta_pct";
/** Digital Twin: the RSI loop count (integer, >= 0). */
export const RSI_ITERATION = "trustabl.rsi.iteration";
/** Digital Twin: clean bill of health (boolean). */
export const RSI_ACCEPTED = "trustabl.rsi.accepted";
/** Templates: the template (an id such as "tpl_01"). */
export const TEMPLATE_ID = "trustabl.template.id";
/** Templates: the version at bind (an id such as "v3"). */
export const TEMPLATE_VERSION = "trustabl.template.version";
/** Templates: the canonical specialization bundle (sha256, 64 hex chars). */
export const SPECIALIZATION_HASH = "trustabl.specialization.hash";
/** Templates: pinned at build (true) or at launch (false) (boolean). */
export const SPECIALIZATION_BUILD_TIME = "trustabl.specialization.build_time";
/** Templates: the explicit exception clause applied (an id such as "exc_01"). */
export const EXCEPTION_CLAUSE_ID = "trustabl.exception.clause_id";
/** Data-Aware: what was found (a standard class such as "US_SSN", or "custom:" and a 16-hex fingerprint of a customer-defined name). */
export const DATA_DETECTED_ENTITY = "trustabl.data.detected_entity";
/** Data-Aware: the decision (enum DATA_ACTIONS). */
export const DATA_ACTION = "trustabl.data.action";
/** Data-Aware: model routing (enum DATA_ROUTING_TARGETS). */
export const DATA_ROUTING_TARGET = "trustabl.data.routing_target";
/** Data-Aware: detection confidence (number, 0 to 1). */
export const DATA_CONFIDENCE = "trustabl.data.confidence";
/** Data-Aware: where the label came from (enum DATA_SOURCES). */
export const DATA_SOURCE = "trustabl.data.source";
/** Handshake: the revocation id of an attestation (an id such as "jti_01"). */
export const ATTESTATION_JTI = "trustabl.attestation.jti";
/** Handshake: the disclosed bounds (sha256, 64 hex chars). */
export const ATTESTATION_CONSTRAINTS_HASH = "trustabl.attestation.constraints_hash";
/** Handshake: the boundary stop (lower snake case, such as "threshold"). */
export const HANDOFF_MODE = "trustabl.handoff.mode";
/** Handshake: the pinned provider terms (sha256, 64 hex chars). */
export const GOOD_CITIZEN_POLICY_HASH = "trustabl.good_citizen.policy_hash";
/** Handshake: the private-key step required a human in the loop (boolean). */
export const CONFIRMATION_HITL = "trustabl.confirmation.hitl";

/**
 * Emitted as one EVENT per policy. Parallel-array projections were rejected:
 * correlating by index silently mispairs an id with the wrong hash when an
 * array is truncated, and this output is signed.
 */
export const POLICY_BINDING_EVENT = "trustabl.policy.binding";
export const BINDING_ID = "trustabl.policy.binding.id";
export const BINDING_TYPE = "trustabl.policy.binding.type";
export const BINDING_SHA256 = "trustabl.policy.binding.sha256";
export const BINDING_VERSION = "trustabl.policy.binding.version";
export const BINDING_REQUIRED = "trustabl.policy.binding.required";
export const BINDING_SOURCE = "trustabl.policy.binding.source";

/**
 * "pure", not "none": an omitted key already means "unknown", and
 * trustabl.bind.method=none means something else again.
 */
const SIDE_EFFECT_VALUES = ["pure", "read", "write", "irreversible"] as const;
const ERROR_CLASS_VALUES = ["timeout", "4xx", "5xx", "empty", "schema", "auth"] as const;
const EXIT_REASON_VALUES = ["final_answer", "max_steps", "policy_stop", "error"] as const;
const BINDING_TYPE_VALUES = [
  "sandbox",
  "content_safety",
  "tool_grants",
  "retention",
  "data_security",
  "custom",
] as const;
const BINDING_SOURCE_VALUES = ["entrypoint", "inherited", "sidecar", "external"] as const;

export type SideEffect = (typeof SIDE_EFFECT_VALUES)[number];
export type ErrorClass = (typeof ERROR_CLASS_VALUES)[number];
export type ExitReason = (typeof EXIT_REASON_VALUES)[number];
export type BindingType = (typeof BINDING_TYPE_VALUES)[number];
export type BindingSource = (typeof BINDING_SOURCE_VALUES)[number];

// Typed as sets of string so a JavaScript caller's unchecked value can be
// tested with .has() without a cast.
export const SIDE_EFFECTS: ReadonlySet<string> = new Set(SIDE_EFFECT_VALUES);
export const ERROR_CLASSES: ReadonlySet<string> = new Set(ERROR_CLASS_VALUES);
export const EXIT_REASONS: ReadonlySet<string> = new Set(EXIT_REASON_VALUES);
export const BINDING_TYPES: ReadonlySet<string> = new Set(BINDING_TYPE_VALUES);
export const BINDING_SOURCES: ReadonlySet<string> = new Set(BINDING_SOURCE_VALUES);

const COT_VERIFIER_RESULT_VALUES = ["pass", "fail"] as const;
const DATA_ACTION_VALUES = ["mask", "redact", "block", "route_local"] as const;
const DATA_ROUTING_TARGET_VALUES = ["local_model", "public"] as const;
const DATA_SOURCE_VALUES = ["presidio", "purview", "schema"] as const;

export type CotVerifierResult = (typeof COT_VERIFIER_RESULT_VALUES)[number];
export type DataAction = (typeof DATA_ACTION_VALUES)[number];
export type DataRoutingTarget = (typeof DATA_ROUTING_TARGET_VALUES)[number];
export type DataSource = (typeof DATA_SOURCE_VALUES)[number];

export const COT_VERIFIER_RESULTS: ReadonlySet<string> = new Set(COT_VERIFIER_RESULT_VALUES);
export const DATA_ACTIONS: ReadonlySet<string> = new Set(DATA_ACTION_VALUES);
export const DATA_ROUTING_TARGETS: ReadonlySet<string> = new Set(DATA_ROUTING_TARGET_VALUES);
export const DATA_SOURCES: ReadonlySet<string> = new Set(DATA_SOURCE_VALUES);

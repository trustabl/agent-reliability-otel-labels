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

// Stop Everywhere. Names from section 2.7 of the Trustabl OTEL Labels and Rules
// Complete Collection unless marked PROPOSED. The stopped agent is identified by
// gen_ai.agent.id, not by a trustabl.* key.
/** Command span: the id of the stop command (an id, never content). */
export const STOP_COMMAND_ID = "trustabl.stop.command_id";
/** Command span: how wide the stop was (enum STOP_SCOPES). */
export const STOP_SCOPE = "trustabl.stop.scope";
/** Per-PEP span: result of the fan-out for that PEP (enum STOP_PEP_STATUSES). */
export const STOP_PEP_STATUS = "trustabl.stop.pep_status";
/** Command span: the stop can be undone (boolean). */
export const STOP_REVERSIBLE = "trustabl.stop.reversible";
/** Which enforcement point acted (enum PEPS). Cross-cutting in the collection. */
export const PEP = "trustabl.pep";
/** PROPOSED. Per-PEP span: why a PEP is pending or failed (enum STOP_PEP_REASONS). */
export const STOP_PEP_REASON = "trustabl.stop.pep_reason";
/**
 * PROPOSED. Seconds, decimal. Per-PEP span: that PEP's time to stop. Command
 * span (no trustabl.pep): the overall time to stop.
 */
export const STOP_DURATION_S = "trustabl.stop.duration_s";
/** PROPOSED. The agent acted after a confirmed stop (boolean true). */
export const STOP_RESIDUAL_ACTIVITY = "trustabl.stop.residual_activity";
/** PROPOSED. The stop was resumed (boolean true). */
export const STOP_RESUMED = "trustabl.stop.resumed";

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

const STOP_SCOPE_VALUES = ["instance", "class", "owner"] as const;
const STOP_PEP_STATUS_VALUES = ["acked", "failed", "pending"] as const;
/**
 * The first six are the collection's. hooks, agt, okta, entra, ad and ans are
 * PROPOSED: the Stop Everywhere brief names those enforcement points and the
 * collection's list does not.
 */
const PEP_VALUES = [
  "openshell", "strands_box", "mxc", "hypershield", "gateway", "opa",
  "hooks", "agt", "okta", "entra", "ad", "ans",
] as const;
/** PROPOSED. */
const STOP_PEP_REASON_VALUES = ["offline", "already_disabled", "error"] as const;

export type StopScope = (typeof STOP_SCOPE_VALUES)[number];
export type StopPepStatus = (typeof STOP_PEP_STATUS_VALUES)[number];
export type Pep = (typeof PEP_VALUES)[number];
export type StopPepReason = (typeof STOP_PEP_REASON_VALUES)[number];

export const STOP_SCOPES: ReadonlySet<string> = new Set(STOP_SCOPE_VALUES);
export const STOP_PEP_STATUSES: ReadonlySet<string> = new Set(STOP_PEP_STATUS_VALUES);
export const PEPS: ReadonlySet<string> = new Set(PEP_VALUES);
export const STOP_PEP_REASONS: ReadonlySet<string> = new Set(STOP_PEP_REASON_VALUES);

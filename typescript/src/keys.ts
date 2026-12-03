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

// Batch A: Graduated Containment, Sandbox Policy Assurance, Contract-Drift Alerts and Fleet
// Watch. Names and values from sections 2.1, 2.4, 2.5 and 2.6 of the Trustabl OTEL Labels and
// Rules Complete Collection. None of them is in the attribute spec yet. The agent is identified
// by gen_ai.agent.id, not by a trustabl.* key. See spec/keys.json, "feature_labels_a".

// Graduated Containment (2.1)
/** Local: are the Level-1 hooks on (HOOK_STATUSES)? */
export const HOOK_STATUS = "trustabl.hook.status";
/** Local / PEP: the agent tried to exceed its policy ceiling (boolean). */
export const POLICY_CEILING_HIT = "trustabl.policy.ceiling_hit";
/** Local: the agent ran outside any sandbox (boolean). */
export const UNSANDBOXED_RUN = "trustabl.unsandboxed_run";
/** Local: the Level-3 local file bridge was used (boolean). */
export const BRIDGE_ACCESS = "trustabl.bridge_access";
/** Local / CP: a constrained agent could not reach a goal it could when only discovered (boolean). */
export const GOAL_BLOCKED = "trustabl.goal_blocked";
/** CP: current ladder position (CONTAINMENT_LEVELS, in ladder order). */
export const CONTAINMENT_LEVEL = "trustabl.containment_level";

// Sandbox Policy Assurance (2.4)
/** CP: outcome of the least-privilege proof (PROOF_RESULTS). */
export const SANDBOX_PROOF_RESULT = "trustabl.sandbox.proof_result";
/** CP: outcome of the prover (PROVER_RESULTS). */
export const SANDBOX_PROVER_RESULT = "trustabl.sandbox.prover_result";
/** PEP: an identity or contract ceiling blocked something (boolean). */
export const SANDBOX_CEILING_HIT = "trustabl.sandbox.ceiling_hit";
/** CP: a narrower policy was offered (boolean). */
export const SANDBOX_TIGHTENER_PROPOSED = "trustabl.sandbox.tightener_proposed";
/** CP: the OpenShell / Strands / MXC schema version (a version token, 64 characters at most). */
export const SANDBOX_SCHEMA_VERSION = "trustabl.sandbox.schema_version";
/** CP / PEP: the Merkle-DAG tip of the compiled policy (64 lowercase hex characters). */
export const SANDBOX_TIP_HASH = "trustabl.sandbox.tip_hash";
/** PEP: the hash of the policy actually loaded (64 lowercase hex characters). */
export const SANDBOX_LOADED_HASH = "trustabl.sandbox.loaded_hash";

// Contract-Drift Alerts (2.5)
/** CP / PEP: the runtime diverged from its contract (boolean). */
export const DRIFT_DETECTED = "trustabl.drift.detected";
/** PEP: where the drift was observed (DRIFT_PEPS). */
export const DRIFT_PEP = "trustabl.drift.pep";
/** CP: goal drift, distinct from contract drift (boolean). */
export const DRIFT_GOAL = "trustabl.drift.goal";
/** CP: an identity ceiling tightened the contract (boolean). */
export const DRIFT_CEILING_NARROWED = "trustabl.drift.ceiling_narrowed";

// Fleet Watch (2.6)
/** CP: the correlated incident (an id). */
export const FLEET_INCIDENT_ID = "trustabl.fleet.incident_id";
/** CP: the highest-ranked root-cause key: "file:<ref>", "host:<ref>" or "class+multi-identity". */
export const FLEET_TOP_CORRELATION = "trustabl.fleet.top_correlation";
/** CP: how many other agents touched the same artifact (integer >= 0). */
export const FLEET_ALSO_EXPOSED = "trustabl.fleet.also_exposed";
/** CP: a temporary root-cause deny is in force (boolean). */
export const FLEET_BLACKLIST_ACTIVE = "trustabl.fleet.blacklist_active";
/** CP: rank among multiple correlations (integer >= 1). */
export const FLEET_CORRELATION_RANK = "trustabl.fleet.correlation_rank";

/** In ladder order, so a rule can say "at or above constrain". */
const CONTAINMENT_LEVEL_VALUES = ["discover", "constrain", "isolate", "graduate"] as const;
const HOOK_STATUS_VALUES = ["enabled", "disabled"] as const;
const PROOF_RESULT_VALUES = ["pass", "fail"] as const;
const PROVER_RESULT_VALUES = ["unsat", "sat", "unknown", "disabled"] as const;
/**
 * The six values of trustabl.pep in the collection's section 1. trustabl.pep itself is added by
 * the Stop Everywhere branch, not here.
 */
const DRIFT_PEP_VALUES = ["openshell", "strands_box", "mxc", "hypershield", "gateway", "opa"] as const;
const FLEET_CORRELATION_KIND_VALUES = ["file", "host", "class+multi-identity"] as const;

export type ContainmentLevel = (typeof CONTAINMENT_LEVEL_VALUES)[number];
export type HookStatus = (typeof HOOK_STATUS_VALUES)[number];
export type ProofResult = (typeof PROOF_RESULT_VALUES)[number];
export type ProverResult = (typeof PROVER_RESULT_VALUES)[number];
export type DriftPep = (typeof DRIFT_PEP_VALUES)[number];

export const CONTAINMENT_LEVEL_ORDER: readonly ContainmentLevel[] = CONTAINMENT_LEVEL_VALUES;
export const CONTAINMENT_LEVELS: ReadonlySet<string> = new Set(CONTAINMENT_LEVEL_VALUES);
export const HOOK_STATUSES: ReadonlySet<string> = new Set(HOOK_STATUS_VALUES);
export const PROOF_RESULTS: ReadonlySet<string> = new Set(PROOF_RESULT_VALUES);
export const PROVER_RESULTS: ReadonlySet<string> = new Set(PROVER_RESULT_VALUES);
export const DRIFT_PEPS: ReadonlySet<string> = new Set(DRIFT_PEP_VALUES);
export const FLEET_CORRELATION_KINDS: ReadonlySet<string> = new Set(FLEET_CORRELATION_KIND_VALUES);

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

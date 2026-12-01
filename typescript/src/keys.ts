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

// Batch B: Company Policy (2.3), Budget Policy + Spending Controls (2.9), Agent
// Catalog (2.11) and Obligations (2.16) of the Trustabl OTEL Labels and Rules
// Complete Collection. Every name and enum value is the collection's. The agent
// is identified by gen_ai.agent.id, not by a trustabl.* key.
/** Company Policy: the exact live policy version (an id such as "v12"). */
export const COMPANY_POLICY_VERSION = "trustabl.company_policy.version";
/** Company Policy: sha256 of the live policy, for drift detection (64 hex chars). */
export const COMPANY_POLICY_HASH = "trustabl.company_policy.hash";
/** Company Policy: which policy rule fired (an id such as "data.copy_out_forbidden"). */
export const COMPANY_POLICY_RULE_ID = "trustabl.company_policy.rule_id";
/** Company Policy: hard or soft (enum COMPANY_POLICY_ENFORCEMENTS). */
export const COMPANY_POLICY_ENFORCEMENT = "trustabl.company_policy.enforcement";
/** Company Policy: stage-specific behaviour (enum COMPANY_POLICY_STAGES). */
export const COMPANY_POLICY_STAGE = "trustabl.company_policy.stage";
/** Company Policy: days of grace left for an agent (integer, >= 0). */
export const COMPANY_POLICY_GRACE_REMAINING_DAYS = "trustabl.company_policy.grace_remaining_days";
/** Company Policy: the active waiver (an id such as "wvr_01"). */
export const COMPANY_POLICY_WAIVER_ID = "trustabl.company_policy.waiver_id";
/** Company Policy: the rule is a security rule, an urgent-remediation candidate (boolean). */
export const COMPANY_POLICY_SECURITY_RULE = "trustabl.company_policy.security_rule";
/** Budget: the bound template (an id such as "customer-facing-v3"). */
export const BUDGET_PACK_ID = "trustabl.budget.pack_id";
/** Budget: the closest ceiling family (enum BUDGET_METERS). */
export const BUDGET_METER = "trustabl.budget.meter";
/** Budget: how much of the closest cap is left (number, 0 to 100). */
export const BUDGET_REMAINING_PCT = "trustabl.budget.remaining_pct";
/** Budget: the template's decision (enum BUDGET_RESPONSES). */
export const BUDGET_RESPONSE = "trustabl.budget.response";
/** Spending Controls: the ownership token of a reservation (an id such as "rsv_01"). */
export const SPEND_RESERVATION_ID = "trustabl.spend.reservation_id";
/** Spending Controls: the category (a short tag such as "airline"). */
export const SPEND_FUNCTION_TAG = "trustabl.spend.function_tag";
/** Spending Controls: a partial top-up (number; the collection gives no currency). */
export const SPEND_WALLET_DELTA = "trustabl.spend.wallet_delta";
/** Spending Controls: pre-transaction review is required (boolean). */
export const SPEND_HITL_REQUIRED = "trustabl.spend.hitl_required";
/** Spending Controls: the principal's daily authority allocated (number, >= 0). */
export const SPEND_SLUSH_ALLOCATED = "trustabl.spend.slush_allocated";
/** Spending Controls: the residual swept back (number, >= 0). */
export const SPEND_RESIDUAL_RETURNED = "trustabl.spend.residual_returned";
/** Catalog: the approved binding that was launched (an id such as "cat_01"). */
export const CATALOG_ENTRY_ID = "trustabl.catalog.entry_id";
/** Catalog: the version actually run (an id such as "v7"). */
export const CATALOG_PINNED_VERSION = "trustabl.catalog.pinned_version";
/** Catalog: why the entry is visible (enum CATALOG_GRANT_TYPES). */
export const CATALOG_GRANT_TYPE = "trustabl.catalog.grant_type";
/** Catalog: the one-click outcome (enum CATALOG_LAUNCH_RESULTS). */
export const CATALOG_LAUNCH_RESULT = "trustabl.catalog.launch_result";
/** Catalog: an emergency grant was used (boolean). */
export const CATALOG_BREAK_GLASS = "trustabl.catalog.break_glass";
/** Catalog: the launch was mediated by a chief of staff (boolean). */
export const CATALOG_CHIEF_OF_STAFF = "trustabl.catalog.chief_of_staff";
/** Obligations: the duty instance (an id such as "obl_01"). */
export const OBLIGATION_ID = "trustabl.obligation.id";
/** Obligations: lifecycle (enum OBLIGATION_STATUSES). */
export const OBLIGATION_STATUS = "trustabl.obligation.status";
/** Obligations: what created it (enum OBLIGATION_TRIGGERS). */
export const OBLIGATION_TRIGGER = "trustabl.obligation.trigger";
/** Obligations: the duty is currently gating (boolean). */
export const OBLIGATION_BLOCKING = "trustabl.obligation.blocking";
/** Obligations: proof of discharge (sha256, 64 hex chars). */
export const OBLIGATION_EVIDENCE_HASH = "trustabl.obligation.evidence_hash";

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

const COMPANY_POLICY_ENFORCEMENT_VALUES = ["block", "warn", "off"] as const;
const COMPANY_POLICY_STAGE_VALUES = ["development", "production"] as const;
const BUDGET_METER_VALUES = ["money", "tokens", "tool_calls", "fan_out"] as const;
const BUDGET_RESPONSE_VALUES = ["alert", "degrade", "pause_hitl", "stop"] as const;
const CATALOG_GRANT_TYPE_VALUES = ["role", "personal", "all_employees"] as const;
const CATALOG_LAUNCH_RESULT_VALUES = ["chat_ready", "failed"] as const;
const OBLIGATION_STATUS_VALUES = ["pending", "fulfilled", "timed_out"] as const;
const OBLIGATION_TRIGGER_VALUES = ["policy_verdict", "otel_rule", "ceiling_hit"] as const;

export type CompanyPolicyEnforcement = (typeof COMPANY_POLICY_ENFORCEMENT_VALUES)[number];
export type CompanyPolicyStage = (typeof COMPANY_POLICY_STAGE_VALUES)[number];
export type BudgetMeter = (typeof BUDGET_METER_VALUES)[number];
export type BudgetResponse = (typeof BUDGET_RESPONSE_VALUES)[number];
export type CatalogGrantType = (typeof CATALOG_GRANT_TYPE_VALUES)[number];
export type CatalogLaunchResult = (typeof CATALOG_LAUNCH_RESULT_VALUES)[number];
export type ObligationStatus = (typeof OBLIGATION_STATUS_VALUES)[number];
export type ObligationTrigger = (typeof OBLIGATION_TRIGGER_VALUES)[number];

export const COMPANY_POLICY_ENFORCEMENTS: ReadonlySet<string> = new Set(COMPANY_POLICY_ENFORCEMENT_VALUES);
export const COMPANY_POLICY_STAGES: ReadonlySet<string> = new Set(COMPANY_POLICY_STAGE_VALUES);
export const BUDGET_METERS: ReadonlySet<string> = new Set(BUDGET_METER_VALUES);
export const BUDGET_RESPONSES: ReadonlySet<string> = new Set(BUDGET_RESPONSE_VALUES);
export const CATALOG_GRANT_TYPES: ReadonlySet<string> = new Set(CATALOG_GRANT_TYPE_VALUES);
export const CATALOG_LAUNCH_RESULTS: ReadonlySet<string> = new Set(CATALOG_LAUNCH_RESULT_VALUES);
export const OBLIGATION_STATUSES: ReadonlySet<string> = new Set(OBLIGATION_STATUS_VALUES);
export const OBLIGATION_TRIGGERS: ReadonlySet<string> = new Set(OBLIGATION_TRIGGER_VALUES);

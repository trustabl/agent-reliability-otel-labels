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

// Batch D: Agentic Identity (2.2), Compositional Risk / Admitter (2.8), Bound
// Estate (2.10), Collaboration Contracts (2.18) and Intent Extractors (2.19) of
// the Trustabl OTEL Labels and Rules Complete Collection. The agent is
// gen_ai.agent.id. Renamed: the collaboration contract id is COLLAB_CONTRACT_ID
// (trustabl.collab.contract_id) and the deciding rule is INTENT_RULE_ID
// (trustabl.intent.rule_id); see spec/keys.json, "feature_labels_d". Not
// defined here on purpose: trustabl.contract_id, trustabl.contract_hash,
// trustabl.bind.method and the other keys under "not_emitted_here".
/** Identity: the human or service principal the agent acts for (an id). */
export const IDENTITY_DELEGATOR_ID = "trustabl.identity.delegator_id";
/** Identity: when the DelegationRecord was minted (integer Unix epoch seconds). */
export const IDENTITY_SNAPSHOT_MINTED_AT = "trustabl.identity.snapshot_minted_at";
/** Identity: sha256 of the signed snapshot (64 hex chars). */
export const IDENTITY_SNAPSHOT_HASH = "trustabl.identity.snapshot_hash";
/** Identity: which source supplied the ceiling (enum IDENTITY_BINDING_KINDS). */
export const IDENTITY_BINDING_KIND = "trustabl.identity.binding_kind";
/** Identity: the child is within its parent's ceiling (boolean). */
export const IDENTITY_CHILD_WITHIN_PARENT = "trustabl.identity.child_within_parent";
/** Identity: the explicit promotion gate (enum IDENTITY_DEBT_CODES). */
export const IDENTITY_DEBT_CODE = "trustabl.identity.debt_code";
/** Identity: ANS accepted as the binding (boolean, only true). */
export const IDENTITY_ANS_BINDING = "trustabl.identity.ans_binding";
/** Identity: the runtime claim differs from the signed snapshot (boolean, only true). */
export const IDENTITY_MISMATCH = "trustabl.identity.mismatch";

/** Admitter: the admission outcome (enum ADMIT_VERDICTS). */
export const ADMIT_VERDICT = "trustabl.admit.verdict";
/** Admitter: the emergent path refused (an id such as "joint_capability_crm_to_email"). */
export const ADMIT_EXPANSION_REASON = "trustabl.admit.expansion_reason";
/** Admitter: the leaf certificate (an id such as "cert_01"). */
export const CERT_ID = "trustabl.cert.id";
/** Admitter: the policy the certificate is bound to (sha256, 64 hex chars). */
export const CERT_POLICY_HASH = "trustabl.cert.policy_hash";
/** Admitter: the risk band (enum SESSION_BANDS). */
export const SESSION_BAND = "trustabl.session.band";
/** Admitter: unsatisfied duties in the session (integer >= 0). */
export const SESSION_OBLIGATIONS_PENDING = "trustabl.session.obligations_pending";
/** Admitter: the DSPM epoch pin (integer Unix epoch seconds). */
export const DSPM_GRAPH_EPOCH = "trustabl.dspm.graph_epoch";
/** Admitter: a sensor tightened a grant (enum DSPM_RESIDUAL_VERDICTS). */
export const DSPM_RESIDUAL_VERDICT = "trustabl.dspm.residual_verdict";
/** Admitter: the anti-oracle signal (enum PROBE_PATTERNS). */
export const PROBE_PATTERN = "trustabl.probe.pattern";
/** Admitter: data-minimization enforcement (enum PAYLOAD_TYPES). */
export const PAYLOAD_TYPE = "trustabl.payload.type";

/** Bound Estate: the estate primary key (an id such as "bnd_01"). */
export const BIND_ID = "trustabl.bind.id";
/** Bound Estate: the accepted pack (sha256, 64 hex chars). */
export const BIND_POLICY_HASH = "trustabl.bind.policy_hash";
/** Bound Estate: can the estate have sessions (enum BIND_CERT_STATUSES). */
export const BIND_CERT_STATUS = "trustabl.bind.cert_status";
/** Bound Estate: partner-safe budget band (enum BIND_BUDGET_BANDS). */
export const BIND_BUDGET_BAND = "trustabl.bind.budget_band";
/** Bound Estate: the graph edge type (enum EDGE_TYPES). */
export const EDGE_TYPE = "trustabl.edge.type";
/** Bound Estate: why an edge was refused (an id such as "joint_capability_crm_to_email"). */
export const EDGE_EXPANSION_REASON = "trustabl.edge.expansion_reason";

/** Collaboration: the collaboration contract (an id such as "cc_01"). Renamed from the collection's trustabl.contract_id, which is the deployment's contract. */
export const COLLAB_CONTRACT_ID = "trustabl.collab.contract_id";
/** Collaboration: the delegation parent contract (an id). Collection name: trustabl.parent_contract_id. */
export const PARENT_CONTRACT_ID = "trustabl.collab.parent_contract_id";
/** Collaboration: the protocol message (a token such as "WorkPacket", "TaskAssign", "Settle"). */
export const MESSAGE_TYPE = "trustabl.message_type";
/** Collaboration: the enforced data class (a token such as "insight"). */
export const DATA_CLASS = "trustabl.data_class";
/** Collaboration: the result filter (a token such as "proposer_full"). */
export const VISIBILITY_SCOPE = "trustabl.visibility_scope";
/** Collaboration: the action item (an id such as "tsk_01"). */
export const TASK_ID = "trustabl.task_id";
/** Collaboration: the initiator's objective (an id such as "goal_01"). */
export const GOAL_ID = "trustabl.goal_id";
/** Collaboration: spawned under a parent (boolean, only true). */
export const SUBAGENT = "trustabl.subagent";
/** Collaboration: the post-completion review (an id such as "asm_01"). */
export const ASSESSMENT_ID = "trustabl.assessment_id";

/** Intent Extractors: the deciding rule (an id such as "r-017"). Renamed from the collection's trustabl.rule.id (see spec/keys.json "renamed"). */
export const INTENT_RULE_ID = "trustabl.intent.rule_id";
/** Intent Extractors: provenance of the rule (enum RULE_SOURCES). Collection name: trustabl.rule.source. */
export const RULE_SOURCE = "trustabl.intent.rule_source";
/** Intent Extractors: the narrowing profile (a token such as "repo-work@2"). */
export const TASK_PROFILE = "trustabl.task_profile";
/** Intent Extractors: sandbox vs in-place enforcement strength (integer >= 0). */
export const ENFORCEMENT_STRENGTH = "trustabl.enforcement.strength";
/** Intent Extractors: the extractor and its version (such as "config-parser 0.3.1"). */
export const EXTRACTOR_VERSION = "trustabl.extractor.version";



const IDENTITY_BINDING_KIND_VALUES = ["okta_user", "entra_agent_id", "ans", "ad", "aws_role"] as const;
const IDENTITY_DEBT_CODE_VALUES = ["IDENTITY_STALE", "IDENTITY_NEQ_RUNTIME", "CEILING_UNKNOWN"] as const;
const ADMIT_VERDICT_VALUES = ["allow", "allow_obligations", "deny", "escalate"] as const;
const SESSION_BAND_VALUES = ["baseline", "elevated"] as const;
const DSPM_RESIDUAL_VERDICT_VALUES = ["deny", "abstain"] as const;
const PROBE_PATTERN_VALUES = ["ceiling_probe", "distributed_probe"] as const;
const PAYLOAD_TYPE_VALUES = ["handle", "predicate-result", "raw"] as const;
const BIND_CERT_STATUS_VALUES = ["yes", "no"] as const;
const BIND_BUDGET_BAND_VALUES = ["ok", "warn80", "cap"] as const;
const EDGE_TYPE_VALUES = ["session", "refused", "shared_store", "spawn"] as const;
const RULE_SOURCE_VALUES = ["config", "observed", "owner", "baseline", "analyzer"] as const;

export type IdentityBindingKind = (typeof IDENTITY_BINDING_KIND_VALUES)[number];
export type IdentityDebtCode = (typeof IDENTITY_DEBT_CODE_VALUES)[number];
export type AdmitVerdict = (typeof ADMIT_VERDICT_VALUES)[number];
export type SessionBand = (typeof SESSION_BAND_VALUES)[number];
export type DspmResidualVerdict = (typeof DSPM_RESIDUAL_VERDICT_VALUES)[number];
export type ProbePattern = (typeof PROBE_PATTERN_VALUES)[number];
export type PayloadType = (typeof PAYLOAD_TYPE_VALUES)[number];
export type BindCertStatus = (typeof BIND_CERT_STATUS_VALUES)[number];
export type BindBudgetBand = (typeof BIND_BUDGET_BAND_VALUES)[number];
export type EdgeType = (typeof EDGE_TYPE_VALUES)[number];
export type RuleSource = (typeof RULE_SOURCE_VALUES)[number];

export const IDENTITY_BINDING_KINDS: ReadonlySet<string> = new Set(IDENTITY_BINDING_KIND_VALUES);
export const IDENTITY_DEBT_CODES: ReadonlySet<string> = new Set(IDENTITY_DEBT_CODE_VALUES);
export const ADMIT_VERDICTS: ReadonlySet<string> = new Set(ADMIT_VERDICT_VALUES);
export const SESSION_BANDS: ReadonlySet<string> = new Set(SESSION_BAND_VALUES);
export const DSPM_RESIDUAL_VERDICTS: ReadonlySet<string> = new Set(DSPM_RESIDUAL_VERDICT_VALUES);
export const PROBE_PATTERNS: ReadonlySet<string> = new Set(PROBE_PATTERN_VALUES);
export const PAYLOAD_TYPES: ReadonlySet<string> = new Set(PAYLOAD_TYPE_VALUES);
export const BIND_CERT_STATUSES: ReadonlySet<string> = new Set(BIND_CERT_STATUS_VALUES);
export const BIND_BUDGET_BANDS: ReadonlySet<string> = new Set(BIND_BUDGET_BAND_VALUES);
export const EDGE_TYPES: ReadonlySet<string> = new Set(EDGE_TYPE_VALUES);
export const RULE_SOURCES: ReadonlySet<string> = new Set(RULE_SOURCE_VALUES);

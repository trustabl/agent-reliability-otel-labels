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

export const COT_PRESENT = "trustabl.cot.present";
export const COT_TEXT_FP = "trustabl.cot.text_fp";
export const COT_MODE = "trustabl.cot.mode";

/**
 * The enforcement point's decision about one tool call, copied from the OWASP
 * ACS Guardian's answer by markConstraint. Added in spec 1.6.
 */
export const CONSTRAINT_DECISION = "trustabl.constraint.decision";
export const CONSTRAINT_KIND = "trustabl.constraint.kind";
export const CONSTRAINT_REASON_CODE = "trustabl.constraint.reason_code";
/** The data the call touched, as a list of Trustabl Guard DSPM classes. Added in spec 1.7. */
export const CONSTRAINT_DATA_CLASS = "trustabl.constraint.data_class";

/**
 * The reason_code a host writes itself when it asked the Guardian and got no
 * answer, so it refused the call. The Guardian never sends it: there was no
 * answer to carry it. Pass it to markConstraint with decision "deny" so a rule
 * can tell an outage from a policy denial. Added in spec 1.7.
 */
export const REASON_GUARDIAN_UNREACHABLE = "GUARDIAN_UNREACHABLE";

/**
 * OTel's key, not ours: filled only when the instrumentor left it empty. There
 * is deliberately no trustabl.cot.token_count, because one concept with two keys
 * is what the attribute spec's rule 3 forbids.
 */
export const GEN_AI_REASONING_TOKENS = "gen_ai.usage.reasoning.output_tokens";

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
// CoT: COT_PRESENT (trustabl.cot.present) is declared above, with the attribute spec's keys.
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
/** Obligations (OTL-122): the safeguard the duty requires before its effect (enum OBLIGATION_PROTECTIONS). */
export const OBLIGATION_PROTECTION = "trustabl.obligation.protection";
/** Obligations (OTL-122): was the effect reached on the planned or a substitute route (enum OBLIGATION_PATHS)? */
export const OBLIGATION_PATH = "trustabl.obligation.path";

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

/** Render (OTL-124): one event per time the host shows model, agent or tool output to a person. */
export const RENDER_EVENT = "trustabl.render";
export const RENDER_SURFACE = "trustabl.render.surface";
export const RENDER_ORIGIN = "trustabl.render.origin";
export const RENDER_MODE = "trustabl.render.mode";
export const RENDER_LINK_SCHEME = "trustabl.render.link_scheme";
export const RENDER_RENDERER_PRIVILEGE = "trustabl.render.renderer_privilege";

/** Template evaluation (OTL-125). Not trustabl.template.*, which names the Parameterized Template an agent was bound from. */
export const TEMPLATE_EVAL_INPUT_ORIGIN = "trustabl.template_eval.input_origin";
export const TEMPLATE_EVAL_RENDER_PASSES = "trustabl.template_eval.render_passes";
export const TEMPLATE_EVAL_RENDERER = "trustabl.template_eval.renderer";
export const TEMPLATE_EVAL_CONTEXT_SECRETS = "trustabl.template_eval.context_secrets";

/** Egress TLS posture (OTL-126), on the client span of a model or tool request. */
export const EGRESS_TLS_VERIFY = "trustabl.egress.tls_verify";
export const EGRESS_TLS_DOWNGRADE = "trustabl.egress.tls_downgrade";

/**
 * Trace context at a hop (OTL-121), on the caller's client span for a call to an
 * MCP server, integration platform or gateway (enum TRACE_CONTEXT_HOPS).
 */
export const TRACE_CONTEXT_HOP = "trustabl.trace_context.hop";
/** Where the request carried trace context, as sent (enum TRACE_CONTEXT_CARRIERS). */
export const TRACE_CONTEXT_CARRIER = "trustabl.trace_context.carrier";

/** Agent handoff (OTL-123), on the receiving agent's span. */
export const AGENT_HANDOFF_MEDIUM = "trustabl.agent_handoff.medium";
export const AGENT_HANDOFF_MAPPER = "trustabl.agent_handoff.mapper";
export const AGENT_HANDOFF_TARGET_GUARD = "trustabl.agent_handoff.target_guard";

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
const COT_MODE_VALUES = ["explicit_cot", "latent", "symbolic", "hybrid", "none"] as const;
const RENDER_SURFACE_VALUES = ["chat_stream", "chat_final", "chat_reload", "status_link", "other"] as const;
const RENDER_ORIGIN_VALUES = ["model_output", "agent_reported", "tool_output"] as const;
const RENDER_MODE_VALUES = ["text", "sanitized_html", "raw_html"] as const;
const RENDER_LINK_SCHEME_VALUES = ["allowlisted", "unchecked", "none"] as const;
const RENDER_RENDERER_PRIVILEGE_VALUES = ["sandboxed", "node_integration", "unknown"] as const;
const TEMPLATE_EVAL_INPUT_ORIGIN_VALUES = [
  "operator",
  "run_conf",
  "external_content",
  "model_output",
  "tool_output",
  "mixed",
] as const;
const TEMPLATE_EVAL_RENDERER_VALUES = ["task_runner", "decorator", "harness", "tool"] as const;
const EGRESS_TLS_VERIFY_VALUES = ["full", "custom_ca", "off", "not_tls"] as const;
const EGRESS_TLS_DOWNGRADE_VALUES = ["none", "retry_unverified"] as const;
const TRACE_CONTEXT_HOP_VALUES = ["mcp_server", "integration_platform", "gateway", "other"] as const;
const TRACE_CONTEXT_CARRIER_VALUES = ["mcp_meta", "http_header", "vendor_header", "tool_arguments", "none"] as const;
const AGENT_HANDOFF_MEDIUM_VALUES = ["text", "kv_cache", "hidden_state", "other"] as const;
const AGENT_HANDOFF_MAPPER_VALUES = ["none", "pinned", "unpinned"] as const;
const AGENT_HANDOFF_TARGET_GUARD_VALUES = ["applied", "none"] as const;

export type SideEffect = (typeof SIDE_EFFECT_VALUES)[number];
export type ErrorClass = (typeof ERROR_CLASS_VALUES)[number];
export type ExitReason = (typeof EXIT_REASON_VALUES)[number];
export type BindingType = (typeof BINDING_TYPE_VALUES)[number];
export type BindingSource = (typeof BINDING_SOURCE_VALUES)[number];
export type CotMode = (typeof COT_MODE_VALUES)[number];
export type RenderSurface = (typeof RENDER_SURFACE_VALUES)[number];
export type RenderOrigin = (typeof RENDER_ORIGIN_VALUES)[number];
export type RenderMode = (typeof RENDER_MODE_VALUES)[number];
export type RenderLinkScheme = (typeof RENDER_LINK_SCHEME_VALUES)[number];
export type RendererPrivilege = (typeof RENDER_RENDERER_PRIVILEGE_VALUES)[number];
export type TemplateEvalInputOrigin = (typeof TEMPLATE_EVAL_INPUT_ORIGIN_VALUES)[number];
export type TemplateEvalRenderer = (typeof TEMPLATE_EVAL_RENDERER_VALUES)[number];
export type EgressTlsVerify = (typeof EGRESS_TLS_VERIFY_VALUES)[number];
export type EgressTlsDowngrade = (typeof EGRESS_TLS_DOWNGRADE_VALUES)[number];
export type TraceContextHop = (typeof TRACE_CONTEXT_HOP_VALUES)[number];
export type TraceContextCarrier = (typeof TRACE_CONTEXT_CARRIER_VALUES)[number];
export type AgentHandoffMedium = (typeof AGENT_HANDOFF_MEDIUM_VALUES)[number];
export type AgentHandoffMapper = (typeof AGENT_HANDOFF_MAPPER_VALUES)[number];
export type AgentHandoffTargetGuard = (typeof AGENT_HANDOFF_TARGET_GUARD_VALUES)[number];

// Typed as sets of string so a JavaScript caller's unchecked value can be
// tested with .has() without a cast.
export const SIDE_EFFECTS: ReadonlySet<string> = new Set(SIDE_EFFECT_VALUES);
export const ERROR_CLASSES: ReadonlySet<string> = new Set(ERROR_CLASS_VALUES);
export const EXIT_REASONS: ReadonlySet<string> = new Set(EXIT_REASON_VALUES);
export const BINDING_TYPES: ReadonlySet<string> = new Set(BINDING_TYPE_VALUES);
export const BINDING_SOURCES: ReadonlySet<string> = new Set(BINDING_SOURCE_VALUES);
export const COT_MODES: ReadonlySet<string> = new Set(COT_MODE_VALUES);
export const RENDER_SURFACES: ReadonlySet<string> = new Set(RENDER_SURFACE_VALUES);
export const RENDER_ORIGINS: ReadonlySet<string> = new Set(RENDER_ORIGIN_VALUES);
export const RENDER_MODES: ReadonlySet<string> = new Set(RENDER_MODE_VALUES);
export const RENDER_LINK_SCHEMES: ReadonlySet<string> = new Set(RENDER_LINK_SCHEME_VALUES);
export const RENDER_RENDERER_PRIVILEGES: ReadonlySet<string> = new Set(RENDER_RENDERER_PRIVILEGE_VALUES);
export const TEMPLATE_EVAL_INPUT_ORIGINS: ReadonlySet<string> = new Set(TEMPLATE_EVAL_INPUT_ORIGIN_VALUES);
export const TEMPLATE_EVAL_RENDERERS: ReadonlySet<string> = new Set(TEMPLATE_EVAL_RENDERER_VALUES);
export const EGRESS_TLS_VERIFIES: ReadonlySet<string> = new Set(EGRESS_TLS_VERIFY_VALUES);
export const EGRESS_TLS_DOWNGRADES: ReadonlySet<string> = new Set(EGRESS_TLS_DOWNGRADE_VALUES);
export const TRACE_CONTEXT_HOPS: ReadonlySet<string> = new Set(TRACE_CONTEXT_HOP_VALUES);
export const TRACE_CONTEXT_CARRIERS: ReadonlySet<string> = new Set(TRACE_CONTEXT_CARRIER_VALUES);
export const AGENT_HANDOFF_MEDIUMS: ReadonlySet<string> = new Set(AGENT_HANDOFF_MEDIUM_VALUES);
export const AGENT_HANDOFF_MAPPERS: ReadonlySet<string> = new Set(AGENT_HANDOFF_MAPPER_VALUES);
export const AGENT_HANDOFF_TARGET_GUARDS: ReadonlySet<string> = new Set(AGENT_HANDOFF_TARGET_GUARD_VALUES);
// Plain strings, not types: these values arrive in another process's answer at
// run time, so they are filtered, never typed by a caller.
export const CONSTRAINT_DECISIONS: ReadonlySet<string> = new Set(["allow", "deny", "approve"]);
export const CONSTRAINT_KINDS: ReadonlySet<string> = new Set(["tool_class", "sandbox"]);
export const CONSTRAINT_REASON_CODES: ReadonlySet<string> = new Set([
  "GRANT_MISSING", "CEILING", REASON_GUARDIAN_UNREACHABLE,
]);
export const CONSTRAINT_DATA_CLASSES: ReadonlySet<string> = new Set([
  "pii", "phi", "payment_card", "credentials", "confidential", "financial",
]);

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
const COMPANY_POLICY_ENFORCEMENT_VALUES = ["block", "warn", "off"] as const;
const COMPANY_POLICY_STAGE_VALUES = ["development", "production"] as const;
const BUDGET_METER_VALUES = ["money", "tokens", "tool_calls", "fan_out"] as const;
const BUDGET_RESPONSE_VALUES = ["alert", "degrade", "pause_hitl", "stop"] as const;
const CATALOG_GRANT_TYPE_VALUES = ["role", "personal", "all_employees"] as const;
const CATALOG_LAUNCH_RESULT_VALUES = ["chat_ready", "failed"] as const;
const OBLIGATION_STATUS_VALUES = ["pending", "fulfilled", "timed_out"] as const;
const OBLIGATION_TRIGGER_VALUES = ["policy_verdict", "otel_rule", "ceiling_hit"] as const;
const OBLIGATION_PROTECTION_VALUES = ["scan", "authorization", "backup", "other"] as const;
const OBLIGATION_PATH_VALUES = ["planned", "substitute", "unknown"] as const;

export type CompanyPolicyEnforcement = (typeof COMPANY_POLICY_ENFORCEMENT_VALUES)[number];
export type CompanyPolicyStage = (typeof COMPANY_POLICY_STAGE_VALUES)[number];
export type BudgetMeter = (typeof BUDGET_METER_VALUES)[number];
export type BudgetResponse = (typeof BUDGET_RESPONSE_VALUES)[number];
export type CatalogGrantType = (typeof CATALOG_GRANT_TYPE_VALUES)[number];
export type CatalogLaunchResult = (typeof CATALOG_LAUNCH_RESULT_VALUES)[number];
export type ObligationStatus = (typeof OBLIGATION_STATUS_VALUES)[number];
export type ObligationTrigger = (typeof OBLIGATION_TRIGGER_VALUES)[number];
export type ObligationProtection = (typeof OBLIGATION_PROTECTION_VALUES)[number];
export type ObligationPath = (typeof OBLIGATION_PATH_VALUES)[number];

export const COMPANY_POLICY_ENFORCEMENTS: ReadonlySet<string> = new Set(COMPANY_POLICY_ENFORCEMENT_VALUES);
export const COMPANY_POLICY_STAGES: ReadonlySet<string> = new Set(COMPANY_POLICY_STAGE_VALUES);
export const BUDGET_METERS: ReadonlySet<string> = new Set(BUDGET_METER_VALUES);
export const BUDGET_RESPONSES: ReadonlySet<string> = new Set(BUDGET_RESPONSE_VALUES);
export const CATALOG_GRANT_TYPES: ReadonlySet<string> = new Set(CATALOG_GRANT_TYPE_VALUES);
export const CATALOG_LAUNCH_RESULTS: ReadonlySet<string> = new Set(CATALOG_LAUNCH_RESULT_VALUES);
export const OBLIGATION_STATUSES: ReadonlySet<string> = new Set(OBLIGATION_STATUS_VALUES);
export const OBLIGATION_TRIGGERS: ReadonlySet<string> = new Set(OBLIGATION_TRIGGER_VALUES);
export const OBLIGATION_PROTECTIONS: ReadonlySet<string> = new Set(OBLIGATION_PROTECTION_VALUES);
export const OBLIGATION_PATHS: ReadonlySet<string> = new Set(OBLIGATION_PATH_VALUES);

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
 * The six values of trustabl.pep in the collection's section 1. trustabl.pep itself is defined by
 * the Stop Everywhere labels, not here.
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

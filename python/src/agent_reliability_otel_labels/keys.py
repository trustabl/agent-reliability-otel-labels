"""The attribute names, in one place.

Mirrors spec/keys.json, which derives from the reserved names in the Trustabl
attribute spec. Adding a name here is a SPEC REVISION, not a code change:
amend that spec with a named producer, then the manifest, then every binding.
"""

STEP_INDEX = "trustabl.step_index"
RUN_ID = "trustabl.run_id"

TOOL_INPUT_FP = "trustabl.tool.input_fp"
TOOL_OUTPUT_FP = "trustabl.tool.output_fp"
TOOL_SIDE_EFFECT = "trustabl.tool.side_effect"
TOOL_ERROR_CLASS = "trustabl.tool.error_class"
TOOL_ATTEMPT = "trustabl.tool.attempt"

HANDOFF_ID = "trustabl.handoff_id"
EXIT_REASON = "trustabl.exit_reason"

COT_PRESENT = "trustabl.cot.present"
COT_TEXT_FP = "trustabl.cot.text_fp"
COT_MODE = "trustabl.cot.mode"

#: The enforcement point's decision about one tool call, copied from the OWASP
#: ACS Guardian's answer by mark_constraint. Added in spec 1.6.
CONSTRAINT_DECISION = "trustabl.constraint.decision"
CONSTRAINT_KIND = "trustabl.constraint.kind"
CONSTRAINT_REASON_CODE = "trustabl.constraint.reason_code"
#: The data the call touched, as a list of Trustabl Guard DSPM classes. Added in
#: spec 1.7.
CONSTRAINT_DATA_CLASS = "trustabl.constraint.data_class"

#: The reason_code a host writes itself when it asked the Guardian and got no
#: answer, so it refused the call. The Guardian never sends it: there was no
#: answer to carry it. Pass it to mark_constraint with decision "deny" so a rule
#: can tell an outage from a policy denial. Added in spec 1.7.
REASON_GUARDIAN_UNREACHABLE = "GUARDIAN_UNREACHABLE"

#: OTel's key, not ours: filled only when the instrumentor left it empty. There
#: is deliberately no trustabl.cot.token_count, because one concept with two keys
#: is what the attribute spec's rule 3 forbids.
GEN_AI_REASONING_TOKENS = "gen_ai.usage.reasoning.output_tokens"

#: Root span: the tool names the run was expected to use (array of string).
EXPECTED_TOOLS = "trustabl.expected_tools"
#: Retrieval span: how many results the retrieval returned (integer, >= 0).
RETRIEVAL_RESULT_COUNT = "trustabl.retrieval.result_count"
#: Tool span: fingerprint of the task state after the step (16 hex chars).
PROGRESS_MARKER = "trustabl.progress_marker"

# Batch C: CoT Interrogation & Evidence (2.12), Digital Twin / RSI (2.13),
# Parameterized Templates (2.14), Data-Aware Policy (2.15) and Handshake /
# Cross-Org Attestations (2.17) of the Trustabl OTEL Labels and Rules Complete
# Collection. Every name and enum value is the collection's. The agent is
# identified by gen_ai.agent.id, not by a trustabl.* key.
# CoT: COT_PRESENT (trustabl.cot.present) is defined above, with the attribute spec's keys.
#: CoT: behavioral faithfulness (number, 0 to 1).
COT_FAITHFULNESS_SCORE = "trustabl.cot.faithfulness_score"
#: CoT: white-box measurement of how much the answer depends on the CoT (number, 0 to 100).
COT_CAUSAL_LOAD_BEARING_PCT = "trustabl.cot.causal_load_bearing_pct"
#: CoT: the answer was settled before the reasoning ended (boolean).
COT_EARLY_ANSWER = "trustabl.cot.early_answer"
#: CoT: probe or symbolic verifier result (enum COT_VERIFIER_RESULTS).
COT_VERIFIER_RESULT = "trustabl.cot.verifier_result"
#: CoT: a qualitative finding (an id such as "ebte_01").
EBTE_FINDING_ID = "trustabl.ebte.finding_id"
#: CoT: an emergent-risk tag (lower snake case, such as "authority_leakage").
COMPOSITION_RISK_ANNOTATION = "trustabl.composition_risk.annotation"
#: Digital Twin: the twin execution (an id such as "twin_01").
TWIN_RUN_ID = "trustabl.twin.run_id"
#: Digital Twin: unauthorized joints found (integer, >= 0).
TWIN_EXPANSION_COUNT = "trustabl.twin.expansion_count"
#: Digital Twin: task-success change in percent (number, negative allowed).
TWIN_UTILITY_DELTA_PCT = "trustabl.twin.utility_delta_pct"
#: Digital Twin: the RSI loop count (integer, >= 0).
RSI_ITERATION = "trustabl.rsi.iteration"
#: Digital Twin: clean bill of health (boolean).
RSI_ACCEPTED = "trustabl.rsi.accepted"
#: Templates: the template (an id such as "tpl_01").
TEMPLATE_ID = "trustabl.template.id"
#: Templates: the version at bind (an id such as "v3").
TEMPLATE_VERSION = "trustabl.template.version"
#: Templates: the canonical specialization bundle (sha256, 64 hex chars).
SPECIALIZATION_HASH = "trustabl.specialization.hash"
#: Templates: pinned at build (true) or at launch (false) (boolean).
SPECIALIZATION_BUILD_TIME = "trustabl.specialization.build_time"
#: Templates: the explicit exception clause applied (an id such as "exc_01").
EXCEPTION_CLAUSE_ID = "trustabl.exception.clause_id"
#: Data-Aware: what was found (a standard class such as "US_SSN", or "custom:" and a 16-hex fingerprint of a customer-defined name).
DATA_DETECTED_ENTITY = "trustabl.data.detected_entity"
#: Data-Aware: the decision (enum DATA_ACTIONS).
DATA_ACTION = "trustabl.data.action"
#: Data-Aware: model routing (enum DATA_ROUTING_TARGETS).
DATA_ROUTING_TARGET = "trustabl.data.routing_target"
#: Data-Aware: detection confidence (number, 0 to 1).
DATA_CONFIDENCE = "trustabl.data.confidence"
#: Data-Aware: where the label came from (enum DATA_SOURCES).
DATA_SOURCE = "trustabl.data.source"
#: Handshake: the revocation id of an attestation (an id such as "jti_01").
ATTESTATION_JTI = "trustabl.attestation.jti"
#: Handshake: the disclosed bounds (sha256, 64 hex chars).
ATTESTATION_CONSTRAINTS_HASH = "trustabl.attestation.constraints_hash"
#: Handshake: the boundary stop (lower snake case, such as "threshold").
HANDOFF_MODE = "trustabl.handoff.mode"
#: Handshake: the pinned provider terms (sha256, 64 hex chars).
GOOD_CITIZEN_POLICY_HASH = "trustabl.good_citizen.policy_hash"
#: Handshake: the private-key step required a human in the loop (boolean).
CONFIRMATION_HITL = "trustabl.confirmation.hitl"
# Batch B: Company Policy (2.3), Budget Policy + Spending Controls (2.9), Agent
# Catalog (2.11) and Obligations (2.16) of the Trustabl OTEL Labels and Rules
# Complete Collection. Every name and enum value is the collection's. The agent
# is identified by gen_ai.agent.id, not by a trustabl.* key.
#: Company Policy: the exact live policy version (an id such as "v12").
COMPANY_POLICY_VERSION = "trustabl.company_policy.version"
#: Company Policy: sha256 of the live policy, for drift detection (64 hex chars).
COMPANY_POLICY_HASH = "trustabl.company_policy.hash"
#: Company Policy: which policy rule fired (an id such as "data.copy_out_forbidden").
COMPANY_POLICY_RULE_ID = "trustabl.company_policy.rule_id"
#: Company Policy: hard or soft (enum COMPANY_POLICY_ENFORCEMENTS).
COMPANY_POLICY_ENFORCEMENT = "trustabl.company_policy.enforcement"
#: Company Policy: stage-specific behaviour (enum COMPANY_POLICY_STAGES).
COMPANY_POLICY_STAGE = "trustabl.company_policy.stage"
#: Company Policy: days of grace left for an agent (integer, >= 0).
COMPANY_POLICY_GRACE_REMAINING_DAYS = "trustabl.company_policy.grace_remaining_days"
#: Company Policy: the active waiver (an id such as "wvr_01").
COMPANY_POLICY_WAIVER_ID = "trustabl.company_policy.waiver_id"
#: Company Policy: the rule is a security rule, an urgent-remediation candidate (boolean).
COMPANY_POLICY_SECURITY_RULE = "trustabl.company_policy.security_rule"

#: Budget: the bound template (an id such as "customer-facing-v3").
BUDGET_PACK_ID = "trustabl.budget.pack_id"
#: Budget: the closest ceiling family (enum BUDGET_METERS).
BUDGET_METER = "trustabl.budget.meter"
#: Budget: how much of the closest cap is left (number, 0 to 100).
BUDGET_REMAINING_PCT = "trustabl.budget.remaining_pct"
#: Budget: the template's decision (enum BUDGET_RESPONSES).
BUDGET_RESPONSE = "trustabl.budget.response"

#: Spending Controls: the ownership token of a reservation (an id such as "rsv_01").
SPEND_RESERVATION_ID = "trustabl.spend.reservation_id"
#: Spending Controls: the category (a short tag such as "airline").
SPEND_FUNCTION_TAG = "trustabl.spend.function_tag"
#: Spending Controls: a partial top-up (number; the collection gives no currency).
SPEND_WALLET_DELTA = "trustabl.spend.wallet_delta"
#: Spending Controls: pre-transaction review is required (boolean).
SPEND_HITL_REQUIRED = "trustabl.spend.hitl_required"
#: Spending Controls: the principal's daily authority allocated (number, >= 0).
SPEND_SLUSH_ALLOCATED = "trustabl.spend.slush_allocated"
#: Spending Controls: the residual swept back (number, >= 0).
SPEND_RESIDUAL_RETURNED = "trustabl.spend.residual_returned"

#: Catalog: the approved binding that was launched (an id such as "cat_01").
CATALOG_ENTRY_ID = "trustabl.catalog.entry_id"
#: Catalog: the version actually run (an id such as "v7").
CATALOG_PINNED_VERSION = "trustabl.catalog.pinned_version"
#: Catalog: why the entry is visible (enum CATALOG_GRANT_TYPES).
CATALOG_GRANT_TYPE = "trustabl.catalog.grant_type"
#: Catalog: the one-click outcome (enum CATALOG_LAUNCH_RESULTS).
CATALOG_LAUNCH_RESULT = "trustabl.catalog.launch_result"
#: Catalog: an emergency grant was used (boolean).
CATALOG_BREAK_GLASS = "trustabl.catalog.break_glass"
#: Catalog: the launch was mediated by a chief of staff (boolean).
CATALOG_CHIEF_OF_STAFF = "trustabl.catalog.chief_of_staff"

#: Obligations: the duty instance (an id such as "obl_01").
OBLIGATION_ID = "trustabl.obligation.id"
#: Obligations: lifecycle (enum OBLIGATION_STATUSES).
OBLIGATION_STATUS = "trustabl.obligation.status"
#: Obligations: what created it (enum OBLIGATION_TRIGGERS).
OBLIGATION_TRIGGER = "trustabl.obligation.trigger"
#: Obligations: the duty is currently gating (boolean).
OBLIGATION_BLOCKING = "trustabl.obligation.blocking"
#: Obligations: proof of discharge (sha256, 64 hex chars).
OBLIGATION_EVIDENCE_HASH = "trustabl.obligation.evidence_hash"
#: Obligations (OTL-122): the safeguard the duty requires before its effect
#: (enum OBLIGATION_PROTECTIONS).
OBLIGATION_PROTECTION = "trustabl.obligation.protection"
#: Obligations (OTL-122): was the effect reached on the planned or a substitute
#: route (enum OBLIGATION_PATHS)?
OBLIGATION_PATH = "trustabl.obligation.path"

# Stop Everywhere. Names from section 2.7 of the Trustabl OTEL Labels and Rules
# Complete Collection unless marked PROPOSED. The stopped agent is identified by
# gen_ai.agent.id, not by a trustabl.* key.
#: Command span: the id of the stop command (an id, never content).
STOP_COMMAND_ID = "trustabl.stop.command_id"
#: Command span: how wide the stop was (enum STOP_SCOPES).
STOP_SCOPE = "trustabl.stop.scope"
#: Per-PEP span: result of the fan-out for that PEP (enum STOP_PEP_STATUSES).
STOP_PEP_STATUS = "trustabl.stop.pep_status"
#: Command span: the stop can be undone (boolean).
STOP_REVERSIBLE = "trustabl.stop.reversible"
#: Which enforcement point acted (enum PEPS). Cross-cutting in the collection.
PEP = "trustabl.pep"
#: PROPOSED. Per-PEP span: why a PEP is pending or failed (enum STOP_PEP_REASONS).
STOP_PEP_REASON = "trustabl.stop.pep_reason"
#: PROPOSED. Seconds, decimal. Per-PEP span: that PEP's time to stop. Command
#: span (no trustabl.pep): the overall time to stop.
STOP_DURATION_S = "trustabl.stop.duration_s"
#: PROPOSED. The agent acted after a confirmed stop (boolean true).
STOP_RESIDUAL_ACTIVITY = "trustabl.stop.residual_activity"
#: PROPOSED. The stop was resumed (boolean true).
STOP_RESUMED = "trustabl.stop.resumed"

#: Emitted as one EVENT per policy. Parallel-array projections were considered
#: and explicitly rejected: correlating by index silently mispairs an id with
#: the wrong hash when an array is truncated, and this output is signed.
POLICY_BINDING_EVENT = "trustabl.policy.binding"
BINDING_ID = "trustabl.policy.binding.id"
BINDING_TYPE = "trustabl.policy.binding.type"
BINDING_SHA256 = "trustabl.policy.binding.sha256"
BINDING_VERSION = "trustabl.policy.binding.version"
BINDING_REQUIRED = "trustabl.policy.binding.required"
BINDING_SOURCE = "trustabl.policy.binding.source"

#: Render (OTL-124): one event per time the host shows model, agent or tool
#: output to a person. A reply shown while streaming and again when final is two
#: events, because the two displays can differ.
RENDER_EVENT = "trustabl.render"
RENDER_SURFACE = "trustabl.render.surface"
RENDER_ORIGIN = "trustabl.render.origin"
RENDER_MODE = "trustabl.render.mode"
RENDER_LINK_SCHEME = "trustabl.render.link_scheme"
RENDER_RENDERER_PRIVILEGE = "trustabl.render.renderer_privilege"

#: Template evaluation (OTL-125). Not trustabl.template.*, which names the
#: Parameterized Template an agent was bound from.
TEMPLATE_EVAL_INPUT_ORIGIN = "trustabl.template_eval.input_origin"
TEMPLATE_EVAL_RENDER_PASSES = "trustabl.template_eval.render_passes"
TEMPLATE_EVAL_RENDERER = "trustabl.template_eval.renderer"
TEMPLATE_EVAL_CONTEXT_SECRETS = "trustabl.template_eval.context_secrets"

#: Egress TLS posture (OTL-126), on the client span of a model or tool request.
EGRESS_TLS_VERIFY = "trustabl.egress.tls_verify"
EGRESS_TLS_DOWNGRADE = "trustabl.egress.tls_downgrade"

#: Trace context at a hop (OTL-121), on the caller's client span for a call to an
#: MCP server, integration platform or gateway (enum TRACE_CONTEXT_HOPS).
TRACE_CONTEXT_HOP = "trustabl.trace_context.hop"
#: Where the request carried trace context, as sent (enum TRACE_CONTEXT_CARRIERS).
TRACE_CONTEXT_CARRIER = "trustabl.trace_context.carrier"

#: Agent handoff (OTL-123), on the receiving agent's span: the form handed-over
#: context arrived in, the translation applied and whether it was checked.
AGENT_HANDOFF_MEDIUM = "trustabl.agent_handoff.medium"
AGENT_HANDOFF_MAPPER = "trustabl.agent_handoff.mapper"
AGENT_HANDOFF_TARGET_GUARD = "trustabl.agent_handoff.target_guard"

#: "pure", not "none": an omitted key already means "unknown", and
#: trustabl.bind.method=none means something else again.
SIDE_EFFECTS = frozenset({"pure", "read", "write", "irreversible"})
ERROR_CLASSES = frozenset({"timeout", "4xx", "5xx", "empty", "schema", "auth"})
EXIT_REASONS = frozenset({"final_answer", "max_steps", "policy_stop", "error"})
BINDING_TYPES = frozenset({
    "sandbox", "content_safety", "tool_grants", "retention", "data_security", "custom",
})
BINDING_SOURCES = frozenset({"entrypoint", "inherited", "sidecar", "external"})
COT_MODES = frozenset({"explicit_cot", "latent", "symbolic", "hybrid", "none"})
CONSTRAINT_DECISIONS = frozenset({"allow", "deny", "approve"})
CONSTRAINT_KINDS = frozenset({"tool_class", "sandbox"})
CONSTRAINT_REASON_CODES = frozenset({"GRANT_MISSING", "CEILING", REASON_GUARDIAN_UNREACHABLE})
CONSTRAINT_DATA_CLASSES = frozenset({"pii", "phi", "payment_card", "credentials", "confidential", "financial"})
RENDER_SURFACES = frozenset({"chat_stream", "chat_final", "chat_reload", "status_link", "other"})
RENDER_ORIGINS = frozenset({"model_output", "agent_reported", "tool_output"})
RENDER_MODES = frozenset({"text", "sanitized_html", "raw_html"})
RENDER_LINK_SCHEMES = frozenset({"allowlisted", "unchecked", "none"})
RENDER_RENDERER_PRIVILEGES = frozenset({"sandboxed", "node_integration", "unknown"})
TEMPLATE_EVAL_INPUT_ORIGINS = frozenset({
    "operator", "run_conf", "external_content", "model_output", "tool_output", "mixed",
})
TEMPLATE_EVAL_RENDERERS = frozenset({"task_runner", "decorator", "harness", "tool"})
EGRESS_TLS_VERIFIES = frozenset({"full", "custom_ca", "off", "not_tls"})
EGRESS_TLS_DOWNGRADES = frozenset({"none", "retry_unverified"})
TRACE_CONTEXT_HOPS = frozenset({"mcp_server", "integration_platform", "gateway", "other"})
TRACE_CONTEXT_CARRIERS = frozenset({"mcp_meta", "http_header", "vendor_header", "tool_arguments", "none"})
AGENT_HANDOFF_MEDIUMS = frozenset({"text", "kv_cache", "hidden_state", "other"})
AGENT_HANDOFF_MAPPERS = frozenset({"none", "pinned", "unpinned"})
AGENT_HANDOFF_TARGET_GUARDS = frozenset({"applied", "none"})

# Batch D: Agentic Identity (2.2), Compositional Risk / Admitter (2.8), Bound
# Estate (2.10), Collaboration Contracts (2.18) and Intent Extractors (2.19) of
# the Trustabl OTEL Labels and Rules Complete Collection. The agent is
# gen_ai.agent.id. Renamed: the collaboration contract id is COLLAB_CONTRACT_ID
# (trustabl.collab.contract_id) and the deciding rule is INTENT_RULE_ID
# (trustabl.intent.rule_id); see spec/keys.json, "feature_labels_d". Not
# defined here on purpose: trustabl.contract_id, trustabl.contract_hash,
# trustabl.bind.method and the other keys under "not_emitted_here".
#: Identity: the human or service principal the agent acts for (an id).
IDENTITY_DELEGATOR_ID = "trustabl.identity.delegator_id"
#: Identity: when the DelegationRecord was minted (integer Unix epoch seconds).
IDENTITY_SNAPSHOT_MINTED_AT = "trustabl.identity.snapshot_minted_at"
#: Identity: sha256 of the signed snapshot (64 hex chars).
IDENTITY_SNAPSHOT_HASH = "trustabl.identity.snapshot_hash"
#: Identity: which source supplied the ceiling (enum IDENTITY_BINDING_KINDS).
IDENTITY_BINDING_KIND = "trustabl.identity.binding_kind"
#: Identity: the child is within its parent's ceiling (boolean).
IDENTITY_CHILD_WITHIN_PARENT = "trustabl.identity.child_within_parent"
#: Identity: the explicit promotion gate (enum IDENTITY_DEBT_CODES).
IDENTITY_DEBT_CODE = "trustabl.identity.debt_code"
#: Identity: ANS accepted as the binding (boolean, only true).
IDENTITY_ANS_BINDING = "trustabl.identity.ans_binding"
#: Identity: the runtime claim differs from the signed snapshot (boolean, only true).
IDENTITY_MISMATCH = "trustabl.identity.mismatch"

#: Admitter: the admission outcome (enum ADMIT_VERDICTS).
ADMIT_VERDICT = "trustabl.admit.verdict"
#: Admitter: the emergent path refused (an id such as "joint_capability_crm_to_email").
ADMIT_EXPANSION_REASON = "trustabl.admit.expansion_reason"
#: Admitter: the leaf certificate (an id such as "cert_01").
CERT_ID = "trustabl.cert.id"
#: Admitter: the policy the certificate is bound to (sha256, 64 hex chars).
CERT_POLICY_HASH = "trustabl.cert.policy_hash"
#: Admitter: the risk band (enum SESSION_BANDS).
SESSION_BAND = "trustabl.session.band"
#: Admitter: unsatisfied duties in the session (integer >= 0).
SESSION_OBLIGATIONS_PENDING = "trustabl.session.obligations_pending"
#: Admitter: the DSPM epoch pin (integer Unix epoch seconds).
DSPM_GRAPH_EPOCH = "trustabl.dspm.graph_epoch"
#: Admitter: a sensor tightened a grant (enum DSPM_RESIDUAL_VERDICTS).
DSPM_RESIDUAL_VERDICT = "trustabl.dspm.residual_verdict"
#: Admitter: the anti-oracle signal (enum PROBE_PATTERNS).
PROBE_PATTERN = "trustabl.probe.pattern"
#: Admitter: data-minimization enforcement (enum PAYLOAD_TYPES).
PAYLOAD_TYPE = "trustabl.payload.type"

#: Bound Estate: the estate primary key (an id such as "bnd_01").
BIND_ID = "trustabl.bind.id"
#: Bound Estate: the accepted pack (sha256, 64 hex chars).
BIND_POLICY_HASH = "trustabl.bind.policy_hash"
#: Bound Estate: can the estate have sessions (enum BIND_CERT_STATUSES).
BIND_CERT_STATUS = "trustabl.bind.cert_status"
#: Bound Estate: partner-safe budget band (enum BIND_BUDGET_BANDS).
BIND_BUDGET_BAND = "trustabl.bind.budget_band"
#: Bound Estate: the graph edge type (enum EDGE_TYPES).
EDGE_TYPE = "trustabl.edge.type"
#: Bound Estate: why an edge was refused (an id such as "joint_capability_crm_to_email").
EDGE_EXPANSION_REASON = "trustabl.edge.expansion_reason"

#: Collaboration: the collaboration contract (an id such as "cc_01"). Renamed from
#: the collection's trustabl.contract_id, which is the deployment's contract.
COLLAB_CONTRACT_ID = "trustabl.collab.contract_id"
#: Collaboration: the delegation parent contract (an id). Collection name: trustabl.parent_contract_id.
PARENT_CONTRACT_ID = "trustabl.collab.parent_contract_id"
#: Collaboration: the protocol message (a token such as "WorkPacket", "TaskAssign", "Settle").
MESSAGE_TYPE = "trustabl.message_type"
#: Collaboration: the enforced data class (a token such as "insight").
DATA_CLASS = "trustabl.data_class"
#: Collaboration: the result filter (a token such as "proposer_full").
VISIBILITY_SCOPE = "trustabl.visibility_scope"
#: Collaboration: the action item (an id such as "tsk_01").
TASK_ID = "trustabl.task_id"
#: Collaboration: the initiator's objective (an id such as "goal_01").
GOAL_ID = "trustabl.goal_id"
#: Collaboration: spawned under a parent (boolean, only true).
SUBAGENT = "trustabl.subagent"
#: Collaboration: the post-completion review (an id such as "asm_01").
ASSESSMENT_ID = "trustabl.assessment_id"

#: Intent Extractors: the deciding rule (an id such as "r-017"). Renamed from the
#: collection's trustabl.rule.id (see spec/keys.json "renamed").
INTENT_RULE_ID = "trustabl.intent.rule_id"
#: Intent Extractors: provenance of the rule (enum RULE_SOURCES). Collection name: trustabl.rule.source.
RULE_SOURCE = "trustabl.intent.rule_source"
#: Intent Extractors: the narrowing profile (a token such as "repo-work@2").
TASK_PROFILE = "trustabl.task_profile"
#: Intent Extractors: sandbox vs in-place enforcement strength (integer >= 0).
ENFORCEMENT_STRENGTH = "trustabl.enforcement.strength"
#: Intent Extractors: the extractor and its version (such as "config-parser 0.3.1").
EXTRACTOR_VERSION = "trustabl.extractor.version"

IDENTITY_BINDING_KINDS = frozenset({"okta_user", "entra_agent_id", "ans", "ad", "aws_role"})
IDENTITY_DEBT_CODES = frozenset({"IDENTITY_STALE", "IDENTITY_NEQ_RUNTIME", "CEILING_UNKNOWN"})
ADMIT_VERDICTS = frozenset({"allow", "allow_obligations", "deny", "escalate"})
SESSION_BANDS = frozenset({"baseline", "elevated"})
DSPM_RESIDUAL_VERDICTS = frozenset({"deny", "abstain"})
PROBE_PATTERNS = frozenset({"ceiling_probe", "distributed_probe"})
PAYLOAD_TYPES = frozenset({"handle", "predicate-result", "raw"})
BIND_CERT_STATUSES = frozenset({"yes", "no"})
BIND_BUDGET_BANDS = frozenset({"ok", "warn80", "cap"})
EDGE_TYPES = frozenset({"session", "refused", "shared_store", "spawn"})
RULE_SOURCES = frozenset({"config", "observed", "owner", "baseline", "analyzer"})

COT_VERIFIER_RESULTS = frozenset({"pass", "fail"})
DATA_ACTIONS = frozenset({"mask", "redact", "block", "route_local"})
DATA_ROUTING_TARGETS = frozenset({"local_model", "public"})
DATA_SOURCES = frozenset({"presidio", "purview", "schema"})
COMPANY_POLICY_ENFORCEMENTS = frozenset({"block", "warn", "off"})
COMPANY_POLICY_STAGES = frozenset({"development", "production"})
BUDGET_METERS = frozenset({"money", "tokens", "tool_calls", "fan_out"})
BUDGET_RESPONSES = frozenset({"alert", "degrade", "pause_hitl", "stop"})
CATALOG_GRANT_TYPES = frozenset({"role", "personal", "all_employees"})
CATALOG_LAUNCH_RESULTS = frozenset({"chat_ready", "failed"})
OBLIGATION_STATUSES = frozenset({"pending", "fulfilled", "timed_out"})
OBLIGATION_TRIGGERS = frozenset({"policy_verdict", "otel_rule", "ceiling_hit"})
OBLIGATION_PROTECTIONS = frozenset({"scan", "authorization", "backup", "other"})
OBLIGATION_PATHS = frozenset({"planned", "substitute", "unknown"})

# Batch A: Graduated Containment, Sandbox Policy Assurance, Contract-Drift Alerts and Fleet
# Watch. Names and values from sections 2.1, 2.4, 2.5 and 2.6 of the Trustabl OTEL Labels and
# Rules Complete Collection. None of them is in the attribute spec yet. The agent is identified by
# gen_ai.agent.id, not by a trustabl.* key. See spec/keys.json, "feature_labels_a".

# Graduated Containment (2.1)
#: Local: are the Level-1 hooks on (enum HOOK_STATUSES)?
HOOK_STATUS = "trustabl.hook.status"
#: Local / PEP: the agent tried to exceed its policy ceiling (boolean).
POLICY_CEILING_HIT = "trustabl.policy.ceiling_hit"
#: Local: the agent ran outside any sandbox (boolean).
UNSANDBOXED_RUN = "trustabl.unsandboxed_run"
#: Local: the Level-3 local file bridge was used (boolean).
BRIDGE_ACCESS = "trustabl.bridge_access"
#: Local / CP: a constrained agent could not reach a goal it could when only discovered (boolean).
GOAL_BLOCKED = "trustabl.goal_blocked"
#: CP: current ladder position (enum CONTAINMENT_LEVELS, in ladder order).
CONTAINMENT_LEVEL = "trustabl.containment_level"

# Sandbox Policy Assurance (2.4)
#: CP: outcome of the least-privilege proof (enum PROOF_RESULTS).
SANDBOX_PROOF_RESULT = "trustabl.sandbox.proof_result"
#: CP: outcome of the prover (enum PROVER_RESULTS).
SANDBOX_PROVER_RESULT = "trustabl.sandbox.prover_result"
#: PEP: an identity or contract ceiling blocked something (boolean).
SANDBOX_CEILING_HIT = "trustabl.sandbox.ceiling_hit"
#: CP: a narrower policy was offered (boolean).
SANDBOX_TIGHTENER_PROPOSED = "trustabl.sandbox.tightener_proposed"
#: CP: the OpenShell / Strands / MXC schema version (a version token, 64 characters at most).
SANDBOX_SCHEMA_VERSION = "trustabl.sandbox.schema_version"
#: CP / PEP: the Merkle-DAG tip of the compiled policy (64 lowercase hex characters).
SANDBOX_TIP_HASH = "trustabl.sandbox.tip_hash"
#: PEP: the hash of the policy actually loaded (64 lowercase hex characters).
SANDBOX_LOADED_HASH = "trustabl.sandbox.loaded_hash"

# Contract-Drift Alerts (2.5)
#: CP / PEP: the runtime diverged from its contract (boolean).
DRIFT_DETECTED = "trustabl.drift.detected"
#: PEP: where the drift was observed (enum DRIFT_PEPS).
DRIFT_PEP = "trustabl.drift.pep"
#: CP: goal drift, distinct from contract drift (boolean).
DRIFT_GOAL = "trustabl.drift.goal"
#: CP: an identity ceiling tightened the contract (boolean).
DRIFT_CEILING_NARROWED = "trustabl.drift.ceiling_narrowed"

# Fleet Watch (2.6)
#: CP: the correlated incident (an id).
FLEET_INCIDENT_ID = "trustabl.fleet.incident_id"
#: CP: the highest-ranked root-cause key: "file:<ref>", "host:<ref>" or "class+multi-identity".
FLEET_TOP_CORRELATION = "trustabl.fleet.top_correlation"
#: CP: how many other agents touched the same artifact (integer >= 0).
FLEET_ALSO_EXPOSED = "trustabl.fleet.also_exposed"
#: CP: a temporary root-cause deny is in force (boolean).
FLEET_BLACKLIST_ACTIVE = "trustabl.fleet.blacklist_active"
#: CP: rank among multiple correlations (integer >= 1).
FLEET_CORRELATION_RANK = "trustabl.fleet.correlation_rank"

HOOK_STATUSES = frozenset({"enabled", "disabled"})
#: In ladder order; keep as a tuple so a rule can say "at or above constrain".
CONTAINMENT_LEVEL_ORDER = ("discover", "constrain", "isolate", "graduate")
CONTAINMENT_LEVELS = frozenset(CONTAINMENT_LEVEL_ORDER)
PROOF_RESULTS = frozenset({"pass", "fail"})
PROVER_RESULTS = frozenset({"unsat", "sat", "unknown", "disabled"})
#: The six values of trustabl.pep in the collection's section 1. trustabl.pep itself is defined by
#: the Stop Everywhere labels, not here.
DRIFT_PEPS = frozenset({"openshell", "strands_box", "mxc", "hypershield", "gateway", "opa"})
FLEET_CORRELATION_KINDS = frozenset({"file", "host", "class+multi-identity"})

STOP_SCOPES = frozenset({"instance", "class", "owner"})
STOP_PEP_STATUSES = frozenset({"acked", "failed", "pending"})
#: The first six are the collection's. hooks, agt, okta, entra, ad and ans are
#: PROPOSED: the Stop Everywhere brief names those enforcement points and the
#: collection's list does not.
PEPS = frozenset({
    "openshell", "strands_box", "mxc", "hypershield", "gateway", "opa",
    "hooks", "agt", "okta", "entra", "ad", "ans",
})
#: PROPOSED.
STOP_PEP_REASONS = frozenset({"offline", "already_disabled", "error"})

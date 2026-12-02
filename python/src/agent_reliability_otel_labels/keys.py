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

#: Root span: the tool names the run was expected to use (array of string).
EXPECTED_TOOLS = "trustabl.expected_tools"
#: Retrieval span: how many results the retrieval returned (integer, >= 0).
RETRIEVAL_RESULT_COUNT = "trustabl.retrieval.result_count"
#: Tool span: fingerprint of the task state after the step (16 hex chars).
PROGRESS_MARKER = "trustabl.progress_marker"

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

#: "pure", not "none": an omitted key already means "unknown", and
#: trustabl.bind.method=none means something else again.
SIDE_EFFECTS = frozenset({"pure", "read", "write", "irreversible"})
ERROR_CLASSES = frozenset({"timeout", "4xx", "5xx", "empty", "schema", "auth"})
EXIT_REASONS = frozenset({"final_answer", "max_steps", "policy_stop", "error"})
BINDING_TYPES = frozenset({
    "sandbox", "content_safety", "tool_grants", "retention", "data_security", "custom",
})
BINDING_SOURCES = frozenset({"entrypoint", "inherited", "sidecar", "external"})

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

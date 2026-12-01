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

COMPANY_POLICY_ENFORCEMENTS = frozenset({"block", "warn", "off"})
COMPANY_POLICY_STAGES = frozenset({"development", "production"})
BUDGET_METERS = frozenset({"money", "tokens", "tool_calls", "fan_out"})
BUDGET_RESPONSES = frozenset({"alert", "degrade", "pause_hitl", "stop"})
CATALOG_GRANT_TYPES = frozenset({"role", "personal", "all_employees"})
CATALOG_LAUNCH_RESULTS = frozenset({"chat_ready", "failed"})
OBLIGATION_STATUSES = frozenset({"pending", "fulfilled", "timed_out"})
OBLIGATION_TRIGGERS = frozenset({"policy_verdict", "otel_rule", "ceiling_hit"})

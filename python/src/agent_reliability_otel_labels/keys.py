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

#: "pure", not "none": an omitted key already means "unknown", and
#: trustabl.bind.method=none means something else again.
SIDE_EFFECTS = frozenset({"pure", "read", "write", "irreversible"})
ERROR_CLASSES = frozenset({"timeout", "4xx", "5xx", "empty", "schema", "auth"})
EXIT_REASONS = frozenset({"final_answer", "max_steps", "policy_stop", "error"})
BINDING_TYPES = frozenset({
    "sandbox", "content_safety", "tool_grants", "retention", "data_security", "custom",
})
BINDING_SOURCES = frozenset({"entrypoint", "inherited", "sidecar", "external"})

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

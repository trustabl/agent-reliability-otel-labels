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

# Batch C: CoT Interrogation & Evidence (2.12), Digital Twin / RSI (2.13),
# Parameterized Templates (2.14), Data-Aware Policy (2.15) and Handshake /
# Cross-Org Attestations (2.17) of the Trustabl OTEL Labels and Rules Complete
# Collection. Every name and enum value is the collection's. The agent is
# identified by gen_ai.agent.id, not by a trustabl.* key.
#: CoT: a chain of thought was emitted (boolean).
COT_PRESENT = "trustabl.cot.present"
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

COT_VERIFIER_RESULTS = frozenset({"pass", "fail"})
DATA_ACTIONS = frozenset({"mask", "redact", "block", "route_local"})
DATA_ROUTING_TARGETS = frozenset({"local_model", "public"})
DATA_SOURCES = frozenset({"presidio", "purview", "schema"})

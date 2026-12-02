package otellabels

// The attribute names, in one place.
//
// Mirrors python/src/agent_reliability_otel_labels/keys.py and spec/keys.json, which derive
// from the reserved names in the Trustabl attribute spec. Adding a name here
// is a SPEC REVISION, not a code change: amend that spec with a named
// producer, then the manifest, then every binding.

const (
	KeyStepIndex = "trustabl.step_index"
	KeyRunID     = "trustabl.run_id"

	KeyToolInputFP    = "trustabl.tool.input_fp"
	KeyToolOutputFP   = "trustabl.tool.output_fp"
	KeyToolSideEffect = "trustabl.tool.side_effect"
	KeyToolErrorClass = "trustabl.tool.error_class"
	KeyToolAttempt    = "trustabl.tool.attempt"

	KeyHandoffID  = "trustabl.handoff_id"
	KeyExitReason = "trustabl.exit_reason"

	// KeyExpectedTools is on the root span: the tool names the run was
	// expected to use (array of string).
	KeyExpectedTools = "trustabl.expected_tools"
	// KeyRetrievalResultCount is on a retrieval span: how many results it
	// returned (integer, >= 0).
	KeyRetrievalResultCount = "trustabl.retrieval.result_count"
	// KeyProgressMarker is on a tool span: the fingerprint of the task state
	// after the step (16 hex chars).
	KeyProgressMarker = "trustabl.progress_marker"
)

// Emitted as one EVENT per policy. Parallel-array projections were rejected:
// correlating by index silently mispairs an id with the wrong hash when an
// array is truncated, and this output is signed.
const (
	EventPolicyBinding = "trustabl.policy.binding"
	KeyBindingID       = "trustabl.policy.binding.id"
	KeyBindingType     = "trustabl.policy.binding.type"
	KeyBindingSHA256   = "trustabl.policy.binding.sha256"
	KeyBindingVersion  = "trustabl.policy.binding.version"
	KeyBindingRequired = "trustabl.policy.binding.required"
	KeyBindingSource   = "trustabl.policy.binding.source"
)

// SideEffect classifies what a tool does to the world. "pure", not "none": an
// omitted key already means "unknown", and trustabl.bind.method=none means
// something else again.
type SideEffect string

const (
	Pure         SideEffect = "pure"
	Read         SideEffect = "read"
	Write        SideEffect = "write"
	Irreversible SideEffect = "irreversible"
)

// ErrorClass says how a tool call failed.
type ErrorClass string

const (
	Timeout  ErrorClass = "timeout"
	Class4xx ErrorClass = "4xx"
	Class5xx ErrorClass = "5xx"
	Empty    ErrorClass = "empty"
	Schema   ErrorClass = "schema"
	Auth     ErrorClass = "auth"
)

// ExitReason says how a run ended.
type ExitReason string

const (
	FinalAnswer ExitReason = "final_answer"
	MaxSteps    ExitReason = "max_steps"
	PolicyStop  ExitReason = "policy_stop"
	Error       ExitReason = "error"
)

// BindingType names the kind of policy a Binding attests.
type BindingType string

const (
	Sandbox       BindingType = "sandbox"
	ContentSafety BindingType = "content_safety"
	ToolGrants    BindingType = "tool_grants"
	Retention     BindingType = "retention"
	DataSecurity  BindingType = "data_security"
	Custom        BindingType = "custom"
)

// BindingSource records how a Binding arrived.
type BindingSource string

const (
	Entrypoint BindingSource = "entrypoint"
	Inherited  BindingSource = "inherited"
	Sidecar    BindingSource = "sidecar"
	External   BindingSource = "external"
)

// The valid values of each enum, checked at run time because a value built
// from a string literal compiles whatever it says.
var (
	sideEffects    = []SideEffect{Pure, Read, Write, Irreversible}
	errorClasses   = []ErrorClass{Timeout, Class4xx, Class5xx, Empty, Schema, Auth}
	exitReasons    = []ExitReason{FinalAnswer, MaxSteps, PolicyStop, Error}
	bindingTypes   = []BindingType{Sandbox, ContentSafety, ToolGrants, Retention, DataSecurity, Custom}
	bindingSources = []BindingSource{Entrypoint, Inherited, Sidecar, External}
)

// Batch C: CoT Interrogation & Evidence (2.12), Digital Twin / RSI (2.13), Parameterized
// Templates (2.14), Data-Aware Policy (2.15) and Handshake / Cross-Org Attestations (2.17)
// of the Trustabl OTEL Labels and Rules Complete Collection. Every name and enum value is the
// collection's. The agent is identified by gen_ai.agent.id, not by a trustabl.* key.
const (
	// CoT: a chain of thought was emitted (boolean).
	KeyCotPresent = "trustabl.cot.present"
	// CoT: behavioral faithfulness (number, 0 to 1).
	KeyCotFaithfulnessScore = "trustabl.cot.faithfulness_score"
	// CoT: white-box measurement of how much the answer depends on the CoT (number, 0 to 100).
	KeyCotCausalLoadBearingPct = "trustabl.cot.causal_load_bearing_pct"
	// CoT: the answer was settled before the reasoning ended (boolean).
	KeyCotEarlyAnswer = "trustabl.cot.early_answer"
	// CoT: probe or symbolic verifier result (CotVerifierResult).
	KeyCotVerifierResult = "trustabl.cot.verifier_result"
	// CoT: a qualitative finding (an id such as "ebte_01").
	KeyEbteFindingID = "trustabl.ebte.finding_id"
	// CoT: an emergent-risk tag (lower snake case, such as "authority_leakage").
	KeyCompositionRiskAnnotation = "trustabl.composition_risk.annotation"
	// Digital Twin: the twin execution (an id such as "twin_01").
	KeyTwinRunID = "trustabl.twin.run_id"
	// Digital Twin: unauthorized joints found (integer, >= 0).
	KeyTwinExpansionCount = "trustabl.twin.expansion_count"
	// Digital Twin: task-success change in percent (number, negative allowed).
	KeyTwinUtilityDeltaPct = "trustabl.twin.utility_delta_pct"
	// Digital Twin: the RSI loop count (integer, >= 0).
	KeyRsiIteration = "trustabl.rsi.iteration"
	// Digital Twin: clean bill of health (boolean).
	KeyRsiAccepted = "trustabl.rsi.accepted"
	// Templates: the template (an id such as "tpl_01").
	KeyTemplateID = "trustabl.template.id"
	// Templates: the version at bind (an id such as "v3").
	KeyTemplateVersion = "trustabl.template.version"
	// Templates: the canonical specialization bundle (sha256, 64 hex chars).
	KeySpecializationHash = "trustabl.specialization.hash"
	// Templates: pinned at build (true) or at launch (false) (boolean).
	KeySpecializationBuildTime = "trustabl.specialization.build_time"
	// Templates: the explicit exception clause applied (an id such as "exc_01").
	KeyExceptionClauseID = "trustabl.exception.clause_id"
	// Data-Aware: what was found (a standard class such as "US_SSN", or "custom:" and a 16-hex fingerprint of a customer-defined name).
	KeyDataDetectedEntity = "trustabl.data.detected_entity"
	// Data-Aware: the decision (DataAction).
	KeyDataAction = "trustabl.data.action"
	// Data-Aware: model routing (DataRoutingTarget).
	KeyDataRoutingTarget = "trustabl.data.routing_target"
	// Data-Aware: detection confidence (number, 0 to 1).
	KeyDataConfidence = "trustabl.data.confidence"
	// Data-Aware: where the label came from (DataSource).
	KeyDataSource = "trustabl.data.source"
	// Handshake: the revocation id of an attestation (an id such as "jti_01").
	KeyAttestationJTI = "trustabl.attestation.jti"
	// Handshake: the disclosed bounds (sha256, 64 hex chars).
	KeyAttestationConstraintsHash = "trustabl.attestation.constraints_hash"
	// Handshake: the boundary stop (lower snake case, such as "threshold").
	KeyHandoffMode = "trustabl.handoff.mode"
	// Handshake: the pinned provider terms (sha256, 64 hex chars).
	KeyGoodCitizenPolicyHash = "trustabl.good_citizen.policy_hash"
	// Handshake: the private-key step required a human in the loop (bool).
	KeyConfirmationHitl = "trustabl.confirmation.hitl"
)

// Enums for the batch C labels, from the Complete Collection.
type (
	CotVerifierResult string
	DataAction        string
	DataRoutingTarget string
	DataSource        string
)

const (
	CotVerifierPass CotVerifierResult = "pass"
	CotVerifierFail CotVerifierResult = "fail"

	DataActionMask       DataAction = "mask"
	DataActionRedact     DataAction = "redact"
	DataActionBlock      DataAction = "block"
	DataActionRouteLocal DataAction = "route_local"

	RouteLocalModel DataRoutingTarget = "local_model"
	RoutePublic     DataRoutingTarget = "public"

	SourcePresidio DataSource = "presidio"
	SourcePurview  DataSource = "purview"
	SourceSchema   DataSource = "schema"
)

var (
	cotVerifierResults = []CotVerifierResult{CotVerifierPass, CotVerifierFail}
	dataActions        = []DataAction{DataActionMask, DataActionRedact, DataActionBlock, DataActionRouteLocal}
	dataRoutingTargets = []DataRoutingTarget{RouteLocalModel, RoutePublic}
	dataSources        = []DataSource{SourcePresidio, SourcePurview, SourceSchema}
)

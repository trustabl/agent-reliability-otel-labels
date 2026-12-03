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

// Stop Everywhere. Names from section 2.7 of the Trustabl OTEL Labels and
// Rules Complete Collection unless marked PROPOSED. The stopped agent is
// identified by gen_ai.agent.id, not by a trustabl.* key.
const (
	// KeyStopCommandID is on the command span: the id of the stop command.
	KeyStopCommandID = "trustabl.stop.command_id"
	// KeyStopScope is on the command span: how wide the stop was (StopScope).
	KeyStopScope = "trustabl.stop.scope"
	// KeyStopPepStatus is on a per-PEP span: the fan-out result (StopPepStatus).
	KeyStopPepStatus = "trustabl.stop.pep_status"
	// KeyStopReversible is on the command span: the stop can be undone (bool).
	KeyStopReversible = "trustabl.stop.reversible"
	// KeyPep says which enforcement point acted (PEP). Cross-cutting in the
	// collection.
	KeyPep = "trustabl.pep"
	// KeyStopPepReason is PROPOSED. On a per-PEP span: why a PEP is pending or
	// failed (StopPepReason).
	KeyStopPepReason = "trustabl.stop.pep_reason"
	// KeyStopDurationS is PROPOSED. Seconds, decimal. On a per-PEP span: that
	// PEP's time to stop. On the command span (no trustabl.pep): the overall
	// time to stop.
	KeyStopDurationS = "trustabl.stop.duration_s"
	// KeyStopResidualActivity is PROPOSED. The agent acted after a confirmed
	// stop (bool true).
	KeyStopResidualActivity = "trustabl.stop.residual_activity"
	// KeyStopResumed is PROPOSED. The stop was resumed (bool true).
	KeyStopResumed = "trustabl.stop.resumed"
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

// StopScope says how wide a stop command was.
type StopScope string

const (
	ScopeInstance StopScope = "instance"
	ScopeClass    StopScope = "class"
	ScopeOwner    StopScope = "owner"
)

// StopPepStatus is one enforcement point's result for a stop command.
type StopPepStatus string

const (
	StopAcked   StopPepStatus = "acked"
	StopFailed  StopPepStatus = "failed"
	StopPending StopPepStatus = "pending"
)

// PEP names an enforcement point. The first six are the collection's. Hooks,
// AGT, Okta, Entra, AD and ANS are PROPOSED: the Stop Everywhere brief names
// those enforcement points and the collection's list does not.
type PEP string

const (
	PepOpenShell   PEP = "openshell"
	PepStrandsBox  PEP = "strands_box"
	PepMXC         PEP = "mxc"
	PepHypershield PEP = "hypershield"
	PepGateway     PEP = "gateway"
	PepOPA         PEP = "opa"
	PepHooks       PEP = "hooks"
	PepAGT         PEP = "agt"
	PepOkta        PEP = "okta"
	PepEntra       PEP = "entra"
	PepAD          PEP = "ad"
	PepANS         PEP = "ans"
)

// StopPepReason is PROPOSED: why a PEP is pending or failed.
type StopPepReason string

const (
	ReasonOffline         StopPepReason = "offline"
	ReasonAlreadyDisabled StopPepReason = "already_disabled"
	ReasonError           StopPepReason = "error"
)

var (
	stopScopes      = []StopScope{ScopeInstance, ScopeClass, ScopeOwner}
	stopPepStatuses = []StopPepStatus{StopAcked, StopFailed, StopPending}
	peps            = []PEP{
		PepOpenShell, PepStrandsBox, PepMXC, PepHypershield, PepGateway, PepOPA,
		PepHooks, PepAGT, PepOkta, PepEntra, PepAD, PepANS,
	}
	stopPepReasons = []StopPepReason{ReasonOffline, ReasonAlreadyDisabled, ReasonError}
)

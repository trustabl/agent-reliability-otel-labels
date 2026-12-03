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

// Batch B: Company Policy (2.3), Budget Policy + Spending Controls (2.9), Agent
// Catalog (2.11) and Obligations (2.16) of the Trustabl OTEL Labels and Rules
// Complete Collection. Every name and enum value is the collection's. The agent
// is identified by gen_ai.agent.id, not by a trustabl.* key.
const (
	// Company Policy: the exact live policy version (an id such as "v12").
	KeyCompanyPolicyVersion = "trustabl.company_policy.version"
	// Company Policy: sha256 of the live policy, for drift detection (64 hex chars).
	KeyCompanyPolicyHash = "trustabl.company_policy.hash"
	// Company Policy: which policy rule fired (an id such as "data.copy_out_forbidden").
	KeyCompanyPolicyRuleID = "trustabl.company_policy.rule_id"
	// Company Policy: hard or soft (CompanyPolicyEnforcement).
	KeyCompanyPolicyEnforcement = "trustabl.company_policy.enforcement"
	// Company Policy: stage-specific behaviour (CompanyPolicyStage).
	KeyCompanyPolicyStage = "trustabl.company_policy.stage"
	// Company Policy: days of grace left for an agent (integer, >= 0).
	KeyCompanyPolicyGraceRemainingDays = "trustabl.company_policy.grace_remaining_days"
	// Company Policy: the active waiver (an id such as "wvr_01").
	KeyCompanyPolicyWaiverID = "trustabl.company_policy.waiver_id"
	// Company Policy: the rule is a security rule, an urgent-remediation candidate (bool).
	KeyCompanyPolicySecurityRule = "trustabl.company_policy.security_rule"
	// Budget: the bound template (an id such as "customer-facing-v3").
	KeyBudgetPackID = "trustabl.budget.pack_id"
	// Budget: the closest ceiling family (BudgetMeter).
	KeyBudgetMeter = "trustabl.budget.meter"
	// Budget: how much of the closest cap is left (number, 0 to 100).
	KeyBudgetRemainingPct = "trustabl.budget.remaining_pct"
	// Budget: the template's decision (BudgetResponse).
	KeyBudgetResponse = "trustabl.budget.response"
	// Spending Controls: the ownership token of a reservation (an id such as "rsv_01").
	KeySpendReservationID = "trustabl.spend.reservation_id"
	// Spending Controls: the category (a short tag such as "airline").
	KeySpendFunctionTag = "trustabl.spend.function_tag"
	// Spending Controls: a partial top-up (number; the collection gives no currency).
	KeySpendWalletDelta = "trustabl.spend.wallet_delta"
	// Spending Controls: pre-transaction review is required (bool).
	KeySpendHitlRequired = "trustabl.spend.hitl_required"
	// Spending Controls: the principal's daily authority allocated (number, >= 0).
	KeySpendSlushAllocated = "trustabl.spend.slush_allocated"
	// Spending Controls: the residual swept back (number, >= 0).
	KeySpendResidualReturned = "trustabl.spend.residual_returned"
	// Catalog: the approved binding that was launched (an id such as "cat_01").
	KeyCatalogEntryID = "trustabl.catalog.entry_id"
	// Catalog: the version actually run (an id such as "v7").
	KeyCatalogPinnedVersion = "trustabl.catalog.pinned_version"
	// Catalog: why the entry is visible (CatalogGrantType).
	KeyCatalogGrantType = "trustabl.catalog.grant_type"
	// Catalog: the one-click outcome (CatalogLaunchResult).
	KeyCatalogLaunchResult = "trustabl.catalog.launch_result"
	// Catalog: an emergency grant was used (bool).
	KeyCatalogBreakGlass = "trustabl.catalog.break_glass"
	// Catalog: the launch was mediated by a chief of staff (bool).
	KeyCatalogChiefOfStaff = "trustabl.catalog.chief_of_staff"
	// Obligations: the duty instance (an id such as "obl_01").
	KeyObligationID = "trustabl.obligation.id"
	// Obligations: lifecycle (ObligationStatus).
	KeyObligationStatus = "trustabl.obligation.status"
	// Obligations: what created it (ObligationTrigger).
	KeyObligationTrigger = "trustabl.obligation.trigger"
	// Obligations: the duty is currently gating (bool).
	KeyObligationBlocking = "trustabl.obligation.blocking"
	// Obligations: proof of discharge (sha256, 64 hex chars).
	KeyObligationEvidenceHash = "trustabl.obligation.evidence_hash"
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

// Enums for the batch B labels, from the Complete Collection.
type (
	CompanyPolicyEnforcement string
	CompanyPolicyStage       string
	BudgetMeter              string
	BudgetResponse           string
	CatalogGrantType         string
	CatalogLaunchResult      string
	ObligationStatus         string
	ObligationTrigger        string
)

const (
	EnforceBlock CompanyPolicyEnforcement = "block"
	EnforceWarn  CompanyPolicyEnforcement = "warn"
	EnforceOff   CompanyPolicyEnforcement = "off"

	StageDevelopment CompanyPolicyStage = "development"
	StageProduction  CompanyPolicyStage = "production"

	MeterMoney     BudgetMeter = "money"
	MeterTokens    BudgetMeter = "tokens"
	MeterToolCalls BudgetMeter = "tool_calls"
	MeterFanOut    BudgetMeter = "fan_out"

	ResponseAlert     BudgetResponse = "alert"
	ResponseDegrade   BudgetResponse = "degrade"
	ResponsePauseHitl BudgetResponse = "pause_hitl"
	ResponseStop      BudgetResponse = "stop"

	GrantRole         CatalogGrantType = "role"
	GrantPersonal     CatalogGrantType = "personal"
	GrantAllEmployees CatalogGrantType = "all_employees"

	LaunchChatReady CatalogLaunchResult = "chat_ready"
	LaunchFailed    CatalogLaunchResult = "failed"

	ObligationPending   ObligationStatus = "pending"
	ObligationFulfilled ObligationStatus = "fulfilled"
	ObligationTimedOut  ObligationStatus = "timed_out"

	TriggerPolicyVerdict ObligationTrigger = "policy_verdict"
	TriggerOtelRule      ObligationTrigger = "otel_rule"
	TriggerCeilingHit    ObligationTrigger = "ceiling_hit"
)

var (
	companyPolicyEnforcements = []CompanyPolicyEnforcement{EnforceBlock, EnforceWarn, EnforceOff}
	companyPolicyStages       = []CompanyPolicyStage{StageDevelopment, StageProduction}
	budgetMeters              = []BudgetMeter{MeterMoney, MeterTokens, MeterToolCalls, MeterFanOut}
	budgetResponses           = []BudgetResponse{ResponseAlert, ResponseDegrade, ResponsePauseHitl, ResponseStop}
	catalogGrantTypes         = []CatalogGrantType{GrantRole, GrantPersonal, GrantAllEmployees}
	catalogLaunchResults      = []CatalogLaunchResult{LaunchChatReady, LaunchFailed}
	obligationStatuses        = []ObligationStatus{ObligationPending, ObligationFulfilled, ObligationTimedOut}
	obligationTriggers        = []ObligationTrigger{TriggerPolicyVerdict, TriggerOtelRule, TriggerCeilingHit}
)

// Batch A: Graduated Containment, Sandbox Policy Assurance, Contract-Drift Alerts and Fleet
// Watch. Names and values from sections 2.1, 2.4, 2.5 and 2.6 of the Trustabl OTEL Labels and
// Rules Complete Collection. None of them is in the attribute spec yet. The agent is identified
// by gen_ai.agent.id, not by a trustabl.* key. See spec/keys.json, "feature_labels_a".
const (
	// Graduated Containment (2.1).

	// KeyHookStatus is Local: are the Level-1 hooks on (HookStatus)?
	KeyHookStatus = "trustabl.hook.status"
	// KeyPolicyCeilingHit is Local / PEP: the agent tried to exceed its ceiling (bool).
	KeyPolicyCeilingHit = "trustabl.policy.ceiling_hit"
	// KeyUnsandboxedRun is Local: the agent ran outside any sandbox (bool).
	KeyUnsandboxedRun = "trustabl.unsandboxed_run"
	// KeyBridgeAccess is Local: the Level-3 local file bridge was used (bool).
	KeyBridgeAccess = "trustabl.bridge_access"
	// KeyGoalBlocked is Local / CP: a constrained agent could not reach a goal it could when
	// only discovered (bool).
	KeyGoalBlocked = "trustabl.goal_blocked"
	// KeyContainmentLevel is CP: current ladder position (ContainmentLevel).
	KeyContainmentLevel = "trustabl.containment_level"

	// Sandbox Policy Assurance (2.4).

	// KeySandboxProofResult is CP: outcome of the least-privilege proof (ProofResult).
	KeySandboxProofResult = "trustabl.sandbox.proof_result"
	// KeySandboxProverResult is CP: outcome of the prover (ProverResult).
	KeySandboxProverResult = "trustabl.sandbox.prover_result"
	// KeySandboxCeilingHit is PEP: an identity or contract ceiling blocked something (bool).
	KeySandboxCeilingHit = "trustabl.sandbox.ceiling_hit"
	// KeySandboxTightenerProposed is CP: a narrower policy was offered (bool).
	KeySandboxTightenerProposed = "trustabl.sandbox.tightener_proposed"
	// KeySandboxSchemaVersion is CP: the OpenShell / Strands / MXC schema version (a version
	// token, 64 characters at most).
	KeySandboxSchemaVersion = "trustabl.sandbox.schema_version"
	// KeySandboxTipHash is CP / PEP: the Merkle-DAG tip of the compiled policy (64 lowercase hex).
	KeySandboxTipHash = "trustabl.sandbox.tip_hash"
	// KeySandboxLoadedHash is PEP: the hash of the policy actually loaded (64 lowercase hex).
	KeySandboxLoadedHash = "trustabl.sandbox.loaded_hash"

	// Contract-Drift Alerts (2.5).

	// KeyDriftDetected is CP / PEP: the runtime diverged from its contract (bool).
	KeyDriftDetected = "trustabl.drift.detected"
	// KeyDriftPEP is PEP: where the drift was observed (DriftPEP).
	KeyDriftPEP = "trustabl.drift.pep"
	// KeyDriftGoal is CP: goal drift, distinct from contract drift (bool).
	KeyDriftGoal = "trustabl.drift.goal"
	// KeyDriftCeilingNarrowed is CP: an identity ceiling tightened the contract (bool).
	KeyDriftCeilingNarrowed = "trustabl.drift.ceiling_narrowed"

	// Fleet Watch (2.6).

	// KeyFleetIncidentID is CP: the correlated incident (an id).
	KeyFleetIncidentID = "trustabl.fleet.incident_id"
	// KeyFleetTopCorrelation is CP: the highest-ranked root-cause key: "file:<ref>",
	// "host:<ref>" or "class+multi-identity".
	KeyFleetTopCorrelation = "trustabl.fleet.top_correlation"
	// KeyFleetAlsoExposed is CP: how many other agents touched the same artifact (int >= 0).
	KeyFleetAlsoExposed = "trustabl.fleet.also_exposed"
	// KeyFleetBlacklistActive is CP: a temporary root-cause deny is in force (bool).
	KeyFleetBlacklistActive = "trustabl.fleet.blacklist_active"
	// KeyFleetCorrelationRank is CP: rank among multiple correlations (int >= 1).
	KeyFleetCorrelationRank = "trustabl.fleet.correlation_rank"
)

// HookStatus says whether the Level-1 hooks are on.
type HookStatus string

const (
	HookEnabled  HookStatus = "enabled"
	HookDisabled HookStatus = "disabled"
)

// ContainmentLevel is a position on the ladder, in ladder order.
type ContainmentLevel string

const (
	LevelDiscover  ContainmentLevel = "discover"
	LevelConstrain ContainmentLevel = "constrain"
	LevelIsolate   ContainmentLevel = "isolate"
	LevelGraduate  ContainmentLevel = "graduate"
)

// ProofResult is the outcome of the least-privilege proof.
type ProofResult string

const (
	ProofPass ProofResult = "pass"
	ProofFail ProofResult = "fail"
)

// ProverResult is the outcome of the prover.
type ProverResult string

const (
	ProverUnsat    ProverResult = "unsat"
	ProverSat      ProverResult = "sat"
	ProverUnknown  ProverResult = "unknown"
	ProverDisabled ProverResult = "disabled"
)

// DriftPEP is where a drift was observed: the six values of trustabl.pep in the collection's
// section 1. trustabl.pep itself is added by the Stop Everywhere branch, not here.
type DriftPEP string

const (
	DriftPepOpenShell   DriftPEP = "openshell"
	DriftPepStrandsBox  DriftPEP = "strands_box"
	DriftPepMXC         DriftPEP = "mxc"
	DriftPepHypershield DriftPEP = "hypershield"
	DriftPepGateway     DriftPEP = "gateway"
	DriftPepOPA         DriftPEP = "opa"
)

var (
	hookStatuses      = []HookStatus{HookEnabled, HookDisabled}
	containmentLevels = []ContainmentLevel{LevelDiscover, LevelConstrain, LevelIsolate, LevelGraduate}
	proofResults      = []ProofResult{ProofPass, ProofFail}
	proverResults     = []ProverResult{ProverUnsat, ProverSat, ProverUnknown, ProverDisabled}
	driftPeps         = []DriftPEP{
		DriftPepOpenShell, DriftPepStrandsBox, DriftPepMXC, DriftPepHypershield,
		DriftPepGateway, DriftPepOPA,
	}
	fleetCorrelationKinds = []string{"file", "host", "class+multi-identity"}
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

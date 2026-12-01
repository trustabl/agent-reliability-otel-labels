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

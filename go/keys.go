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

// Batch D: Agentic Identity (2.2), Compositional Risk / Admitter (2.8), Bound
// Estate (2.10), Collaboration Contracts (2.18) and Intent Extractors (2.19) of
// the Trustabl OTEL Labels and Rules Complete Collection. The agent is
// gen_ai.agent.id. Renamed: the collaboration contract id is COLLAB_CONTRACT_ID
// (trustabl.collab.contract_id) and the deciding rule is INTENT_RULE_ID
// (trustabl.intent.rule_id); see spec/keys.json, "feature_labels_d". Not
// defined here on purpose: trustabl.contract_id, trustabl.contract_hash,
// trustabl.bind.method and the other keys under "not_emitted_here".
const (
	// Identity: the human or service principal the agent acts for (an id).
	KeyIdentityDelegatorID = "trustabl.identity.delegator_id"
	// Identity: when the DelegationRecord was minted (integer Unix epoch seconds).
	KeyIdentitySnapshotMintedAt = "trustabl.identity.snapshot_minted_at"
	// Identity: sha256 of the signed snapshot (64 hex chars).
	KeyIdentitySnapshotHash = "trustabl.identity.snapshot_hash"
	// Identity: which source supplied the ceiling (enum IDENTITY_BINDING_KINDS).
	KeyIdentityBindingKind = "trustabl.identity.binding_kind"
	// Identity: the child is within its parent's ceiling (boolean).
	KeyIdentityChildWithinParent = "trustabl.identity.child_within_parent"
	// Identity: the explicit promotion gate (enum IDENTITY_DEBT_CODES).
	KeyIdentityDebtCode = "trustabl.identity.debt_code"
	// Identity: ANS accepted as the binding (boolean, only true).
	KeyIdentityANSBinding = "trustabl.identity.ans_binding"
	// Identity: the runtime claim differs from the signed snapshot (boolean, only true).
	KeyIdentityMismatch = "trustabl.identity.mismatch"

	// Admitter: the admission outcome (enum ADMIT_VERDICTS).
	KeyAdmitVerdict = "trustabl.admit.verdict"
	// Admitter: the emergent path refused (an id such as "joint_capability_crm_to_email").
	KeyAdmitExpansionReason = "trustabl.admit.expansion_reason"
	// Admitter: the leaf certificate (an id such as "cert_01").
	KeyCertID = "trustabl.cert.id"
	// Admitter: the policy the certificate is bound to (sha256, 64 hex chars).
	KeyCertPolicyHash = "trustabl.cert.policy_hash"
	// Admitter: the risk band (enum SESSION_BANDS).
	KeySessionBand = "trustabl.session.band"
	// Admitter: unsatisfied duties in the session (integer >= 0).
	KeySessionObligationsPending = "trustabl.session.obligations_pending"
	// Admitter: the DSPM epoch pin (integer Unix epoch seconds).
	KeyDSPMGraphEpoch = "trustabl.dspm.graph_epoch"
	// Admitter: a sensor tightened a grant (enum DSPM_RESIDUAL_VERDICTS).
	KeyDSPMResidualVerdict = "trustabl.dspm.residual_verdict"
	// Admitter: the anti-oracle signal (enum PROBE_PATTERNS).
	KeyProbePattern = "trustabl.probe.pattern"
	// Admitter: data-minimization enforcement (enum PAYLOAD_TYPES).
	KeyPayloadType = "trustabl.payload.type"

	// Bound Estate: the estate primary key (an id such as "bnd_01").
	KeyBindID = "trustabl.bind.id"
	// Bound Estate: the accepted pack (sha256, 64 hex chars).
	KeyBindPolicyHash = "trustabl.bind.policy_hash"
	// Bound Estate: can the estate have sessions (enum BIND_CERT_STATUSES).
	KeyBindCertStatus = "trustabl.bind.cert_status"
	// Bound Estate: partner-safe budget band (enum BIND_BUDGET_BANDS).
	KeyBindBudgetBand = "trustabl.bind.budget_band"
	// Bound Estate: the graph edge type (enum EDGE_TYPES).
	KeyEdgeType = "trustabl.edge.type"
	// Bound Estate: why an edge was refused (an id such as "joint_capability_crm_to_email").
	KeyEdgeExpansionReason = "trustabl.edge.expansion_reason"

	// Collaboration: the collaboration contract (an id such as "cc_01"). Renamed from
	// the collection's trustabl.contract_id, which is the deployment's contract.
	KeyCollabContractID = "trustabl.collab.contract_id"
	// Collaboration: the delegation parent contract (an id). Collection name: trustabl.parent_contract_id.
	KeyParentContractID = "trustabl.collab.parent_contract_id"
	// Collaboration: the protocol message (a token such as "WorkPacket", "TaskAssign", "Settle").
	KeyMessageType = "trustabl.message_type"
	// Collaboration: the enforced data class (a token such as "insight").
	KeyDataClass = "trustabl.data_class"
	// Collaboration: the result filter (a token such as "proposer_full").
	KeyVisibilityScope = "trustabl.visibility_scope"
	// Collaboration: the action item (an id such as "tsk_01").
	KeyTaskID = "trustabl.task_id"
	// Collaboration: the initiator's objective (an id such as "goal_01").
	KeyGoalID = "trustabl.goal_id"
	// Collaboration: spawned under a parent (boolean, only true).
	KeySubagent = "trustabl.subagent"
	// Collaboration: the post-completion review (an id such as "asm_01").
	KeyAssessmentID = "trustabl.assessment_id"

	// Intent Extractors: the deciding rule (an id such as "r-017"). Renamed from the
	// collection's trustabl.rule.id (see spec/keys.json "renamed").
	KeyIntentRuleID = "trustabl.intent.rule_id"
	// Intent Extractors: provenance of the rule (enum RULE_SOURCES). Collection name: trustabl.rule.source.
	KeyRuleSource = "trustabl.intent.rule_source"
	// Intent Extractors: the narrowing profile (a token such as "repo-work@2").
	KeyTaskProfile = "trustabl.task_profile"
	// Intent Extractors: sandbox vs in-place enforcement strength (integer >= 0).
	KeyEnforcementStrength = "trustabl.enforcement.strength"
	// Intent Extractors: the extractor and its version (such as "config-parser 0.3.1").
	KeyExtractorVersion = "trustabl.extractor.version"
)

// IdentityBindingKind is one of the identity binding kinds of spec/keys.json.
type IdentityBindingKind string

// IdentityDebtCode is one of the identity debt codes of spec/keys.json.
type IdentityDebtCode string

// AdmitVerdict is one of the admit verdicts of spec/keys.json.
type AdmitVerdict string

// SessionBand is one of the session bands of spec/keys.json.
type SessionBand string

// DSPMResidualVerdict is one of the dspm residual verdicts of spec/keys.json.
type DSPMResidualVerdict string

// ProbePattern is one of the probe patterns of spec/keys.json.
type ProbePattern string

// PayloadType is one of the payload types of spec/keys.json.
type PayloadType string

// BindCertStatus is one of the bind cert statuses of spec/keys.json.
type BindCertStatus string

// BindBudgetBand is one of the bind budget bands of spec/keys.json.
type BindBudgetBand string

// EdgeType is one of the edge types of spec/keys.json.
type EdgeType string

// RuleSource is one of the rule sources of spec/keys.json.
type RuleSource string

const (
	BindingKindOktaUser     IdentityBindingKind = "okta_user"
	BindingKindEntraAgentID IdentityBindingKind = "entra_agent_id"
	BindingKindANS          IdentityBindingKind = "ans"
	BindingKindAD           IdentityBindingKind = "ad"
	BindingKindAwsRole      IdentityBindingKind = "aws_role"
)

const (
	DebtIdentityStale      IdentityDebtCode = "IDENTITY_STALE"
	DebtIdentityNeqRuntime IdentityDebtCode = "IDENTITY_NEQ_RUNTIME"
	DebtCeilingUnknown     IdentityDebtCode = "CEILING_UNKNOWN"
)

const (
	AdmitAllow            AdmitVerdict = "allow"
	AdmitAllowObligations AdmitVerdict = "allow_obligations"
	AdmitDeny             AdmitVerdict = "deny"
	AdmitEscalate         AdmitVerdict = "escalate"
)

const (
	BandBaseline SessionBand = "baseline"
	BandElevated SessionBand = "elevated"
)

const (
	ResidualDeny    DSPMResidualVerdict = "deny"
	ResidualAbstain DSPMResidualVerdict = "abstain"
)

const (
	ProbeCeilingProbe     ProbePattern = "ceiling_probe"
	ProbeDistributedProbe ProbePattern = "distributed_probe"
)

const (
	PayloadHandle          PayloadType = "handle"
	PayloadPredicateResult PayloadType = "predicate-result"
	PayloadRaw             PayloadType = "raw"
)

const (
	CertYes BindCertStatus = "yes"
	CertNo  BindCertStatus = "no"
)

const (
	BudgetBandOK     BindBudgetBand = "ok"
	BudgetBandWarn80 BindBudgetBand = "warn80"
	BudgetBandCap    BindBudgetBand = "cap"
)

const (
	EdgeSession     EdgeType = "session"
	EdgeRefused     EdgeType = "refused"
	EdgeSharedStore EdgeType = "shared_store"
	EdgeSpawn       EdgeType = "spawn"
)

const (
	SourceConfig   RuleSource = "config"
	SourceObserved RuleSource = "observed"
	SourceOwner    RuleSource = "owner"
	SourceBaseline RuleSource = "baseline"
	SourceAnalyzer RuleSource = "analyzer"
)

var (
	estateIdentityBindingKinds = []IdentityBindingKind{BindingKindOktaUser, BindingKindEntraAgentID, BindingKindANS, BindingKindAD, BindingKindAwsRole}
	estateIdentityDebtCodes    = []IdentityDebtCode{DebtIdentityStale, DebtIdentityNeqRuntime, DebtCeilingUnknown}
	estateAdmitVerdicts        = []AdmitVerdict{AdmitAllow, AdmitAllowObligations, AdmitDeny, AdmitEscalate}
	estateSessionBands         = []SessionBand{BandBaseline, BandElevated}
	estateDSPMResidualVerdicts = []DSPMResidualVerdict{ResidualDeny, ResidualAbstain}
	estateProbePatterns        = []ProbePattern{ProbeCeilingProbe, ProbeDistributedProbe}
	estatePayloadTypes         = []PayloadType{PayloadHandle, PayloadPredicateResult, PayloadRaw}
	estateBindCertStatuses     = []BindCertStatus{CertYes, CertNo}
	estateBindBudgetBands      = []BindBudgetBand{BudgetBandOK, BudgetBandWarn80, BudgetBandCap}
	estateEdgeTypes            = []EdgeType{EdgeSession, EdgeRefused, EdgeSharedStore, EdgeSpawn}
	estateRuleSources          = []RuleSource{SourceConfig, SourceObserved, SourceOwner, SourceBaseline, SourceAnalyzer}
)

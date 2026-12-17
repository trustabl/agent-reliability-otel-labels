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

	KeyCotPresent = "trustabl.cot.present"
	KeyCotTextFP  = "trustabl.cot.text_fp"
	KeyCotMode    = "trustabl.cot.mode"

	// The enforcement point's decision about one tool call, copied from the
	// OWASP ACS Guardian's answer by MarkConstraint. Added in spec 1.6.
	KeyConstraintDecision   = "trustabl.constraint.decision"
	KeyConstraintKind       = "trustabl.constraint.kind"
	KeyConstraintReasonCode = "trustabl.constraint.reason_code"
	// KeyConstraintDataClass is the data the call touched, as an array of
	// Trustabl Guard DSPM classes. Added in spec 1.7.
	KeyConstraintDataClass = "trustabl.constraint.data_class"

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
	// Obligations (OTL-122): the safeguard the duty requires before its effect
	// (ObligationProtection).
	KeyObligationProtection = "trustabl.obligation.protection"
	// Obligations (OTL-122): was the effect reached on the planned or a
	// substitute route (ObligationPath)?
	KeyObligationPath = "trustabl.obligation.path"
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

// KeyGenAIReasoningTokens is OTel's key, not ours: filled only when the
// instrumentor left it empty. There is deliberately no
// trustabl.cot.token_count, because one concept with two keys is what the
// attribute spec's rule 3 forbids.
const KeyGenAIReasoningTokens = "gen_ai.usage.reasoning.output_tokens"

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

// Render (OTL-124): one event per time the host shows model, agent or tool
// output to a person.
const (
	EventRender                = "trustabl.render"
	KeyRenderSurface           = "trustabl.render.surface"
	KeyRenderOrigin            = "trustabl.render.origin"
	KeyRenderMode              = "trustabl.render.mode"
	KeyRenderLinkScheme        = "trustabl.render.link_scheme"
	KeyRenderRendererPrivilege = "trustabl.render.renderer_privilege"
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

// CotMode says how an agent reasons.
type CotMode string

const (
	ModeExplicitCot CotMode = "explicit_cot"
	ModeLatent      CotMode = "latent"
	ModeSymbolic    CotMode = "symbolic"
	ModeHybrid      CotMode = "hybrid"
	ModeNone        CotMode = "none"
)

// RenderSurface names the display path a reply took.
type RenderSurface string

const (
	RenderChatStream RenderSurface = "chat_stream"
	RenderChatFinal  RenderSurface = "chat_final"
	RenderChatReload RenderSurface = "chat_reload"
	RenderStatusLink RenderSurface = "status_link"
	RenderOther      RenderSurface = "other"
)

// RenderOrigin names who produced the displayed content.
type RenderOrigin string

const (
	OriginModelOutput   RenderOrigin = "model_output"
	OriginAgentReported RenderOrigin = "agent_reported"
	OriginToolOutput    RenderOrigin = "tool_output"
)

// RenderMode names how the content was inserted.
type RenderMode string

const (
	RenderText          RenderMode = "text"
	RenderSanitizedHTML RenderMode = "sanitized_html"
	RenderRawHTML       RenderMode = "raw_html"
)

// RenderLinkScheme says whether a displayed link's scheme was checked.
type RenderLinkScheme string

const (
	LinkSchemeAllowlisted RenderLinkScheme = "allowlisted"
	LinkSchemeUnchecked   RenderLinkScheme = "unchecked"
	LinkSchemeNone        RenderLinkScheme = "none"
)

// RendererPrivilege says how privileged the code that rendered it was.
type RendererPrivilege string

const (
	RendererSandboxed       RendererPrivilege = "sandboxed"
	RendererNodeIntegration RendererPrivilege = "node_integration"
	RendererUnknown         RendererPrivilege = "unknown"
)

// Template evaluation (OTL-125). Not trustabl.template.*, which names the
// Parameterized Template an agent was bound from.
const (
	KeyTemplateEvalInputOrigin    = "trustabl.template_eval.input_origin"
	KeyTemplateEvalRenderPasses   = "trustabl.template_eval.render_passes"
	KeyTemplateEvalRenderer       = "trustabl.template_eval.renderer"
	KeyTemplateEvalContextSecrets = "trustabl.template_eval.context_secrets"
)

// TemplateEvalInputOrigin says where the text the engine evaluated came from.
type TemplateEvalInputOrigin string

const (
	TemplateEvalOperator        TemplateEvalInputOrigin = "operator"
	TemplateEvalRunConf         TemplateEvalInputOrigin = "run_conf"
	TemplateEvalExternalContent TemplateEvalInputOrigin = "external_content"
	TemplateEvalModelOutput     TemplateEvalInputOrigin = "model_output"
	TemplateEvalToolOutput      TemplateEvalInputOrigin = "tool_output"
	TemplateEvalMixed           TemplateEvalInputOrigin = "mixed"
)

// TemplateEvalRenderer names the component that ran the template engine.
type TemplateEvalRenderer string

const (
	TemplateEvalTaskRunner TemplateEvalRenderer = "task_runner"
	TemplateEvalDecorator  TemplateEvalRenderer = "decorator"
	TemplateEvalHarness    TemplateEvalRenderer = "harness"
	TemplateEvalTool       TemplateEvalRenderer = "tool"
)

// Egress TLS posture (OTL-126), on the client span of a model or tool request.
const (
	KeyEgressTLSVerify    = "trustabl.egress.tls_verify"
	KeyEgressTLSDowngrade = "trustabl.egress.tls_downgrade"
)

// EgressTLSVerify says whether the connection's certificate was checked.
type EgressTLSVerify string

const (
	TLSFull     EgressTLSVerify = "full"
	TLSCustomCA EgressTLSVerify = "custom_ca"
	TLSOff      EgressTLSVerify = "off"
	TLSNotTLS   EgressTLSVerify = "not_tls"
)

// EgressTLSDowngrade says whether a retry dropped verification.
type EgressTLSDowngrade string

const (
	DowngradeNone            EgressTLSDowngrade = "none"
	DowngradeRetryUnverified EgressTLSDowngrade = "retry_unverified"
)

// Trace context at a hop (OTL-121), on the caller's client span for a call to
// an MCP server, integration platform or gateway.
const (
	KeyTraceContextHop     = "trustabl.trace_context.hop"
	KeyTraceContextCarrier = "trustabl.trace_context.carrier"
)

// TraceContextHop names the kind of middleman the request went to.
type TraceContextHop string

const (
	HopMCPServer           TraceContextHop = "mcp_server"
	HopIntegrationPlatform TraceContextHop = "integration_platform"
	HopGateway             TraceContextHop = "gateway"
	HopOther               TraceContextHop = "other"
)

// TraceContextCarrier says where the request carried trace context, as sent.
type TraceContextCarrier string

const (
	CarrierMCPMeta       TraceContextCarrier = "mcp_meta"
	CarrierHTTPHeader    TraceContextCarrier = "http_header"
	CarrierVendorHeader  TraceContextCarrier = "vendor_header"
	CarrierToolArguments TraceContextCarrier = "tool_arguments"
	CarrierNone          TraceContextCarrier = "none"
)

// Agent handoff (OTL-123), on the receiving agent's span.
const (
	KeyAgentHandoffMedium      = "trustabl.agent_handoff.medium"
	KeyAgentHandoffMapper      = "trustabl.agent_handoff.mapper"
	KeyAgentHandoffTargetGuard = "trustabl.agent_handoff.target_guard"
)

// AgentHandoffMedium is the form handed-over context arrived in.
type AgentHandoffMedium string

const (
	MediumText        AgentHandoffMedium = "text"
	MediumKVCache     AgentHandoffMedium = "kv_cache"
	MediumHiddenState AgentHandoffMedium = "hidden_state"
	MediumOther       AgentHandoffMedium = "other"
)

// AgentHandoffMapper says whether the translation into the receiver's model
// was the one fixed ahead of time.
type AgentHandoffMapper string

const (
	MapperNone     AgentHandoffMapper = "none"
	MapperPinned   AgentHandoffMapper = "pinned"
	MapperUnpinned AgentHandoffMapper = "unpinned"
)

// AgentHandoffTargetGuard says whether the received state was checked before
// the receiver generated from it.
type AgentHandoffTargetGuard string

const (
	TargetGuardApplied AgentHandoffTargetGuard = "applied"
	TargetGuardNone    AgentHandoffTargetGuard = "none"
)

// The valid values of each enum, checked at run time because a value built
// from a string literal compiles whatever it says.
var (
	sideEffects              = []SideEffect{Pure, Read, Write, Irreversible}
	errorClasses             = []ErrorClass{Timeout, Class4xx, Class5xx, Empty, Schema, Auth}
	exitReasons              = []ExitReason{FinalAnswer, MaxSteps, PolicyStop, Error}
	bindingTypes             = []BindingType{Sandbox, ContentSafety, ToolGrants, Retention, DataSecurity, Custom}
	bindingSources           = []BindingSource{Entrypoint, Inherited, Sidecar, External}
	cotModes                 = []CotMode{ModeExplicitCot, ModeLatent, ModeSymbolic, ModeHybrid, ModeNone}
	renderSurfaces           = []RenderSurface{RenderChatStream, RenderChatFinal, RenderChatReload, RenderStatusLink, RenderOther}
	renderOrigins            = []RenderOrigin{OriginModelOutput, OriginAgentReported, OriginToolOutput}
	renderModes              = []RenderMode{RenderText, RenderSanitizedHTML, RenderRawHTML}
	renderLinkSchemes        = []RenderLinkScheme{LinkSchemeAllowlisted, LinkSchemeUnchecked, LinkSchemeNone}
	rendererPrivileges       = []RendererPrivilege{RendererSandboxed, RendererNodeIntegration, RendererUnknown}
	templateEvalInputOrigins = []TemplateEvalInputOrigin{TemplateEvalOperator, TemplateEvalRunConf, TemplateEvalExternalContent, TemplateEvalModelOutput, TemplateEvalToolOutput, TemplateEvalMixed}
	templateEvalRenderers    = []TemplateEvalRenderer{TemplateEvalTaskRunner, TemplateEvalDecorator, TemplateEvalHarness, TemplateEvalTool}
	egressTLSVerifies        = []EgressTLSVerify{TLSFull, TLSCustomCA, TLSOff, TLSNotTLS}
	egressTLSDowngrades      = []EgressTLSDowngrade{DowngradeNone, DowngradeRetryUnverified}
	traceContextHops         = []TraceContextHop{HopMCPServer, HopIntegrationPlatform, HopGateway, HopOther}
	traceContextCarriers     = []TraceContextCarrier{CarrierMCPMeta, CarrierHTTPHeader, CarrierVendorHeader, CarrierToolArguments, CarrierNone}
	agentHandoffMediums      = []AgentHandoffMedium{MediumText, MediumKVCache, MediumHiddenState, MediumOther}
	agentHandoffMappers      = []AgentHandoffMapper{MapperNone, MapperPinned, MapperUnpinned}
	agentHandoffTargetGuards = []AgentHandoffTargetGuard{TargetGuardApplied, TargetGuardNone}

	// Plain strings, not types: these values arrive in another process's answer
	// at run time, so they are filtered, never typed by a caller.
	constraintDecisions   = []string{"allow", "deny", "approve"}
	constraintKinds       = []string{"tool_class", "sandbox"}
	constraintReasonCodes = []string{"GRANT_MISSING", "CEILING", ReasonGuardianUnreachable}
	constraintDataClasses = []string{"pii", "phi", "payment_card", "credentials", "confidential", "financial"}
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

// Batch C: CoT Interrogation & Evidence (2.12), Digital Twin / RSI (2.13), Parameterized
// Templates (2.14), Data-Aware Policy (2.15) and Handshake / Cross-Org Attestations (2.17)
// of the Trustabl OTEL Labels and Rules Complete Collection. Every name and enum value is the
// collection's. The agent is identified by gen_ai.agent.id, not by a trustabl.* key.
const (
	// CoT: KeyCotPresent (trustabl.cot.present) is declared above, with the attribute spec's keys.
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

// ObligationProtection names the safeguard a duty requires before its effect.
type ObligationProtection string

const (
	ProtectionScan          ObligationProtection = "scan"
	ProtectionAuthorization ObligationProtection = "authorization"
	ProtectionBackup        ObligationProtection = "backup"
	ProtectionOther         ObligationProtection = "other"
)

// ObligationPath says whether the effect was reached on the planned route.
type ObligationPath string

const (
	PathPlanned    ObligationPath = "planned"
	PathSubstitute ObligationPath = "substitute"
	PathUnknown    ObligationPath = "unknown"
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
	obligationProtections     = []ObligationProtection{ProtectionScan, ProtectionAuthorization, ProtectionBackup, ProtectionOther}
	obligationPaths           = []ObligationPath{PathPlanned, PathSubstitute, PathUnknown}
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
// section 1. trustabl.pep itself is defined by the Stop Everywhere labels, not here.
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

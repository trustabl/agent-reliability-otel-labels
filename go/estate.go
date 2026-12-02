package otellabels

// Agentic Identity, Admitter, Bound Estate, Collaboration and Intent labels.
//
// Emitted by the control plane (or a PEP) on spans it already creates. Nothing
// here starts a span. The agent is gen_ai.agent.id (the AgentID field). Ids,
// hashes, enums, counts and booleans only: no prompts, no contract text. Names
// and enum values are from sections 2.2, 2.8, 2.10, 2.18 and 2.19 of the
// Trustabl OTEL Labels and Rules Complete Collection; see spec/keys.json,
// "feature_labels_d" (two labels are renamed, one is skipped, and why).
//
// No helper writes a key the spec lists under "not_emitted_here"
// (trustabl.contract_id, contract_hash, agent.id, bind.method, verdict,
// constraint.id).
//
// A label that is not given is not written: absent beats wrong. Optional
// numbers and booleans are pointers because zero and false are real answers;
// the flags (ANSBinding, Mismatch, Subagent) are plain bools where only true is
// written. An invalid field returns an error and writes nothing; a nil or
// non-recording span returns nil without looking at the input.

import (
	"errors"
	"fmt"
	"regexp"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

const estateKeyAgentID = "gen_ai.agent.id"

var (
	estateIDPattern        = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:/-]{0,63}$`)
	estateSHA256Pattern    = regexp.MustCompile(`^[0-9a-f]{64}$`)
	estateProfilePattern   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:/@+-]{0,63}$`)
	estateExtractorPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:/-]{0,40}( [A-Za-z0-9][A-Za-z0-9_.:/+-]{0,40})?$`)
)

// estateAttrs collects the labels to write and the first-seen problems.
type estateAttrs struct {
	kvs  []attribute.KeyValue
	errs []error
}

func (a *estateAttrs) pattern(label, key, value, what string, rx *regexp.Regexp) {
	if value == "" {
		return
	}
	if !rx.MatchString(value) || len(value) > 64 {
		a.errs = append(a.errs, fmt.Errorf("otellabels: %s must be %s, got %q", label, what, value))
		return
	}
	a.kvs = append(a.kvs, attribute.String(key, value))
}

func (a *estateAttrs) id(label, key, value string) {
	a.pattern(label, key, value, "an id of 1-64 characters (letters, digits, _ . : / -)", estateIDPattern)
}

func (a *estateAttrs) hash(label, key, value string) {
	a.pattern(label, key, value, "a lowercase sha256 hex digest (64 chars)", estateSHA256Pattern)
}

func (a *estateAttrs) boolean(key string, v *bool) {
	if v != nil {
		a.kvs = append(a.kvs, attribute.Bool(key, *v))
	}
}

// flag writes true; false means "not given".
func (a *estateAttrs) flag(key string, v bool) {
	if v {
		a.kvs = append(a.kvs, attribute.Bool(key, true))
	}
}

func (a *estateAttrs) count(label, key string, v *int64) {
	if v == nil {
		return
	}
	if *v < 0 {
		a.errs = append(a.errs, fmt.Errorf("otellabels: %s must be an integer >= 0, got %d", label, *v))
		return
	}
	a.kvs = append(a.kvs, attribute.Int64(key, *v))
}

func estateEnum[T ~string](a *estateAttrs, label, key string, value T, allowed []T) {
	if value == "" {
		return
	}
	if err := checkEnum(label, value, allowed); err != nil {
		a.errs = append(a.errs, err)
		return
	}
	a.kvs = append(a.kvs, attribute.String(key, string(value)))
}

// estateWrite validates and writes. required names a field that must be given.
func estateWrite(name string, span trace.Span, a *estateAttrs, agentID string, required string, haveRequired bool) error {
	if required != "" && !haveRequired {
		a.errs = append(a.errs, fmt.Errorf("otellabels: %s needs %s", name, required))
	}
	given := len(a.kvs)
	if given == 0 && len(a.errs) == 0 {
		a.errs = append(a.errs, fmt.Errorf("otellabels: %s needs at least one label", name))
	}
	a.id("AgentID", estateKeyAgentID, agentID)
	if err := errors.Join(a.errs...); err != nil {
		return err
	}
	safely(func() { span.SetAttributes(a.kvs...) })
	return nil
}

// Identity is the Agentic Identity state on a span. Every field is optional
// but at least one must be given.
type Identity struct {
	// DelegatorID is who the agent acts for.
	DelegatorID string
	// SnapshotMintedAt is when the DelegationRecord was minted, integer Unix
	// epoch seconds.
	SnapshotMintedAt *int64
	// SnapshotHash is the sha256 of the signed snapshot.
	SnapshotHash string
	BindingKind  IdentityBindingKind
	// ChildWithinParent nil means omitted; false is a real answer.
	ChildWithinParent *bool
	DebtCode          IdentityDebtCode
	// ANSBinding and Mismatch are flags: true is written, false is omitted.
	ANSBinding bool
	Mismatch   bool
	// AgentID is gen_ai.agent.id.
	AgentID string
}

// MarkIdentity labels the span with the Agentic Identity state.
func MarkIdentity(span trace.Span, o Identity) error {
	if unusable(span) {
		return nil
	}
	var a estateAttrs
	a.id("DelegatorID", KeyIdentityDelegatorID, o.DelegatorID)
	a.count("SnapshotMintedAt", KeyIdentitySnapshotMintedAt, o.SnapshotMintedAt)
	a.hash("SnapshotHash", KeyIdentitySnapshotHash, o.SnapshotHash)
	estateEnum(&a, "BindingKind", KeyIdentityBindingKind, o.BindingKind, estateIdentityBindingKinds)
	a.boolean(KeyIdentityChildWithinParent, o.ChildWithinParent)
	estateEnum(&a, "DebtCode", KeyIdentityDebtCode, o.DebtCode, estateIdentityDebtCodes)
	a.flag(KeyIdentityANSBinding, o.ANSBinding)
	a.flag(KeyIdentityMismatch, o.Mismatch)
	return estateWrite("MarkIdentity", span, &a, o.AgentID, "", true)
}

// Admission is an Admitter outcome and session risk state on a span. Every
// field is optional but at least one must be given.
type Admission struct {
	Verdict AdmitVerdict
	// ExpansionReason is the refused emergent path, an id such as
	// "joint_capability_crm_to_email".
	ExpansionReason string
	CertID          string
	// CertPolicyHash is the sha256 of the policy the certificate is bound to.
	CertPolicyHash string
	SessionBand    SessionBand
	// ObligationsPending nil means omitted; zero is written.
	ObligationsPending *int64
	// DSPMGraphEpoch is the DSPM epoch, integer Unix epoch seconds.
	DSPMGraphEpoch      *int64
	DSPMResidualVerdict DSPMResidualVerdict
	ProbePattern        ProbePattern
	PayloadType         PayloadType
	// AgentID is gen_ai.agent.id.
	AgentID string
}

// MarkAdmission labels the span with an Admitter outcome and session risk state.
func MarkAdmission(span trace.Span, o Admission) error {
	if unusable(span) {
		return nil
	}
	var a estateAttrs
	estateEnum(&a, "Verdict", KeyAdmitVerdict, o.Verdict, estateAdmitVerdicts)
	a.id("ExpansionReason", KeyAdmitExpansionReason, o.ExpansionReason)
	a.id("CertID", KeyCertID, o.CertID)
	a.hash("CertPolicyHash", KeyCertPolicyHash, o.CertPolicyHash)
	estateEnum(&a, "SessionBand", KeySessionBand, o.SessionBand, estateSessionBands)
	a.count("ObligationsPending", KeySessionObligationsPending, o.ObligationsPending)
	a.count("DSPMGraphEpoch", KeyDSPMGraphEpoch, o.DSPMGraphEpoch)
	estateEnum(&a, "DSPMResidualVerdict", KeyDSPMResidualVerdict, o.DSPMResidualVerdict, estateDSPMResidualVerdicts)
	estateEnum(&a, "ProbePattern", KeyProbePattern, o.ProbePattern, estateProbePatterns)
	estateEnum(&a, "PayloadType", KeyPayloadType, o.PayloadType, estatePayloadTypes)
	return estateWrite("MarkAdmission", span, &a, o.AgentID, "", true)
}

// BoundEstate is a Bound Estate record on a span. trustabl.bind.method is the
// collector's and the runtime binder's key and is never written here.
type BoundEstate struct {
	// BindID is the estate primary key. Required.
	BindID string
	// PolicyHash is the sha256 of the accepted pack.
	PolicyHash string
	CertStatus BindCertStatus
	BudgetBand BindBudgetBand
	// AgentID is gen_ai.agent.id.
	AgentID string
}

// MarkBoundEstate labels the span with a Bound Estate record.
func MarkBoundEstate(span trace.Span, o BoundEstate) error {
	if unusable(span) {
		return nil
	}
	var a estateAttrs
	a.id("BindID", KeyBindID, o.BindID)
	a.hash("PolicyHash", KeyBindPolicyHash, o.PolicyHash)
	estateEnum(&a, "CertStatus", KeyBindCertStatus, o.CertStatus, estateBindCertStatuses)
	estateEnum(&a, "BudgetBand", KeyBindBudgetBand, o.BudgetBand, estateBindBudgetBands)
	return estateWrite("MarkBoundEstate", span, &a, o.AgentID, "BindID", o.BindID != "")
}

// Edge is a Composition Map edge on a span.
type Edge struct {
	// Type is the edge type. Required.
	Type EdgeType
	// ExpansionReason says why a refused edge was refused, an id such as
	// "joint_capability_crm_to_email".
	ExpansionReason string
	// AgentID is gen_ai.agent.id.
	AgentID string
}

// MarkEdge labels the span with a Composition Map edge.
func MarkEdge(span trace.Span, o Edge) error {
	if unusable(span) {
		return nil
	}
	var a estateAttrs
	estateEnum(&a, "Type", KeyEdgeType, o.Type, estateEdgeTypes)
	a.id("ExpansionReason", KeyEdgeExpansionReason, o.ExpansionReason)
	return estateWrite("MarkEdge", span, &a, o.AgentID, "Type", o.Type != "")
}

// Collaboration is a Collaboration Contract protocol step on a span. Every
// field is optional but at least one must be given.
type Collaboration struct {
	// CollabContractID is the collaboration contract, written as
	// trustabl.collab.contract_id. trustabl.contract_id is the deployment's
	// compiled contract and is never written here.
	CollabContractID string
	ParentContractID string
	// MessageType is a token such as "WorkPacket", "TaskAssign" or "Settle".
	MessageType     string
	DataClass       string
	VisibilityScope string
	TaskID          string
	GoalID          string
	// Subagent is a flag: true is written, false is omitted.
	Subagent     bool
	AssessmentID string
	// AgentID is gen_ai.agent.id.
	AgentID string
}

// MarkCollaboration labels the span with a Collaboration Contract step.
func MarkCollaboration(span trace.Span, o Collaboration) error {
	if unusable(span) {
		return nil
	}
	var a estateAttrs
	a.id("CollabContractID", KeyCollabContractID, o.CollabContractID)
	a.id("ParentContractID", KeyParentContractID, o.ParentContractID)
	a.id("MessageType", KeyMessageType, o.MessageType)
	a.id("DataClass", KeyDataClass, o.DataClass)
	a.id("VisibilityScope", KeyVisibilityScope, o.VisibilityScope)
	a.id("TaskID", KeyTaskID, o.TaskID)
	a.id("GoalID", KeyGoalID, o.GoalID)
	a.flag(KeySubagent, o.Subagent)
	a.id("AssessmentID", KeyAssessmentID, o.AssessmentID)
	return estateWrite("MarkCollaboration", span, &a, o.AgentID, "", true)
}

// Intent is Intent Extractor provenance on a span. Every field is optional but
// at least one must be given. The approved contract hash is
// trustabl.contract_hash, set by the deployment; it is not written here.
type Intent struct {
	// RuleID is the deciding rule, written as trustabl.intent.rule_id.
	RuleID     string
	RuleSource RuleSource
	// TaskProfile is the narrowing profile, such as "repo-work@2".
	TaskProfile string
	// EnforcementStrength nil means omitted; zero is written.
	EnforcementStrength *int64
	// ExtractorVersion is the extractor and version, such as "config-parser 0.3.1".
	ExtractorVersion string
	// AgentID is gen_ai.agent.id.
	AgentID string
}

// MarkIntent labels the span with Intent Extractor provenance.
func MarkIntent(span trace.Span, o Intent) error {
	if unusable(span) {
		return nil
	}
	var a estateAttrs
	a.id("RuleID", KeyIntentRuleID, o.RuleID)
	estateEnum(&a, "RuleSource", KeyRuleSource, o.RuleSource, estateRuleSources)
	a.pattern("TaskProfile", KeyTaskProfile, o.TaskProfile,
		"a profile token of 1-64 characters (letters, digits, _ . : / @ + -)", estateProfilePattern)
	a.count("EnforcementStrength", KeyEnforcementStrength, o.EnforcementStrength)
	a.pattern("ExtractorVersion", KeyExtractorVersion, o.ExtractorVersion,
		"a name, optionally followed by one space and a version", estateExtractorPattern)
	return estateWrite("MarkIntent", span, &a, o.AgentID, "", true)
}

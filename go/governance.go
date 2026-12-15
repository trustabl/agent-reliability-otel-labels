package otellabels

// Company Policy, Budget, Spending Controls, Catalog and Obligations labels.
//
// Emitted by the control plane (or the Console) on spans it already creates.
// Nothing here starts a span. The agent is identified by gen_ai.agent.id (the
// AgentID field), not by a trustabl.* key. Ids, hashes, enums, numbers and
// booleans only: no policy text, no prompts, no error messages. Every name and
// enum value is from sections 2.3, 2.9, 2.11 and 2.16 of the Trustabl OTEL
// Labels and Rules Complete Collection; see spec/keys.json, "feature_labels_b".
//
// A label that is not given is not written: absent beats wrong. Optional
// numbers and booleans are pointers because zero and false are real answers.
// An invalid field returns an error and writes nothing; a nil or
// non-recording span returns nil without looking at the input.

import (
	"errors"
	"fmt"
	"math"
	"regexp"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

const govKeyAgentID = "gen_ai.agent.id"

// Ids are short and carry no whitespace, so prose cannot travel in one.
var (
	govIDPattern     = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:/-]{0,63}$`)
	govSHA256Pattern = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

func checkGovID(label, value string) error {
	if !govIDPattern.MatchString(value) {
		return fmt.Errorf("otellabels: %s must be an id of 1-64 characters (letters, digits, _ . : / -), got %q", label, value)
	}
	return nil
}

// checkOptGovID checks an id that may be omitted ("" means omitted).
func checkOptGovID(label, value string) error {
	if value == "" {
		return nil
	}
	return checkGovID(label, value)
}

func checkGovHash(label, value string) error {
	if value == "" {
		return nil
	}
	if !govSHA256Pattern.MatchString(value) {
		return fmt.Errorf("otellabels: %s must be a lowercase sha256 hex digest (64 chars)", label)
	}
	return nil
}

func checkGovNumber(label string, v *float64, min, max float64) error {
	if v != nil && (math.IsNaN(*v) || math.IsInf(*v, 0) || *v < min || *v > max) {
		return fmt.Errorf("otellabels: %s must be a finite number between %v and %v, got %v", label, min, max, *v)
	}
	return nil
}

// checkOptEnum checks an enum that may be omitted ("" means omitted).
func checkOptEnum[T ~string](label string, value T, allowed []T) error {
	if value == "" {
		return nil
	}
	return checkEnum(label, value, allowed)
}

type govAttrs []attribute.KeyValue

func (a *govAttrs) str(key, v string) {
	if v != "" {
		*a = append(*a, attribute.String(key, v))
	}
}

func (a *govAttrs) boolean(key string, v *bool) {
	if v != nil {
		*a = append(*a, attribute.Bool(key, *v))
	}
}

func (a *govAttrs) float(key string, v *float64) {
	if v != nil {
		*a = append(*a, attribute.Float64(key, *v))
	}
}

func govWrite(span trace.Span, a govAttrs, agentID string) {
	a.str(govKeyAgentID, agentID)
	safely(func() { span.SetAttributes(a...) })
}

// CompanyPolicy is the Company Policy that applied to a span. Every field is
// optional but at least one must be given.
type CompanyPolicy struct {
	// Version is the exact live policy, an id such as "v12".
	Version string
	// Hash is the sha256 of the live policy, for drift detection.
	Hash string
	// RuleID is the policy rule that fired, an id such as "data.copy_out_forbidden".
	RuleID      string
	Enforcement CompanyPolicyEnforcement
	Stage       CompanyPolicyStage
	// GraceRemainingDays is days of grace left. nil means omitted; zero is written.
	GraceRemainingDays *int
	WaiverID           string
	// SecurityRule nil means omitted; false is a real answer.
	SecurityRule *bool
	// AgentID is the agent (gen_ai.agent.id).
	AgentID string
}

// MarkCompanyPolicy labels the span with the Company Policy that applied.
func MarkCompanyPolicy(span trace.Span, p CompanyPolicy) error {
	if unusable(span) {
		return nil
	}
	errs := []error{
		checkOptGovID("Version", p.Version),
		checkGovHash("Hash", p.Hash),
		checkOptGovID("RuleID", p.RuleID),
		checkOptEnum("Enforcement", p.Enforcement, companyPolicyEnforcements),
		checkOptEnum("Stage", p.Stage, companyPolicyStages),
		checkOptGovID("WaiverID", p.WaiverID),
		checkOptGovID("AgentID", p.AgentID),
	}
	if p.GraceRemainingDays != nil && *p.GraceRemainingDays < 0 {
		errs = append(errs, fmt.Errorf("otellabels: GraceRemainingDays must be >= 0, got %d", *p.GraceRemainingDays))
	}
	if p.Version == "" && p.Hash == "" && p.RuleID == "" && p.Enforcement == "" && p.Stage == "" &&
		p.GraceRemainingDays == nil && p.WaiverID == "" && p.SecurityRule == nil {
		errs = append(errs, errors.New("otellabels: MarkCompanyPolicy needs at least one label"))
	}
	if err := errors.Join(errs...); err != nil {
		return err
	}
	var a govAttrs
	a.str(KeyCompanyPolicyVersion, p.Version)
	a.str(KeyCompanyPolicyHash, p.Hash)
	a.str(KeyCompanyPolicyRuleID, p.RuleID)
	a.str(KeyCompanyPolicyEnforcement, string(p.Enforcement))
	a.str(KeyCompanyPolicyStage, string(p.Stage))
	if p.GraceRemainingDays != nil {
		a = append(a, attribute.Int(KeyCompanyPolicyGraceRemainingDays, *p.GraceRemainingDays))
	}
	a.str(KeyCompanyPolicyWaiverID, p.WaiverID)
	a.boolean(KeyCompanyPolicySecurityRule, p.SecurityRule)
	govWrite(span, a, p.AgentID)
	return nil
}

// Budget is the Budget Policy state of a span. Every field is optional but at
// least one must be given.
type Budget struct {
	PackID string
	// Meter is the closest ceiling family.
	Meter BudgetMeter
	// RemainingPct is how much of the closest cap is left, 0 to 100. nil means
	// omitted; zero is written.
	RemainingPct *float64
	// Response is the template's decision.
	Response BudgetResponse
	AgentID  string
}

// MarkBudget labels the span with the Budget Policy state.
func MarkBudget(span trace.Span, b Budget) error {
	if unusable(span) {
		return nil
	}
	errs := []error{
		checkOptGovID("PackID", b.PackID),
		checkOptEnum("Meter", b.Meter, budgetMeters),
		checkGovNumber("RemainingPct", b.RemainingPct, 0, 100),
		checkOptEnum("Response", b.Response, budgetResponses),
		checkOptGovID("AgentID", b.AgentID),
	}
	if b.PackID == "" && b.Meter == "" && b.RemainingPct == nil && b.Response == "" {
		errs = append(errs, errors.New("otellabels: MarkBudget needs at least one label"))
	}
	if err := errors.Join(errs...); err != nil {
		return err
	}
	var a govAttrs
	a.str(KeyBudgetPackID, b.PackID)
	a.str(KeyBudgetMeter, string(b.Meter))
	a.float(KeyBudgetRemainingPct, b.RemainingPct)
	a.str(KeyBudgetResponse, string(b.Response))
	govWrite(span, a, b.AgentID)
	return nil
}

// Spend is one Spending Controls step. Every field is optional but at least
// one must be given. Amounts are plain numbers; the collection names no
// currency. nil means omitted; zero is written.
type Spend struct {
	// ReservationID is the ownership token.
	ReservationID string
	// FunctionTag is the category, a short tag such as "airline".
	FunctionTag string
	// WalletDelta is a partial top-up.
	WalletDelta *float64
	// HitlRequired nil means omitted; false is a real answer.
	HitlRequired *bool
	// SlushAllocated is the principal's daily authority.
	SlushAllocated *float64
	// ResidualReturned is the residual swept back.
	ResidualReturned *float64
	AgentID          string
}

// MarkSpend labels the span with a Spending Controls step.
func MarkSpend(span trace.Span, s Spend) error {
	if unusable(span) {
		return nil
	}
	errs := []error{
		checkOptGovID("ReservationID", s.ReservationID),
		checkOptGovID("FunctionTag", s.FunctionTag),
		checkGovNumber("WalletDelta", s.WalletDelta, 0, math.MaxFloat64),
		checkGovNumber("SlushAllocated", s.SlushAllocated, 0, math.MaxFloat64),
		checkGovNumber("ResidualReturned", s.ResidualReturned, 0, math.MaxFloat64),
		checkOptGovID("AgentID", s.AgentID),
	}
	if s.ReservationID == "" && s.FunctionTag == "" && s.WalletDelta == nil && s.HitlRequired == nil &&
		s.SlushAllocated == nil && s.ResidualReturned == nil {
		errs = append(errs, errors.New("otellabels: MarkSpend needs at least one label"))
	}
	if err := errors.Join(errs...); err != nil {
		return err
	}
	var a govAttrs
	a.str(KeySpendReservationID, s.ReservationID)
	a.str(KeySpendFunctionTag, s.FunctionTag)
	a.float(KeySpendWalletDelta, s.WalletDelta)
	a.boolean(KeySpendHitlRequired, s.HitlRequired)
	a.float(KeySpendSlushAllocated, s.SlushAllocated)
	a.float(KeySpendResidualReturned, s.ResidualReturned)
	govWrite(span, a, s.AgentID)
	return nil
}

// CatalogLaunch is a one-click launch of an Agent Catalog entry.
type CatalogLaunch struct {
	// EntryID is the approved binding launched. Required.
	EntryID string
	// PinnedVersion is the version actually run.
	PinnedVersion string
	GrantType     CatalogGrantType
	LaunchResult  CatalogLaunchResult
	// BreakGlass and ChiefOfStaff nil means omitted; false is a real answer.
	BreakGlass   *bool
	ChiefOfStaff *bool
	AgentID      string
}

// MarkCatalogLaunch labels the span for a one-click launch of a catalog entry.
func MarkCatalogLaunch(span trace.Span, c CatalogLaunch) error {
	if unusable(span) {
		return nil
	}
	if err := errors.Join(
		checkGovID("EntryID", c.EntryID),
		checkOptGovID("PinnedVersion", c.PinnedVersion),
		checkOptEnum("GrantType", c.GrantType, catalogGrantTypes),
		checkOptEnum("LaunchResult", c.LaunchResult, catalogLaunchResults),
		checkOptGovID("AgentID", c.AgentID),
	); err != nil {
		return err
	}
	var a govAttrs
	a.str(KeyCatalogEntryID, c.EntryID)
	a.str(KeyCatalogPinnedVersion, c.PinnedVersion)
	a.str(KeyCatalogGrantType, string(c.GrantType))
	a.str(KeyCatalogLaunchResult, string(c.LaunchResult))
	a.boolean(KeyCatalogBreakGlass, c.BreakGlass)
	a.boolean(KeyCatalogChiefOfStaff, c.ChiefOfStaff)
	govWrite(span, a, c.AgentID)
	return nil
}

// ObligationState is an Obligation's lifecycle state on a span. Emit a new span
// when the status changes; a rule reads the latest status per obligation id.
type ObligationState struct {
	// ObligationID and Status are required.
	ObligationID string
	Status       ObligationStatus
	Trigger      ObligationTrigger
	// Blocking nil means omitted; false is a real answer.
	Blocking *bool
	// EvidenceHash is the sha256 proof of discharge. Refused unless Status is
	// ObligationFulfilled.
	EvidenceHash string
	// Protection is the safeguard the duty requires before its effect; empty
	// means omitted.
	Protection ObligationProtection
	// Path says whether the effect was reached on the planned route or a
	// substitute one; empty means omitted.
	Path    ObligationPath
	AgentID string
}

// Riskiest last. A recorded path or status is never replaced by a lower one.
var (
	obligationPathRisk   = map[string]int{string(PathPlanned): 0, string(PathUnknown): 1, string(PathSubstitute): 2}
	obligationStatusRisk = map[string]int{string(ObligationFulfilled): 0, string(ObligationPending): 1, string(ObligationTimedOut): 2}
)

// recordedRisk is the value already on the span if it is one of rank's
// strings, else "".
func recordedRisk(span trace.Span, key string, rank map[string]int) string {
	v, found, _ := existing(span, attribute.Key(key))
	if !found || v.Type() != attribute.STRING {
		return ""
	}
	if _, ok := rank[v.AsString()]; !ok {
		return ""
	}
	return v.AsString()
}

func riskier(recorded, given string, rank map[string]int) string {
	if recorded == "" || (given != "" && rank[given] >= rank[recorded]) {
		return given
	}
	return recorded
}

// MarkObligation labels the span with an Obligation's lifecycle state.
//
// Protection names the safeguard the duty requires before its effect; Path
// says whether the effect was reached on the planned route or a substitute
// one after a failure, or unknown. Mark a duty fulfilled with EvidenceHash
// only when the evidence is bound to this resource; evidence for another
// resource leaves it pending. Write Protection and Path only on the span of
// the effect itself (or a child of it), with the status as it stands then;
// use a new ObligationID per protection and resource, and one obligation per
// span.
//
// An empty optional field means not given, and nothing is written for it. An
// invalid value returns an error and writes nothing.
//
// Repeat calls on one span: once the span records a path, that snapshot is
// never weakened. Path keeps the riskiest value (substitute > unknown >
// planned) and Status never goes to a less risky one (timed_out > pending >
// fulfilled); EvidenceHash is written only when the status written is
// fulfilled. The other keys are written as given. A span with no recorded
// path (a lifecycle span) takes each call as given, the last call winning. A
// recorded path or status that is not one of its strings counts as absent,
// and a span whose attributes cannot be read takes each call as given.
func MarkObligation(span trace.Span, o ObligationState) error {
	if unusable(span) {
		return nil
	}
	errs := []error{
		checkGovID("ObligationID", o.ObligationID),
		checkEnum("Status", o.Status, obligationStatuses),
		checkOptEnum("Trigger", o.Trigger, obligationTriggers),
		checkGovHash("EvidenceHash", o.EvidenceHash),
		checkOptEnum("Protection", o.Protection, obligationProtections),
		checkOptEnum("Path", o.Path, obligationPaths),
		checkOptGovID("AgentID", o.AgentID),
	}
	if o.EvidenceHash != "" && o.Status != ObligationFulfilled {
		errs = append(errs, errors.New("otellabels: EvidenceHash is the proof of discharge: only with status fulfilled"))
	}
	if err := errors.Join(errs...); err != nil {
		return err
	}
	status, path, evidenceHash := string(o.Status), string(o.Path), o.EvidenceHash
	if recordedPath := recordedRisk(span, KeyObligationPath, obligationPathRisk); recordedPath != "" {
		// The effect's snapshot: never weaken it.
		path = riskier(recordedPath, path, obligationPathRisk)
		status = riskier(recordedRisk(span, KeyObligationStatus, obligationStatusRisk), status, obligationStatusRisk)
		if status != string(ObligationFulfilled) {
			evidenceHash = ""
		}
	}
	var a govAttrs
	a.str(KeyObligationID, o.ObligationID)
	a.str(KeyObligationStatus, status)
	a.str(KeyObligationTrigger, string(o.Trigger))
	a.boolean(KeyObligationBlocking, o.Blocking)
	a.str(KeyObligationEvidenceHash, evidenceHash)
	a.str(KeyObligationProtection, string(o.Protection))
	a.str(KeyObligationPath, path)
	govWrite(span, a, o.AgentID)
	return nil
}

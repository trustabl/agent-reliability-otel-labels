package otellabels

// CoT Evidence, Digital Twin / RSI, Parameterized Template, Data-Aware and Handshake labels.
//
// Emitted by the control plane, a PEP or an endpoint agent on spans it already creates.
// Nothing here starts a span. The agent is identified by gen_ai.agent.id (the AgentID field),
// not by a trustabl.* key. Ids, hashes, enums, numbers and booleans only: no chain-of-thought
// text, no detected values, no prompts, no policy text. Every name and enum value is from
// sections 2.12 to 2.15 and 2.17 of the Trustabl OTEL Labels and Rules Complete Collection; see
// spec/keys.json, "feature_labels_c".
//
// A label that is not given is not written: absent beats wrong. Optional numbers and booleans
// are pointers because zero and false are real answers. An invalid field returns an error and
// writes nothing; a nil or non-recording span returns nil without looking at the input.

import (
	"errors"
	"fmt"
	"math"
	"regexp"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

const evKeyAgentID = "gen_ai.agent.id"

// Ids and tags are short and carry no whitespace, so prose cannot travel in one. An entity is a
// standard class (US_SSN); a customer-defined entity is never written by name (see
// customEntityValue).
var (
	evIDPattern     = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:/-]{0,63}$`)
	evTagPattern    = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)
	evSHA256Pattern = regexp.MustCompile(`^[0-9a-f]{64}$`)
	evEntityPattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,63}$`)
)

// evCheckOpt checks a string that may be omitted ("" means omitted).
func evCheckOpt(label, value string, pattern *regexp.Regexp, what string) error {
	if value == "" || pattern.MatchString(value) {
		return nil
	}
	return fmt.Errorf("otellabels: %s must be %s, got %q", label, what, value)
}

func evCheckID(label, v string) error {
	return evCheckOpt(label, v, evIDPattern, "an id of 1-64 characters (letters, digits, _ . : / -)")
}

func evCheckTag(label, v string) error {
	return evCheckOpt(label, v, evTagPattern, "a lower snake case tag of 1-64 characters")
}

func evCheckEntity(label, v string) error {
	return evCheckOpt(label, v, evEntityPattern, "a standard entity class such as US_SSN (upper snake case); pass a customer-defined entity as CustomEntity")
}

// customEntityValue is "custom:" and the 16-hex fingerprint of the name, the same style as the tool
// labels. The name itself is never written.
func customEntityValue(name string) (string, error) {
	fp, err := CanonicalFP(name)
	if err != nil {
		return "", fmt.Errorf("otellabels: CustomEntity: %w", err)
	}
	return "custom:" + fp, nil
}

func evCheckHash(label, v string) error {
	return evCheckOpt(label, v, evSHA256Pattern, "a lowercase sha256 hex digest (64 chars)")
}

func evCheckOptEnum[T ~string](label string, value T, allowed []T) error {
	if value == "" {
		return nil
	}
	return checkEnum(label, value, allowed)
}

// evCheckRange checks an optional number; bounded is false for "any finite number".
func evCheckRange(label string, v *float64, bounded bool, min, max float64) error {
	if v == nil {
		return nil
	}
	if math.IsNaN(*v) || math.IsInf(*v, 0) || (bounded && (*v < min || *v > max)) {
		if !bounded {
			return fmt.Errorf("otellabels: %s must be a finite number, got %v", label, *v)
		}
		return fmt.Errorf("otellabels: %s must be a finite number between %v and %v, got %v", label, min, max, *v)
	}
	return nil
}

func evCheckCount(label string, v *int) error {
	if v != nil && *v < 0 {
		return fmt.Errorf("otellabels: %s must be >= 0, got %d", label, *v)
	}
	return nil
}

type evAttrs []attribute.KeyValue

func (a *evAttrs) str(key, v string) {
	if v != "" {
		*a = append(*a, attribute.String(key, v))
	}
}

func (a *evAttrs) boolean(key string, v *bool) {
	if v != nil {
		*a = append(*a, attribute.Bool(key, *v))
	}
}

func (a *evAttrs) float(key string, v *float64) {
	if v != nil {
		*a = append(*a, attribute.Float64(key, *v))
	}
}

func (a *evAttrs) count(key string, v *int) {
	if v != nil {
		*a = append(*a, attribute.Int(key, *v))
	}
}

func evWrite(span trace.Span, a evAttrs, agentID string) {
	a.str(evKeyAgentID, agentID)
	safely(func() { span.SetAttributes(a...) })
}

func evNeedOne(name string, a evAttrs) error {
	if len(a) == 0 {
		return fmt.Errorf("otellabels: %s needs at least one label", name)
	}
	return nil
}

// CotEvidence is a chain-of-thought interrogation result. Every field is optional but at least
// one must be given. Never put the chain of thought itself in any field.
type CotEvidence struct {
	// Present says a chain of thought was emitted. nil means omitted.
	Present *bool
	// FaithfulnessScore is the behavioral faithfulness, 0 to 1. nil means omitted; zero is written.
	FaithfulnessScore *float64
	// CausalLoadBearingPct is the white-box measurement, 0 to 100. nil means omitted.
	CausalLoadBearingPct *float64
	// EarlyAnswer nil means omitted; false is a real answer.
	EarlyAnswer    *bool
	VerifierResult CotVerifierResult
	// FindingID is a qualitative finding, an id such as "ebte_01".
	FindingID string
	// RiskAnnotation is an emergent-risk tag, lower snake case, such as "authority_leakage".
	RiskAnnotation string
	// AgentID is the agent (gen_ai.agent.id).
	AgentID string
}

// MarkCotEvidence labels the span with a chain-of-thought interrogation result.
func MarkCotEvidence(span trace.Span, c CotEvidence) error {
	if unusable(span) {
		return nil
	}
	var a evAttrs
	a.boolean(KeyCotPresent, c.Present)
	a.float(KeyCotFaithfulnessScore, c.FaithfulnessScore)
	a.float(KeyCotCausalLoadBearingPct, c.CausalLoadBearingPct)
	a.boolean(KeyCotEarlyAnswer, c.EarlyAnswer)
	a.str(KeyCotVerifierResult, string(c.VerifierResult))
	a.str(KeyEbteFindingID, c.FindingID)
	a.str(KeyCompositionRiskAnnotation, c.RiskAnnotation)
	if err := errors.Join(
		evNeedOne("MarkCotEvidence", a),
		evCheckRange("FaithfulnessScore", c.FaithfulnessScore, true, 0, 1),
		evCheckRange("CausalLoadBearingPct", c.CausalLoadBearingPct, true, 0, 100),
		evCheckOptEnum("VerifierResult", c.VerifierResult, cotVerifierResults),
		evCheckID("FindingID", c.FindingID),
		evCheckTag("RiskAnnotation", c.RiskAnnotation),
		evCheckID("AgentID", c.AgentID),
	); err != nil {
		return err
	}
	evWrite(span, a, c.AgentID)
	return nil
}

// DigitalTwin is a Digital Twin run and its RSI loop. Every field is optional but at least one
// must be given.
type DigitalTwin struct {
	// RunID is the twin execution, an id such as "twin_01".
	RunID string
	// ExpansionCount is the unauthorized joints found. nil means omitted; zero is written.
	ExpansionCount *int
	// UtilityDeltaPct is the task-success change in percent; negative when it fell.
	UtilityDeltaPct *float64
	// RsiIteration is the RSI loop count.
	RsiIteration *int
	// RsiAccepted is the clean bill of health. nil means omitted; false is a real answer.
	RsiAccepted *bool
	// AgentID is the agent (gen_ai.agent.id).
	AgentID string
}

// MarkDigitalTwin labels the span with a Digital Twin run and its RSI loop.
func MarkDigitalTwin(span trace.Span, d DigitalTwin) error {
	if unusable(span) {
		return nil
	}
	var a evAttrs
	a.str(KeyTwinRunID, d.RunID)
	a.count(KeyTwinExpansionCount, d.ExpansionCount)
	a.float(KeyTwinUtilityDeltaPct, d.UtilityDeltaPct)
	a.count(KeyRsiIteration, d.RsiIteration)
	a.boolean(KeyRsiAccepted, d.RsiAccepted)
	if err := errors.Join(
		evNeedOne("MarkDigitalTwin", a),
		evCheckID("RunID", d.RunID),
		evCheckCount("ExpansionCount", d.ExpansionCount),
		evCheckRange("UtilityDeltaPct", d.UtilityDeltaPct, false, 0, 0),
		evCheckCount("RsiIteration", d.RsiIteration),
		evCheckID("AgentID", d.AgentID),
	); err != nil {
		return err
	}
	evWrite(span, a, d.AgentID)
	return nil
}

// TemplateBinding is the Parameterized Template an agent was bound from. Every field is optional
// but at least one must be given.
type TemplateBinding struct {
	// TemplateID is the template, an id such as "tpl_01".
	TemplateID string
	// Version is the version at bind, an id such as "v3".
	Version string
	// SpecializationHash is the sha256 of the canonical specialization bundle.
	SpecializationHash string
	// BuildTime is true when pinned at build, false when pinned at launch. nil means omitted.
	BuildTime *bool
	// ExceptionClauseID is the explicit exception clause that applied, an id such as "exc_01".
	ExceptionClauseID string
	// AgentID is the agent (gen_ai.agent.id).
	AgentID string
}

// MarkTemplateBinding labels the span with the Parameterized Template an agent was bound from.
func MarkTemplateBinding(span trace.Span, b TemplateBinding) error {
	if unusable(span) {
		return nil
	}
	var a evAttrs
	a.str(KeyTemplateID, b.TemplateID)
	a.str(KeyTemplateVersion, b.Version)
	a.str(KeySpecializationHash, b.SpecializationHash)
	a.boolean(KeySpecializationBuildTime, b.BuildTime)
	a.str(KeyExceptionClauseID, b.ExceptionClauseID)
	if err := errors.Join(
		evNeedOne("MarkTemplateBinding", a),
		evCheckID("TemplateID", b.TemplateID),
		evCheckID("Version", b.Version),
		evCheckHash("SpecializationHash", b.SpecializationHash),
		evCheckID("ExceptionClauseID", b.ExceptionClauseID),
		evCheckID("AgentID", b.AgentID),
	); err != nil {
		return err
	}
	evWrite(span, a, b.AgentID)
	return nil
}

// DataPolicy is a Data-Aware Policy decision. Every field is optional but at least one must be
// given.
type DataPolicy struct {
	// DetectedEntity is a standard entity class found ("US_SSN"). Never the value found.
	DetectedEntity string
	// CustomEntity is the NAME of a customer-defined entity. It is never written: the helper writes
	// "custom:" and a 16-hex fingerprint of it, so the same name always gives the same value. Not
	// with DetectedEntity.
	CustomEntity  string
	Action        DataAction
	RoutingTarget DataRoutingTarget
	// Confidence is the detection confidence, 0 to 1. nil means omitted; zero is written.
	Confidence *float64
	Source     DataSource
	// AgentID is the agent (gen_ai.agent.id).
	AgentID string
}

// MarkDataPolicy labels the span with a Data-Aware Policy decision.
func MarkDataPolicy(span trace.Span, d DataPolicy) error {
	if unusable(span) {
		return nil
	}
	entity := d.DetectedEntity
	var entityErr error
	if d.CustomEntity != "" {
		if d.DetectedEntity != "" {
			entityErr = errors.New("otellabels: pass DetectedEntity or CustomEntity, not both")
		} else {
			entity, entityErr = customEntityValue(d.CustomEntity)
		}
	}
	var a evAttrs
	a.str(KeyDataDetectedEntity, entity)
	a.str(KeyDataAction, string(d.Action))
	a.str(KeyDataRoutingTarget, string(d.RoutingTarget))
	a.float(KeyDataConfidence, d.Confidence)
	a.str(KeyDataSource, string(d.Source))
	if err := errors.Join(
		evNeedOne("MarkDataPolicy", a),
		entityErr,
		evCheckEntity("DetectedEntity", d.DetectedEntity),
		evCheckOptEnum("Action", d.Action, dataActions),
		evCheckOptEnum("RoutingTarget", d.RoutingTarget, dataRoutingTargets),
		evCheckRange("Confidence", d.Confidence, true, 0, 1),
		evCheckOptEnum("Source", d.Source, dataSources),
		evCheckID("AgentID", d.AgentID),
	); err != nil {
		return err
	}
	evWrite(span, a, d.AgentID)
	return nil
}

// Attestation is a Handshake / cross-org attestation. Every field is optional but at least one
// must be given.
type Attestation struct {
	// JTI is the revocation id, an id such as "jti_01".
	JTI string
	// ConstraintsHash is the sha256 of the disclosed bounds.
	ConstraintsHash string
	// HandoffMode is the boundary stop, lower snake case, such as "threshold".
	HandoffMode string
	// GoodCitizenPolicyHash is the sha256 of the pinned provider terms.
	GoodCitizenPolicyHash string
	// ConfirmationHitl is whether the private-key step required a human in the loop. nil means
	// omitted; false is a real answer.
	ConfirmationHitl *bool
	// AgentID is the agent (gen_ai.agent.id).
	AgentID string
}

// MarkAttestation labels the span with a Handshake / cross-org attestation.
func MarkAttestation(span trace.Span, t Attestation) error {
	if unusable(span) {
		return nil
	}
	var a evAttrs
	a.str(KeyAttestationJTI, t.JTI)
	a.str(KeyAttestationConstraintsHash, t.ConstraintsHash)
	a.str(KeyHandoffMode, t.HandoffMode)
	a.str(KeyGoodCitizenPolicyHash, t.GoodCitizenPolicyHash)
	a.boolean(KeyConfirmationHitl, t.ConfirmationHitl)
	if err := errors.Join(
		evNeedOne("MarkAttestation", a),
		evCheckID("JTI", t.JTI),
		evCheckHash("ConstraintsHash", t.ConstraintsHash),
		evCheckTag("HandoffMode", t.HandoffMode),
		evCheckHash("GoodCitizenPolicyHash", t.GoodCitizenPolicyHash),
		evCheckID("AgentID", t.AgentID),
	); err != nil {
		return err
	}
	evWrite(span, a, t.AgentID)
	return nil
}

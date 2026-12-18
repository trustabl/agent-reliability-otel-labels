package otellabels

// Labelling a tool call with the decision an enforcement point made about it.
//
// The OWASP ACS Guardian answers each tool call with a trustabl_constraint
// object. The host owns the execute_tool span, so the host copies that object
// onto it here. Nothing is decided in this library: it only refuses to write a
// value it does not recognise.

import (
	"slices"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// ReasonGuardianUnreachable is the trustabl.constraint.reason_code a host
// writes itself when it asked the Guardian and got no answer, so it refused the
// call. The Guardian never sends it: there was no answer to carry it. Pass it
// to MarkConstraint with decision "deny" so a rule can tell an outage from a
// policy denial. Added in spec 1.7.
const ReasonGuardianUnreachable = "GUARDIAN_UNREACHABLE"

// ErrorTypeGuardianUnreachable is the error.type MarkGuardianUnreachable writes.
const ErrorTypeGuardianUnreachable = "guardian_unreachable"

// keyErrorType is OpenTelemetry's error.type, not a trustabl.* key.
const keyErrorType = "error.type"

// constraintValues lists the keys MarkConstraint copies and the values each may
// hold. Anything else in an answer is left behind.
var constraintValues = []struct {
	key     string
	allowed []string
}{
	{KeyConstraintDecision, constraintDecisions},
	{KeyConstraintKind, constraintKinds},
	{KeyConstraintReasonCode, constraintReasonCodes},
}

// MarkConstraint copies the trustabl_constraint object from a Guardian's answer
// onto one execute_tool span.
//
// labels is that object as decoded from JSON. Each key is copied only when its
// value is a string the attribute spec defines; every other key and value is
// dropped, never reported, because the answer comes from another process at run
// time and a workload must not fail on it.
//
// Nothing is written when there is no valid decision (a kind or reason without
// its decision is half a claim), or when the span already carries a decision
// (one decision per span: mixing two answers would describe a decision nobody
// made). A missing kind stays missing: it means no check examined the call,
// and a rule reads exactly that.
//
// trustabl.constraint.data_class may be one class or a list of them; it is
// written as a sorted list of the classes the spec defines, each once, and left
// off when none is.
func MarkConstraint(span trace.Span, labels map[string]any) {
	if unusable(span) || len(labels) == 0 {
		return
	}
	if _, found, _ := existing(span, KeyConstraintDecision); found {
		return
	}
	attrs := make([]attribute.KeyValue, 0, len(constraintValues))
	for _, c := range constraintValues {
		if v, ok := labels[c.key].(string); ok && slices.Contains(c.allowed, v) {
			attrs = append(attrs, attribute.String(c.key, v))
		}
	}
	if len(attrs) == 0 || attrs[0].Key != KeyConstraintDecision {
		return
	}
	if classes := dataClasses(labels[KeyConstraintDataClass]); len(classes) > 0 {
		attrs = append(attrs, attribute.StringSlice(KeyConstraintDataClass, classes))
	}
	safely(func() { span.SetAttributes(attrs...) })
}

// MarkGuardianUnreachable labels a tool call the host refused because it asked the Guardian and got no
// answer (OWASP ACS on_decision_failure: deny). It writes
// trustabl.constraint.decision "deny" and reason_code GUARDIAN_UNREACHABLE, so
// the rules count an outage apart from a policy denial, and OpenTelemetry's
// error.type "guardian_unreachable" when the span has none and its attributes
// can be read (error.type is OTel's key, so one already there is never
// overwritten). The cause of the failure is not written: a timeout or
// connection message can name a host. Nothing is written when the span already
// carries a decision.
func MarkGuardianUnreachable(span trace.Span) {
	if unusable(span) {
		return
	}
	if _, found, _ := existing(span, KeyConstraintDecision); found {
		return
	}
	MarkConstraint(span, map[string]any{
		KeyConstraintDecision:   "deny",
		KeyConstraintReasonCode: ReasonGuardianUnreachable,
	})
	if _, found, readable := existing(span, keyErrorType); readable && !found {
		safely(func() { span.SetAttributes(attribute.String(keyErrorType, ErrorTypeGuardianUnreachable)) })
	}
}

// dataClasses reads the data class from an answer: a string or a list of
// strings, as JSON decodes it. It keeps the classes the spec defines, each once,
// sorted, so one set of classes is always written the same way.
func dataClasses(v any) []string {
	var in []string
	switch x := v.(type) {
	case string:
		in = []string{x}
	case []string:
		in = x
	case []any:
		for _, e := range x {
			if s, ok := e.(string); ok {
				in = append(in, s)
			}
		}
	}
	var out []string
	for _, c := range in {
		if slices.Contains(constraintDataClasses, c) && !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	slices.Sort(out)
	return out
}

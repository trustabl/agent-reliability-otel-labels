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
	safely(func() { span.SetAttributes(attrs...) })
}

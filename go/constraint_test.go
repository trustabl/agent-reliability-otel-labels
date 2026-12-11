package otellabels

// Port of python/tests/test_constraint.py.

import (
	"testing"

	"go.opentelemetry.io/otel/trace"
)

var constraintKeys = []string{KeyConstraintDecision, KeyConstraintKind, KeyConstraintReasonCode}

// constraintOn marks one span with each answer in turn and returns the
// constraint keys it ended with.
func constraintOn(t *testing.T, answers ...map[string]any) map[string]string {
	t.Helper()
	tracer, exporter := tracing(t)
	withSpan(tracer, "execute_tool", func(span trace.Span) {
		for _, a := range answers {
			MarkConstraint(span, a)
		}
	})
	got := attrs(finished(t, exporter).Attributes)
	out := map[string]string{}
	for _, k := range constraintKeys {
		if v, ok := got[k]; ok {
			out[k] = v.AsString()
		}
	}
	return out
}

func wantConstraint(t *testing.T, got, want map[string]string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
}

func TestMarkConstraintCopiesAGuardAnswer(t *testing.T) {
	got := constraintOn(t, map[string]any{
		KeyConstraintDecision:   "deny",
		KeyConstraintKind:       "sandbox",
		KeyConstraintReasonCode: "GRANT_MISSING",
	})
	wantConstraint(t, got, map[string]string{
		KeyConstraintDecision:   "deny",
		KeyConstraintKind:       "sandbox",
		KeyConstraintReasonCode: "GRANT_MISSING",
	})
}

func TestAMissingKindStaysMissing(t *testing.T) {
	got := constraintOn(t, map[string]any{KeyConstraintDecision: "allow"})
	wantConstraint(t, got, map[string]string{KeyConstraintDecision: "allow"})
}

func TestUnknownKeysAndValuesAreDropped(t *testing.T) {
	got := constraintOn(t, map[string]any{
		KeyConstraintDecision:            "approve",
		KeyConstraintKind:                "garbage",
		KeyConstraintReasonCode:          7,
		"trustabl.constraint.binding_id": "b-1",
	})
	wantConstraint(t, got, map[string]string{KeyConstraintDecision: "approve"})
}

func TestNoDecisionWritesNothing(t *testing.T) {
	got := constraintOn(t,
		map[string]any{KeyConstraintKind: "tool_class", KeyConstraintReasonCode: "CEILING"},
		map[string]any{KeyConstraintDecision: "block"},
	)
	wantConstraint(t, got, map[string]string{})
}

func TestAnEarlierDecisionStands(t *testing.T) {
	got := constraintOn(t,
		map[string]any{KeyConstraintDecision: "allow", KeyConstraintKind: "tool_class"},
		map[string]any{KeyConstraintDecision: "deny", KeyConstraintKind: "sandbox", KeyConstraintReasonCode: "GRANT_MISSING"},
	)
	wantConstraint(t, got, map[string]string{KeyConstraintDecision: "allow", KeyConstraintKind: "tool_class"})
}

func TestNoLabelsIsANoOp(t *testing.T) {
	got := constraintOn(t, nil, map[string]any{})
	wantConstraint(t, got, map[string]string{})
}

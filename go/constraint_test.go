package otellabels

// Port of python/tests/test_constraint.py.

import (
	"slices"
	"testing"

	"go.opentelemetry.io/otel/attribute"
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

// dataClassOn marks one span with each answer in turn and returns the data
// class it ended with, and whether it was written at all.
func dataClassOn(t *testing.T, answers ...map[string]any) ([]string, bool) {
	t.Helper()
	tracer, exporter := tracing(t)
	withSpan(tracer, "execute_tool", func(span trace.Span) {
		for _, a := range answers {
			MarkConstraint(span, a)
		}
	})
	v, ok := attrs(finished(t, exporter).Attributes)[KeyConstraintDataClass]
	if !ok {
		return nil, false
	}
	return v.AsStringSlice(), true
}

func TestTheDataClassIsCopiedAsASortedList(t *testing.T) {
	got, ok := dataClassOn(t, map[string]any{
		KeyConstraintDecision:  "deny",
		KeyConstraintDataClass: []any{"pii", "financial", "pii"},
	})
	if want := []string{"financial", "pii"}; !ok || !slices.Equal(got, want) {
		t.Errorf("data_class = %v (written %v), want %v", got, ok, want)
	}
}

func TestOneDataClassMayBeAString(t *testing.T) {
	got, ok := dataClassOn(t, map[string]any{KeyConstraintDecision: "allow", KeyConstraintDataClass: "phi"})
	if want := []string{"phi"}; !ok || !slices.Equal(got, want) {
		t.Errorf("data_class = %v (written %v), want %v", got, ok, want)
	}
}

func TestUnknownDataClassesAreDropped(t *testing.T) {
	got, ok := dataClassOn(t, map[string]any{
		KeyConstraintDecision:  "deny",
		KeyConstraintDataClass: []any{"phi_hipaa", 7, "payment_card"},
	})
	if want := []string{"payment_card"}; !ok || !slices.Equal(got, want) {
		t.Errorf("data_class = %v (written %v), want %v", got, ok, want)
	}
	if got, ok := dataClassOn(t, map[string]any{KeyConstraintDecision: "deny", KeyConstraintDataClass: []any{"secrets"}}); ok {
		t.Errorf("data_class = %v, want it left off", got)
	}
}

func TestADataClassWithoutADecisionIsNotWritten(t *testing.T) {
	if got, ok := dataClassOn(t, map[string]any{KeyConstraintDataClass: "pii"}); ok {
		t.Errorf("data_class = %v, want it left off", got)
	}
}

func TestAHostMayRecordThatTheGuardianWasUnreachable(t *testing.T) {
	got := constraintOn(t, map[string]any{
		KeyConstraintDecision:   "deny",
		KeyConstraintReasonCode: ReasonGuardianUnreachable,
	})
	wantConstraint(t, got, map[string]string{
		KeyConstraintDecision:   "deny",
		KeyConstraintReasonCode: "GUARDIAN_UNREACHABLE",
	})
}

// unreachableOn runs before(span), then MarkGuardianUnreachable, and returns
// the span's attributes as strings.
func unreachableOn(t *testing.T, before func(trace.Span)) map[string]string {
	t.Helper()
	tracer, exporter := tracing(t)
	withSpan(tracer, "execute_tool", func(span trace.Span) {
		if before != nil {
			before(span)
		}
		MarkGuardianUnreachable(span)
	})
	out := map[string]string{}
	for k, v := range attrs(finished(t, exporter).Attributes) {
		out[k] = v.AsString()
	}
	return out
}

func TestMarkGuardianUnreachableWritesADenyWithItsReasonAndErrorType(t *testing.T) {
	wantConstraint(t, unreachableOn(t, nil), map[string]string{
		KeyConstraintDecision:   "deny",
		KeyConstraintReasonCode: "GUARDIAN_UNREACHABLE",
		"error.type":            "guardian_unreachable",
	})
}

func TestMarkGuardianUnreachableKeepsAnEarlierDecision(t *testing.T) {
	got := unreachableOn(t, func(s trace.Span) {
		MarkConstraint(s, map[string]any{KeyConstraintDecision: "allow"})
	})
	wantConstraint(t, got, map[string]string{KeyConstraintDecision: "allow"})
}

func TestMarkGuardianUnreachableKeepsAnExistingErrorType(t *testing.T) {
	got := unreachableOn(t, func(s trace.Span) {
		s.SetAttributes(attribute.String("error.type", "timeout"))
	})
	wantConstraint(t, got, map[string]string{
		KeyConstraintDecision:   "deny",
		KeyConstraintReasonCode: "GUARDIAN_UNREACHABLE",
		"error.type":            "timeout",
	})
}

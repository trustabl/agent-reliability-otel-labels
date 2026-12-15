package otellabels

// Company Policy, Budget, Spending, Catalog and Obligation labels. Mirrors
// python/tests/test_governance_labels.py: ids, hashes and enums only, bad input
// rejected before anything is written, no-op without a recording span, enums
// pinned to spec/keys.json.

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

func govBool(b bool) *bool        { return &b }
func govFloat(f float64) *float64 { return &f }
func govInt(n int) *int           { return &n }

const govSecret = "patient Jane Doe, SSN 123-45-6789"

var govHash = strings.Repeat("ab", 32)

func TestCompanyPolicyLabels(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "policy_check", func(span trace.Span) {
		err := MarkCompanyPolicy(span, CompanyPolicy{Version: "v12", Hash: govHash,
			RuleID: "data.copy_out_forbidden", Enforcement: EnforceBlock, Stage: StageProduction,
			GraceRemainingDays: govInt(0), WaiverID: "wvr_01", SecurityRule: govBool(false),
			AgentID: "agent-7"})
		if err != nil {
			t.Fatal(err)
		}
	})
	a := attrs(finished(t, exporter).Attributes)
	if a[KeyCompanyPolicyVersion].AsString() != "v12" || a[KeyCompanyPolicyHash].AsString() != govHash ||
		a[KeyCompanyPolicyRuleID].AsString() != "data.copy_out_forbidden" ||
		a[KeyCompanyPolicyEnforcement].AsString() != "block" ||
		a[KeyCompanyPolicyStage].AsString() != "production" ||
		a[KeyCompanyPolicyWaiverID].AsString() != "wvr_01" ||
		a["gen_ai.agent.id"].AsString() != "agent-7" {
		t.Errorf("wrong company policy keys: %v", a)
	}
	if v, ok := a[KeyCompanyPolicyGraceRemainingDays]; !ok || v.AsInt64() != 0 {
		t.Error("grace_remaining_days=0 was not written as 0")
	}
	if v, ok := a[KeyCompanyPolicySecurityRule]; !ok || v.AsBool() {
		t.Error("security_rule=false was not written as false")
	}
}

func TestCompanyPolicyOmitsWhatWasNotGiven(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "policy_check", func(span trace.Span) {
		_ = MarkCompanyPolicy(span, CompanyPolicy{Version: "v12"})
	})
	a := attrs(finished(t, exporter).Attributes)
	if len(a) != 1 || a[KeyCompanyPolicyVersion].AsString() != "v12" {
		t.Errorf("only the version should be written: %v", a)
	}
}

func TestBudgetLabels(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "budget", func(span trace.Span) {
		err := MarkBudget(span, Budget{PackID: "customer-facing-v3", Meter: MeterMoney,
			RemainingPct: govFloat(0), Response: ResponsePauseHitl, AgentID: "agent-7"})
		if err != nil {
			t.Fatal(err)
		}
	})
	a := attrs(finished(t, exporter).Attributes)
	if a[KeyBudgetPackID].AsString() != "customer-facing-v3" || a[KeyBudgetMeter].AsString() != "money" ||
		a[KeyBudgetResponse].AsString() != "pause_hitl" || a["gen_ai.agent.id"].AsString() != "agent-7" {
		t.Errorf("wrong budget keys: %v", a)
	}
	if v, ok := a[KeyBudgetRemainingPct]; !ok || v.AsFloat64() != 0 {
		t.Error("remaining_pct=0 was not written as 0")
	}
}

func TestSpendLabels(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "spend", func(span trace.Span) {
		err := MarkSpend(span, Spend{ReservationID: "rsv_01", FunctionTag: "airline",
			WalletDelta: govFloat(0.8), HitlRequired: govBool(true), SlushAllocated: govFloat(5),
			ResidualReturned: govFloat(0)})
		if err != nil {
			t.Fatal(err)
		}
	})
	a := attrs(finished(t, exporter).Attributes)
	if a[KeySpendReservationID].AsString() != "rsv_01" || a[KeySpendFunctionTag].AsString() != "airline" ||
		a[KeySpendWalletDelta].AsFloat64() != 0.8 || !a[KeySpendHitlRequired].AsBool() ||
		a[KeySpendSlushAllocated].AsFloat64() != 5 {
		t.Errorf("wrong spend keys: %v", a)
	}
	if v, ok := a[KeySpendResidualReturned]; !ok || v.AsFloat64() != 0 {
		t.Error("residual_returned=0 was not written as 0")
	}
}

func TestCatalogLaunchLabels(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "launch", func(span trace.Span) {
		err := MarkCatalogLaunch(span, CatalogLaunch{EntryID: "cat_01", PinnedVersion: "v7",
			GrantType: GrantRole, LaunchResult: LaunchFailed, BreakGlass: govBool(false),
			ChiefOfStaff: govBool(true), AgentID: "agent-7"})
		if err != nil {
			t.Fatal(err)
		}
	})
	a := attrs(finished(t, exporter).Attributes)
	if a[KeyCatalogEntryID].AsString() != "cat_01" || a[KeyCatalogPinnedVersion].AsString() != "v7" ||
		a[KeyCatalogGrantType].AsString() != "role" || a[KeyCatalogLaunchResult].AsString() != "failed" ||
		!a[KeyCatalogChiefOfStaff].AsBool() {
		t.Errorf("wrong catalog keys: %v", a)
	}
	if v, ok := a[KeyCatalogBreakGlass]; !ok || v.AsBool() {
		t.Error("break_glass=false was not written as false")
	}
}

func TestObligationLabels(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "obligation", func(span trace.Span) {
		err := MarkObligation(span, ObligationState{ObligationID: "obl_01", Status: ObligationFulfilled,
			Trigger: TriggerOtelRule, Blocking: govBool(false), EvidenceHash: govHash, AgentID: "agent-7"})
		if err != nil {
			t.Fatal(err)
		}
	})
	a := attrs(finished(t, exporter).Attributes)
	if a[KeyObligationID].AsString() != "obl_01" || a[KeyObligationStatus].AsString() != "fulfilled" ||
		a[KeyObligationTrigger].AsString() != "otel_rule" || a[KeyObligationEvidenceHash].AsString() != govHash {
		t.Errorf("wrong obligation keys: %v", a)
	}
	if v, ok := a[KeyObligationBlocking]; !ok || v.AsBool() {
		t.Error("blocking=false was not written as false")
	}
	for _, k := range []string{KeyObligationProtection, KeyObligationPath} {
		if _, ok := a[k]; ok {
			t.Errorf("%s written though not given", k)
		}
	}
}

func TestObligationProtectionAndPathLabels(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "execute_tool upload", func(span trace.Span) {
		err := MarkObligation(span, ObligationState{ObligationID: "obl_scan_01", Status: ObligationPending,
			Protection: ProtectionScan, Path: PathSubstitute})
		if err != nil {
			t.Fatal(err)
		}
	})
	a := attrs(finished(t, exporter).Attributes)
	if a[KeyObligationProtection].AsString() != "scan" || a[KeyObligationPath].AsString() != "substitute" ||
		a[KeyObligationStatus].AsString() != "pending" {
		t.Errorf("wrong obligation keys: %v", a)
	}
}

// obligationTwoCalls marks one span twice with the same obligation id.
func obligationTwoCalls(t *testing.T, first, second ObligationState) map[string]attribute.Value {
	t.Helper()
	tracer, exporter := tracing(t)
	withSpan(tracer, "execute_tool upload", func(span trace.Span) {
		for _, o := range []ObligationState{first, second} {
			o.ObligationID = "obl_scan_01"
			if err := MarkObligation(span, o); err != nil {
				t.Fatal(err)
			}
		}
	})
	return attrs(finished(t, exporter).Attributes)
}

func TestARepeatObligationCallKeepsTheRiskiestPath(t *testing.T) {
	for _, c := range []struct{ first, second, kept ObligationPath }{
		{PathSubstitute, PathPlanned, PathSubstitute},
		{PathSubstitute, PathUnknown, PathSubstitute},
		{PathSubstitute, "", PathSubstitute},
		{PathUnknown, PathPlanned, PathUnknown},
		{PathPlanned, PathUnknown, PathUnknown},
		{PathPlanned, PathSubstitute, PathSubstitute},
	} {
		a := obligationTwoCalls(t, ObligationState{Status: ObligationPending, Path: c.first},
			ObligationState{Status: ObligationPending, Path: c.second})
		if got := a[KeyObligationPath].AsString(); got != string(c.kept) {
			t.Errorf("%q then %q: path %q, want %q", c.first, c.second, got, c.kept)
		}
	}
}

func TestAFulfilledCallAfterARecordedPathIsWrittenAsGiven(t *testing.T) {
	// Only path is merged: status and EvidenceHash are written as given.
	a := obligationTwoCalls(t,
		ObligationState{Status: ObligationPending, Protection: ProtectionScan, Path: PathSubstitute},
		ObligationState{Status: ObligationFulfilled, EvidenceHash: govHash})
	if a[KeyObligationStatus].AsString() != "fulfilled" || a[KeyObligationEvidenceHash].AsString() != govHash ||
		a[KeyObligationPath].AsString() != "substitute" {
		t.Errorf("not written as given with the riskiest path: %v", a)
	}
}

func TestStatusIsLastCallWinsEvenWithARecordedPath(t *testing.T) {
	for _, c := range []struct{ first, second ObligationStatus }{
		{ObligationTimedOut, ObligationPending},
		{ObligationPending, ObligationTimedOut},
		{ObligationFulfilled, ObligationPending},
		{ObligationTimedOut, ObligationFulfilled},
	} {
		a := obligationTwoCalls(t, ObligationState{Status: c.first, Path: PathPlanned},
			ObligationState{Status: c.second})
		if got := a[KeyObligationStatus].AsString(); got != string(c.second) {
			t.Errorf("%q then %q: status %q, want %q", c.first, c.second, got, c.second)
		}
	}
}

func TestADifferentObligationOnTheSpanTakesItsOwnPath(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "execute_tool upload", func(span trace.Span) {
		for _, o := range []ObligationState{
			{ObligationID: "obl_A", Status: ObligationPending, Path: PathSubstitute},
			{ObligationID: "obl_B", Status: ObligationPending, Path: PathPlanned},
		} {
			if err := MarkObligation(span, o); err != nil {
				t.Fatal(err)
			}
		}
	})
	a := attrs(finished(t, exporter).Attributes)
	if a[KeyObligationID].AsString() != "obl_B" || a[KeyObligationPath].AsString() != "planned" {
		t.Errorf("obl_B did not take its own path: %v", a)
	}
}

func TestWithoutARecordedPathARepeatObligationCallIsWrittenAsGiven(t *testing.T) {
	// Lifecycle spans keep the existing behaviour: the last call wins.
	a := obligationTwoCalls(t, ObligationState{Status: ObligationPending},
		ObligationState{Status: ObligationFulfilled, EvidenceHash: govHash, Protection: ProtectionScan,
			Path: PathPlanned})
	if a[KeyObligationStatus].AsString() != "fulfilled" || a[KeyObligationEvidenceHash].AsString() != govHash ||
		a[KeyObligationPath].AsString() != "planned" {
		t.Errorf("second call not written as given: %v", a)
	}
}

func TestARecordedObligationIdOrPathOfTheWrongTypeIsIgnored(t *testing.T) {
	// A recorded value that is not a known string counts as absent, and a
	// recorded id that is not a string is no match: the given path is written.
	id := attribute.String(KeyObligationID, "obl_scan_01")
	for name, earlier := range map[string][]attribute.KeyValue{
		"path slice":   {id, attribute.StringSlice(KeyObligationPath, []string{"substitute"})},
		"path int":     {id, attribute.Int(KeyObligationPath, 5)},
		"path unknown": {id, attribute.String(KeyObligationPath, "detour")},
		"id int":       {attribute.Int(KeyObligationID, 1), attribute.String(KeyObligationPath, "substitute")},
		"id slice": {attribute.StringSlice(KeyObligationID, []string{"obl_scan_01"}),
			attribute.String(KeyObligationPath, "substitute")},
	} {
		tracer, exporter := tracing(t)
		withSpan(tracer, "execute_tool upload", func(span trace.Span) {
			span.SetAttributes(earlier...)
			err := MarkObligation(span, ObligationState{ObligationID: "obl_scan_01", Status: ObligationPending,
				Path: PathPlanned})
			if err != nil {
				t.Fatal(err)
			}
		})
		if got := attrs(finished(t, exporter).Attributes)[KeyObligationPath].AsString(); got != "planned" {
			t.Errorf("%s: path %q, want the given planned", name, got)
		}
	}
}

func TestAnExplicitNullProtectionOrPathIsNotWritten(t *testing.T) {
	// Go's "" is the null of the other SDKs.
	tracer, exporter := tracing(t)
	withSpan(tracer, "execute_tool upload", func(span trace.Span) {
		err := MarkObligation(span, ObligationState{ObligationID: "obl_scan_01", Status: ObligationPending,
			Protection: "", Path: ""})
		if err != nil {
			t.Fatal(err)
		}
	})
	a := attrs(finished(t, exporter).Attributes)
	for _, k := range []string{KeyObligationProtection, KeyObligationPath} {
		if _, ok := a[k]; ok {
			t.Errorf("%s written though empty", k)
		}
	}
}

func TestAnUnreadableSpanTakesEachObligationCallAsGiven(t *testing.T) {
	// A limit, not a goal: with nothing to merge with, a later call overwrites.
	span := newOpaqueSpan()
	for _, o := range []ObligationState{
		{ObligationID: "obl_scan_01", Status: ObligationPending, Path: PathSubstitute},
		{ObligationID: "obl_scan_01", Status: ObligationFulfilled, Path: PathPlanned},
	} {
		if err := MarkObligation(span, o); err != nil {
			t.Fatal(err)
		}
	}
	if span.written[KeyObligationStatus].AsString() != "fulfilled" || span.written[KeyObligationPath].AsString() != "planned" {
		t.Errorf("written = %v, want the second call as given", span.written)
	}
}

func TestObligationPathIsANoOpOnANonRecordingSpanEvenWithBadInput(t *testing.T) {
	span := &attrSpySpan{}
	err := MarkObligation(span, ObligationState{ObligationID: "obl_scan_01", Status: ObligationPending,
		Protection: "virus", Path: "detour"})
	if err != nil {
		t.Error(err)
	}
	if len(span.written) != 0 {
		t.Errorf("attributes written: %v", span.written)
	}
}

func TestEvidenceHashNeedsAFulfilledObligation(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "obligation", func(span trace.Span) {
		err := MarkObligation(span, ObligationState{ObligationID: "obl_01", Status: ObligationPending,
			EvidenceHash: govHash})
		if err == nil {
			t.Error("evidence_hash on a pending obligation was accepted")
		}
	})
	if n := len(finished(t, exporter).Attributes); n != 0 {
		t.Errorf("%d attributes written on a rejected call", n)
	}
}

func govCalls() map[string]func(trace.Span) error {
	return map[string]func(trace.Span) error{
		"company_policy": func(s trace.Span) error {
			return MarkCompanyPolicy(s, CompanyPolicy{Version: "v12", AgentID: govSecret})
		},
		"budget": func(s trace.Span) error { return MarkBudget(s, Budget{PackID: "p1", AgentID: govSecret}) },
		"spend": func(s trace.Span) error {
			return MarkSpend(s, Spend{ReservationID: "rsv_01", AgentID: govSecret})
		},
		"catalog": func(s trace.Span) error {
			return MarkCatalogLaunch(s, CatalogLaunch{EntryID: "cat_01", AgentID: govSecret})
		},
		"obligation": func(s trace.Span) error {
			return MarkObligation(s, ObligationState{ObligationID: "obl_01", Status: ObligationPending, AgentID: govSecret})
		},
	}
}

func TestHelpersNoOpWithoutARecordingSpan(t *testing.T) {
	for name, call := range govCalls() {
		if err := call(nil); err != nil {
			t.Errorf("%s: nil span returned %v", name, err)
		}
		if err := call(noop.Span{}); err != nil {
			t.Errorf("%s: non-recording span returned %v", name, err)
		}
	}
}

func TestBadInputIsNotRaisedWhenTracingIsOff(t *testing.T) {
	// govCalls carries a bad agent id; a workload with tracing off must not see it.
	for name, call := range govCalls() {
		if err := call(noop.Span{}); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestBadInputIsRejectedAndWritesNothing(t *testing.T) {
	nan, inf := math.NaN(), math.Inf(1)
	bad := map[string]func(trace.Span) error{
		"hash short":     func(s trace.Span) error { return MarkCompanyPolicy(s, CompanyPolicy{Hash: "abc"}) },
		"hash upper":     func(s trace.Span) error { return MarkCompanyPolicy(s, CompanyPolicy{Hash: strings.ToUpper(govHash)}) },
		"enforcement":    func(s trace.Span) error { return MarkCompanyPolicy(s, CompanyPolicy{Enforcement: "hard"}) },
		"stage":          func(s trace.Span) error { return MarkCompanyPolicy(s, CompanyPolicy{Stage: "prod"}) },
		"grace negative": func(s trace.Span) error { return MarkCompanyPolicy(s, CompanyPolicy{GraceRemainingDays: govInt(-1)}) },
		"rule id":        func(s trace.Span) error { return MarkCompanyPolicy(s, CompanyPolicy{RuleID: govSecret}) },
		"version long":   func(s trace.Span) error { return MarkCompanyPolicy(s, CompanyPolicy{Version: strings.Repeat("v", 65)}) },
		"policy empty":   func(s trace.Span) error { return MarkCompanyPolicy(s, CompanyPolicy{}) },
		"meter":          func(s trace.Span) error { return MarkBudget(s, Budget{Meter: "cpu"}) },
		"response":       func(s trace.Span) error { return MarkBudget(s, Budget{Response: "kill"}) },
		"pct negative":   func(s trace.Span) error { return MarkBudget(s, Budget{RemainingPct: govFloat(-1)}) },
		"pct over":       func(s trace.Span) error { return MarkBudget(s, Budget{RemainingPct: govFloat(101)}) },
		"pct nan":        func(s trace.Span) error { return MarkBudget(s, Budget{RemainingPct: &nan}) },
		"budget empty":   func(s trace.Span) error { return MarkBudget(s, Budget{}) },
		"delta inf":      func(s trace.Span) error { return MarkSpend(s, Spend{WalletDelta: &inf}) },
		"slush negative": func(s trace.Span) error { return MarkSpend(s, Spend{SlushAllocated: govFloat(-5)}) },
		"tag content":    func(s trace.Span) error { return MarkSpend(s, Spend{FunctionTag: govSecret}) },
		"spend empty":    func(s trace.Span) error { return MarkSpend(s, Spend{}) },
		"grant": func(s trace.Span) error {
			return MarkCatalogLaunch(s, CatalogLaunch{EntryID: "c", GrantType: "everyone"})
		},
		"launch result": func(s trace.Span) error { return MarkCatalogLaunch(s, CatalogLaunch{EntryID: "c", LaunchResult: "ok"}) },
		"entry empty":   func(s trace.Span) error { return MarkCatalogLaunch(s, CatalogLaunch{}) },
		"status":        func(s trace.Span) error { return MarkObligation(s, ObligationState{ObligationID: "o", Status: "open"}) },
		"status empty":  func(s trace.Span) error { return MarkObligation(s, ObligationState{ObligationID: "o"}) },
		"trigger": func(s trace.Span) error {
			return MarkObligation(s, ObligationState{ObligationID: "o", Status: ObligationPending, Trigger: "x"})
		},
		"obligation id": func(s trace.Span) error {
			return MarkObligation(s, ObligationState{ObligationID: govSecret, Status: ObligationPending})
		},
		"bad evidence": func(s trace.Span) error {
			return MarkObligation(s, ObligationState{ObligationID: "o", Status: ObligationFulfilled, EvidenceHash: "x"})
		},
		// Go's types rule out a list, a map or a bool; "" means not given.
		"protection": func(s trace.Span) error {
			return MarkObligation(s, ObligationState{ObligationID: "o", Status: ObligationPending, Protection: "virus"})
		},
		"path": func(s trace.Span) error {
			return MarkObligation(s, ObligationState{ObligationID: "o", Status: ObligationPending, Path: "detour"})
		},
	}
	for name, call := range bad {
		tracer, exporter := tracing(t)
		withSpan(tracer, "x", func(span trace.Span) {
			if err := call(span); err == nil {
				t.Errorf("%s: bad input accepted", name)
			}
		})
		if n := len(finished(t, exporter).Attributes); n != 0 {
			t.Errorf("%s: %d attributes written on a rejected call", name, n)
		}
	}
}

func TestNoContentReachesASpan(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "x", func(span trace.Span) {
		_ = MarkCompanyPolicy(span, CompanyPolicy{RuleID: govSecret})
		_ = MarkSpend(span, Spend{FunctionTag: govSecret})
		_ = MarkCatalogLaunch(span, CatalogLaunch{EntryID: govSecret})
		_ = MarkObligation(span, ObligationState{ObligationID: govSecret, Status: ObligationPending})
	})
	if s := everythingWritten(finished(t, exporter)); strings.Contains(s, "Jane Doe") {
		t.Errorf("content reached a span: %s", s)
	}
}

func govManifest(t *testing.T) map[string]json.RawMessage {
	t.Helper()
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestGovernanceEnumsMatchTheManifest(t *testing.T) {
	var enums map[string][]string
	if err := json.Unmarshal(govManifest(t)["enums"], &enums); err != nil {
		t.Fatal(err)
	}
	check := func(name string, got []string) {
		want := slices.Clone(enums[name])
		got = slices.Clone(got)
		slices.Sort(want)
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("%s = %v, manifest has %v", name, got, want)
		}
	}
	check("company_policy_enforcement", sortedStrings(companyPolicyEnforcements))
	check("company_policy_stage", sortedStrings(companyPolicyStages))
	check("budget_meter", sortedStrings(budgetMeters))
	check("budget_response", sortedStrings(budgetResponses))
	check("catalog_grant_type", sortedStrings(catalogGrantTypes))
	check("catalog_launch_result", sortedStrings(catalogLaunchResults))
	check("obligation_status", sortedStrings(obligationStatuses))
	check("obligation_trigger", sortedStrings(obligationTriggers))
	check("obligation_protection", sortedStrings(obligationProtections))
	check("obligation_path", sortedStrings(obligationPaths))
}

func TestFeatureGroupsInTheManifestMatchTheKeysModule(t *testing.T) {
	var group map[string]json.RawMessage
	if err := json.Unmarshal(govManifest(t)["feature_labels_b"], &group); err != nil {
		t.Fatal(err)
	}
	var attrsList []string
	if err := json.Unmarshal(govManifest(t)["attributes"], &attrsList); err != nil {
		t.Fatal(err)
	}
	defined := definedStrings(t)
	for _, name := range []string{"company_policy", "budget", "spend", "catalog", "obligation"} {
		var names []string
		if err := json.Unmarshal(group[name], &names); err != nil {
			t.Fatal(err)
		}
		for _, n := range names {
			if !slices.Contains(attrsList, n) || !slices.Contains(defined, n) {
				t.Errorf("%s: %s is not in both the manifest attributes and keys.go", name, n)
			}
		}
	}
}

func TestTheObligationPathGroupIsInTheManifestAndTheKeysModule(t *testing.T) {
	var group struct {
		Attributes []string `json:"attributes"`
	}
	if err := json.Unmarshal(govManifest(t)["obligation_path"], &group); err != nil {
		t.Fatal(err)
	}
	var attrsList []string
	if err := json.Unmarshal(govManifest(t)["attributes"], &attrsList); err != nil {
		t.Fatal(err)
	}
	want := []string{"trustabl.obligation.path", "trustabl.obligation.protection"}
	if got := slices.Sorted(slices.Values(group.Attributes)); !slices.Equal(got, want) {
		t.Errorf("obligation_path group = %v, want %v", got, want)
	}
	defined := definedStrings(t)
	for _, n := range group.Attributes {
		if !slices.Contains(attrsList, n) || !slices.Contains(defined, n) {
			t.Errorf("obligation_path: %s is not in both the manifest attributes and keys.go", n)
		}
	}
}

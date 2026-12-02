package otellabels

// Agentic Identity, Admitter, Bound Estate, Collaboration and Intent labels. Mirrors
// python/tests/test_estate_labels.py: ids, hashes and enums only, bad input rejected before
// anything is written, no-op without a recording span, no key reserved for another producer, enums
// pinned to spec/keys.json.

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

func estBool(b bool) *bool  { return &b }
func estInt(n int64) *int64 { return &n }

const estSecret = "patient Jane Doe, SSN 123-45-6789"

var estHash = strings.Repeat("ab", 32)

func TestEstateIdentityLabels(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "delegate", func(span trace.Span) {
		err := MarkIdentity(span, Identity{DelegatorID: "00u1abc", SnapshotMintedAt: estInt(1764374400),
			SnapshotHash: estHash, BindingKind: BindingKindOktaUser, ChildWithinParent: estBool(false),
			DebtCode: DebtIdentityNeqRuntime, ANSBinding: true, Mismatch: true, AgentID: "agent-7"})
		if err != nil {
			t.Fatal(err)
		}
	})
	a := attrs(finished(t, exporter).Attributes)
	if a[KeyIdentityDelegatorID].AsString() != "00u1abc" ||
		a[KeyIdentitySnapshotMintedAt].AsInt64() != 1764374400 ||
		a[KeyIdentitySnapshotHash].AsString() != estHash ||
		a[KeyIdentityBindingKind].AsString() != "okta_user" ||
		a[KeyIdentityDebtCode].AsString() != "IDENTITY_NEQ_RUNTIME" ||
		!a[KeyIdentityANSBinding].AsBool() || !a[KeyIdentityMismatch].AsBool() ||
		a["gen_ai.agent.id"].AsString() != "agent-7" {
		t.Errorf("wrong identity keys: %v", a)
	}
	if v, ok := a[KeyIdentityChildWithinParent]; !ok || v.AsBool() {
		t.Error("child_within_parent=false was not written as false")
	}
}

func TestEstateAdmissionLabels(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "admit", func(span trace.Span) {
		err := MarkAdmission(span, Admission{Verdict: AdmitDeny,
			ExpansionReason: "joint_capability_crm_to_email", CertID: "cert_01", CertPolicyHash: estHash,
			SessionBand: BandElevated, ObligationsPending: estInt(0), DSPMGraphEpoch: estInt(1764374400),
			DSPMResidualVerdict: ResidualAbstain, ProbePattern: ProbeCeilingProbe,
			PayloadType: PayloadPredicateResult, AgentID: "agent-7"})
		if err != nil {
			t.Fatal(err)
		}
	})
	a := attrs(finished(t, exporter).Attributes)
	if a[KeyAdmitVerdict].AsString() != "deny" ||
		a[KeyAdmitExpansionReason].AsString() != "joint_capability_crm_to_email" ||
		a[KeyCertID].AsString() != "cert_01" || a[KeyCertPolicyHash].AsString() != estHash ||
		a[KeySessionBand].AsString() != "elevated" ||
		a[KeyDSPMGraphEpoch].AsInt64() != 1764374400 ||
		a[KeyDSPMResidualVerdict].AsString() != "abstain" ||
		a[KeyProbePattern].AsString() != "ceiling_probe" ||
		a[KeyPayloadType].AsString() != "predicate-result" ||
		a["gen_ai.agent.id"].AsString() != "agent-7" {
		t.Errorf("wrong admission keys: %v", a)
	}
	if v, ok := a[KeySessionObligationsPending]; !ok || v.AsInt64() != 0 {
		t.Error("obligations_pending=0 was not written as 0")
	}
}

func TestEstateBoundEstateAndEdgeLabels(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "estate", func(span trace.Span) {
		if err := MarkBoundEstate(span, BoundEstate{BindID: "bnd_01", PolicyHash: estHash,
			CertStatus: CertNo, BudgetBand: BudgetBandWarn80}); err != nil {
			t.Fatal(err)
		}
		if err := MarkEdge(span, Edge{Type: EdgeRefused, ExpansionReason: "joint_capability_crm_to_email"}); err != nil {
			t.Fatal(err)
		}
	})
	a := attrs(finished(t, exporter).Attributes)
	if a[KeyBindID].AsString() != "bnd_01" || a[KeyBindPolicyHash].AsString() != estHash ||
		a[KeyBindCertStatus].AsString() != "no" || a[KeyBindBudgetBand].AsString() != "warn80" ||
		a[KeyEdgeType].AsString() != "refused" ||
		a[KeyEdgeExpansionReason].AsString() != "joint_capability_crm_to_email" {
		t.Errorf("wrong estate keys: %v", a)
	}
}

func TestEstateCollaborationLabelsUseTheRenamedContractKey(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "packet", func(span trace.Span) {
		err := MarkCollaboration(span, Collaboration{CollabContractID: "cc_01", ParentContractID: "cc_00",
			MessageType: "WorkPacket", DataClass: "insight", VisibilityScope: "proposer_full",
			TaskID: "tsk_01", GoalID: "goal_01", Subagent: true, AssessmentID: "asm_01", AgentID: "agent-7"})
		if err != nil {
			t.Fatal(err)
		}
	})
	a := attrs(finished(t, exporter).Attributes)
	if _, bad := a["trustabl.contract_id"]; bad {
		t.Error("trustabl.contract_id must never be written")
	}
	if a["trustabl.collab.contract_id"].AsString() != "cc_01" ||
		a[KeyParentContractID].AsString() != "cc_00" || a[KeyMessageType].AsString() != "WorkPacket" ||
		a[KeyDataClass].AsString() != "insight" || a[KeyVisibilityScope].AsString() != "proposer_full" ||
		a[KeyTaskID].AsString() != "tsk_01" || a[KeyGoalID].AsString() != "goal_01" ||
		!a[KeySubagent].AsBool() || a[KeyAssessmentID].AsString() != "asm_01" ||
		a["gen_ai.agent.id"].AsString() != "agent-7" {
		t.Errorf("wrong collaboration keys: %v", a)
	}
}

func TestEstateIntentLabelsUseTheRenamedRuleKey(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "decide", func(span trace.Span) {
		err := MarkIntent(span, Intent{RuleID: "r-017", RuleSource: SourceObserved,
			TaskProfile: "repo-work@2", EnforcementStrength: estInt(0),
			ExtractorVersion: "config-parser 0.3.1", AgentID: "agent-7"})
		if err != nil {
			t.Fatal(err)
		}
	})
	a := attrs(finished(t, exporter).Attributes)
	for _, reserved := range []string{"trustabl.rule.id", "trustabl.constraint.id", "trustabl.contract_hash", "trustabl.contract.hash"} {
		if _, bad := a[reserved]; bad {
			t.Errorf("%s must never be written", reserved)
		}
	}
	if a["trustabl.intent.rule_id"].AsString() != "r-017" || a[KeyRuleSource].AsString() != "observed" ||
		a[KeyTaskProfile].AsString() != "repo-work@2" ||
		a[KeyExtractorVersion].AsString() != "config-parser 0.3.1" {
		t.Errorf("wrong intent keys: %v", a)
	}
	if v, ok := a[KeyEnforcementStrength]; !ok || v.AsInt64() != 0 {
		t.Error("enforcement_strength=0 was not written as 0")
	}
}

func TestEstateOmitsWhatWasNotGiven(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "x", func(span trace.Span) {
		_ = MarkIdentity(span, Identity{DebtCode: DebtCeilingUnknown})
	})
	a := attrs(finished(t, exporter).Attributes)
	if len(a) != 1 || a[KeyIdentityDebtCode].AsString() != "CEILING_UNKNOWN" {
		t.Errorf("only the debt code should be written: %v", a)
	}
}

func TestEstateBadInputIsRejectedAndWritesNothing(t *testing.T) {
	neg := estInt(-1)
	cases := map[string]func(trace.Span) error{
		"identity empty":        func(s trace.Span) error { return MarkIdentity(s, Identity{}) },
		"identity hash":         func(s trace.Span) error { return MarkIdentity(s, Identity{SnapshotHash: "xyz"}) },
		"identity kind":         func(s trace.Span) error { return MarkIdentity(s, Identity{BindingKind: "ldap"}) },
		"identity debt":         func(s trace.Span) error { return MarkIdentity(s, Identity{DebtCode: "STALE"}) },
		"identity minted":       func(s trace.Span) error { return MarkIdentity(s, Identity{SnapshotMintedAt: neg}) },
		"identity delegator":    func(s trace.Span) error { return MarkIdentity(s, Identity{DelegatorID: "a b"}) },
		"admission empty":       func(s trace.Span) error { return MarkAdmission(s, Admission{}) },
		"admission verdict":     func(s trace.Span) error { return MarkAdmission(s, Admission{Verdict: "maybe"}) },
		"admission band":        func(s trace.Span) error { return MarkAdmission(s, Admission{SessionBand: "high"}) },
		"admission pending":     func(s trace.Span) error { return MarkAdmission(s, Admission{ObligationsPending: neg}) },
		"admission probe":       func(s trace.Span) error { return MarkAdmission(s, Admission{ProbePattern: "x"}) },
		"admission payload":     func(s trace.Span) error { return MarkAdmission(s, Admission{PayloadType: "predicate_result"}) },
		"admission residual":    func(s trace.Span) error { return MarkAdmission(s, Admission{DSPMResidualVerdict: "allow"}) },
		"admission cert hash":   func(s trace.Span) error { return MarkAdmission(s, Admission{CertPolicyHash: "abc"}) },
		"admission reason":      func(s trace.Span) error { return MarkAdmission(s, Admission{ExpansionReason: "a b"}) },
		"estate missing id":     func(s trace.Span) error { return MarkBoundEstate(s, BoundEstate{CertStatus: CertYes}) },
		"estate bad id":         func(s trace.Span) error { return MarkBoundEstate(s, BoundEstate{BindID: estSecret}) },
		"estate status":         func(s trace.Span) error { return MarkBoundEstate(s, BoundEstate{BindID: "b", CertStatus: "maybe"}) },
		"estate band":           func(s trace.Span) error { return MarkBoundEstate(s, BoundEstate{BindID: "b", BudgetBand: "warn"}) },
		"edge missing type":     func(s trace.Span) error { return MarkEdge(s, Edge{ExpansionReason: "x"}) },
		"edge type":             func(s trace.Span) error { return MarkEdge(s, Edge{Type: "link"}) },
		"collab empty":          func(s trace.Span) error { return MarkCollaboration(s, Collaboration{}) },
		"collab message type":   func(s trace.Span) error { return MarkCollaboration(s, Collaboration{MessageType: "Work Packet"}) },
		"collab data class":     func(s trace.Span) error { return MarkCollaboration(s, Collaboration{DataClass: estSecret}) },
		"intent empty":          func(s trace.Span) error { return MarkIntent(s, Intent{}) },
		"intent source":         func(s trace.Span) error { return MarkIntent(s, Intent{RuleSource: "guess"}) },
		"intent strength":       func(s trace.Span) error { return MarkIntent(s, Intent{EnforcementStrength: neg}) },
		"intent profile":        func(s trace.Span) error { return MarkIntent(s, Intent{TaskProfile: "a b"}) },
		"intent extractor":      func(s trace.Span) error { return MarkIntent(s, Intent{ExtractorVersion: "a b c"}) },
		"intent extractor text": func(s trace.Span) error { return MarkIntent(s, Intent{ExtractorVersion: estSecret}) },
	}
	for name, call := range cases {
		t.Run(name, func(t *testing.T) {
			tracer, exporter := tracing(t)
			var err error
			withSpan(tracer, "x", func(span trace.Span) { err = call(span) })
			if err == nil {
				t.Fatal("bad input was accepted")
			}
			if a := attrs(finished(t, exporter).Attributes); len(a) != 0 {
				t.Errorf("something was written: %v", a)
			}
		})
	}
}

func TestEstateAValidLabelIsNotWrittenWhenAnotherIsInvalid(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "x", func(span trace.Span) {
		if err := MarkAdmission(span, Admission{Verdict: AdmitDeny, SessionBand: "high", AgentID: "agent-7"}); err == nil {
			t.Error("bad input was accepted")
		}
	})
	if a := attrs(finished(t, exporter).Attributes); len(a) != 0 {
		t.Errorf("something was written: %v", a)
	}
}

func TestEstateHelpersNoOpWithoutARecordingSpan(t *testing.T) {
	dead := noop.NewTracerProvider().Tracer("x")
	_, span := dead.Start(t.Context(), "x")
	for _, s := range []trace.Span{nil, span} {
		for name, err := range map[string]error{
			"identity":  MarkIdentity(s, Identity{DebtCode: "nope"}),
			"admission": MarkAdmission(s, Admission{Verdict: "nope"}),
			"estate":    MarkBoundEstate(s, BoundEstate{}),
			"edge":      MarkEdge(s, Edge{Type: "nope"}),
			"collab":    MarkCollaboration(s, Collaboration{MessageType: "a b"}),
			"intent":    MarkIntent(s, Intent{RuleSource: "nope"}),
		} {
			if err != nil {
				t.Errorf("%s: no-op returned %v", name, err)
			}
		}
	}
}

func TestEstateNoContentReachesASpan(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "x", func(span trace.Span) {
		_ = MarkIdentity(span, Identity{DelegatorID: estSecret})
		_ = MarkAdmission(span, Admission{ExpansionReason: estSecret})
		_ = MarkBoundEstate(span, BoundEstate{BindID: estSecret})
		_ = MarkCollaboration(span, Collaboration{DataClass: estSecret})
		_ = MarkIntent(span, Intent{ExtractorVersion: estSecret})
		_ = MarkIntent(span, Intent{TaskProfile: estSecret})
	})
	if s := everythingWritten(finished(t, exporter)); strings.Contains(s, "Jane Doe") {
		t.Errorf("content reached a span: %s", s)
	}
}

func estManifest(t *testing.T) map[string]json.RawMessage {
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

func TestEstateNoHelperWritesAKeyTheSpecReservesForAnotherProducer(t *testing.T) {
	var reserved map[string]json.RawMessage
	if err := json.Unmarshal(estManifest(t)["not_emitted_here"], &reserved); err != nil {
		t.Fatal(err)
	}
	var attrsList []string
	if err := json.Unmarshal(estManifest(t)["attributes"], &attrsList); err != nil {
		t.Fatal(err)
	}
	defined := definedStrings(t)
	for name := range reserved {
		if name == "$comment" {
			continue
		}
		if slices.Contains(attrsList, name) || slices.Contains(defined, name) {
			t.Errorf("%s is reserved for another producer but defined here", name)
		}
	}
	if slices.Contains(attrsList, "trustabl.contract.hash") {
		t.Error("trustabl.contract.hash must not be an attribute")
	}
}

func TestEstateEnumsMatchTheManifest(t *testing.T) {
	var enums map[string][]string
	if err := json.Unmarshal(estManifest(t)["enums"], &enums); err != nil {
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
	check("identity_binding_kind", sortedStrings(estateIdentityBindingKinds))
	check("identity_debt_code", sortedStrings(estateIdentityDebtCodes))
	check("admit_verdict", sortedStrings(estateAdmitVerdicts))
	check("session_band", sortedStrings(estateSessionBands))
	check("dspm_residual_verdict", sortedStrings(estateDSPMResidualVerdicts))
	check("probe_pattern", sortedStrings(estateProbePatterns))
	check("payload_type", sortedStrings(estatePayloadTypes))
	check("bind_cert_status", sortedStrings(estateBindCertStatuses))
	check("bind_budget_band", sortedStrings(estateBindBudgetBands))
	check("edge_type", sortedStrings(estateEdgeTypes))
	check("rule_source", sortedStrings(estateRuleSources))
}

func TestEstateFeatureGroupsInTheManifestMatchTheKeysModule(t *testing.T) {
	var group map[string]json.RawMessage
	if err := json.Unmarshal(estManifest(t)["feature_labels_d"], &group); err != nil {
		t.Fatal(err)
	}
	var attrsList []string
	if err := json.Unmarshal(estManifest(t)["attributes"], &attrsList); err != nil {
		t.Fatal(err)
	}
	defined := definedStrings(t)
	for _, name := range []string{"identity", "admit", "bound_estate", "collaboration", "intent"} {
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

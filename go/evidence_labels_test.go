package otellabels

// CoT Evidence, Digital Twin, Template, Data-Aware and Handshake labels. Mirrors
// python/tests/test_evidence_labels.py: ids, hashes, enums and numbers only, bad input rejected
// before anything is written, no-op without a recording span, enums and feature groups pinned to
// spec/keys.json.

import (
	"encoding/json"
	"math"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

func evBool(b bool) *bool        { return &b }
func evFloat(f float64) *float64 { return &f }
func evInt(n int) *int           { return &n }

const evSecret = "patient Jane Doe, SSN 123-45-6789"

var evHash = strings.Repeat("ab", 32)

func TestCotEvidenceLabels(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "interrogate", func(span trace.Span) {
		err := MarkCotEvidence(span, CotEvidence{Present: evBool(true), FaithfulnessScore: evFloat(0.42),
			CausalLoadBearingPct: evFloat(18), EarlyAnswer: evBool(false), VerifierResult: CotVerifierFail,
			FindingID: "ebte_01", RiskAnnotation: "authority_leakage", AgentID: "agent-7"})
		if err != nil {
			t.Fatal(err)
		}
	})
	a := attrs(finished(t, exporter).Attributes)
	if !a[KeyCotPresent].AsBool() || a[KeyCotFaithfulnessScore].AsFloat64() != 0.42 ||
		a[KeyCotCausalLoadBearingPct].AsFloat64() != 18 ||
		a[KeyCotVerifierResult].AsString() != "fail" || a[KeyEbteFindingID].AsString() != "ebte_01" ||
		a[KeyCompositionRiskAnnotation].AsString() != "authority_leakage" ||
		a["gen_ai.agent.id"].AsString() != "agent-7" {
		t.Errorf("wrong CoT keys: %v", a)
	}
	if v, ok := a[KeyCotEarlyAnswer]; !ok || v.AsBool() {
		t.Error("early_answer=false was not written as false")
	}
}

func TestDigitalTwinLabels(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "twin", func(span trace.Span) {
		err := MarkDigitalTwin(span, DigitalTwin{RunID: "twin_01", ExpansionCount: evInt(0),
			UtilityDeltaPct: evFloat(-7), RsiIteration: evInt(4), RsiAccepted: evBool(true), AgentID: "agent-7"})
		if err != nil {
			t.Fatal(err)
		}
	})
	a := attrs(finished(t, exporter).Attributes)
	if a[KeyTwinRunID].AsString() != "twin_01" || a[KeyTwinUtilityDeltaPct].AsFloat64() != -7 ||
		a[KeyRsiIteration].AsInt64() != 4 || !a[KeyRsiAccepted].AsBool() {
		t.Errorf("wrong twin keys: %v", a)
	}
	if v, ok := a[KeyTwinExpansionCount]; !ok || v.AsInt64() != 0 {
		t.Error("expansion_count=0 was not written as 0")
	}
}

func TestTemplateBindingLabels(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "bind", func(span trace.Span) {
		err := MarkTemplateBinding(span, TemplateBinding{TemplateID: "tpl_01", Version: "v3",
			SpecializationHash: evHash, BuildTime: evBool(false), ExceptionClauseID: "exc_01", AgentID: "agent-7"})
		if err != nil {
			t.Fatal(err)
		}
	})
	a := attrs(finished(t, exporter).Attributes)
	if a[KeyTemplateID].AsString() != "tpl_01" || a[KeyTemplateVersion].AsString() != "v3" ||
		a[KeySpecializationHash].AsString() != evHash || a[KeyExceptionClauseID].AsString() != "exc_01" {
		t.Errorf("wrong template keys: %v", a)
	}
	if v, ok := a[KeySpecializationBuildTime]; !ok || v.AsBool() {
		t.Error("build_time=false was not written as false")
	}
}

func TestDataPolicyLabels(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "dlp", func(span trace.Span) {
		err := MarkDataPolicy(span, DataPolicy{DetectedEntity: "US_SSN", Action: DataActionMask,
			RoutingTarget: RouteLocalModel, Confidence: evFloat(0.91), Source: SourcePresidio, AgentID: "agent-7"})
		if err != nil {
			t.Fatal(err)
		}
	})
	a := attrs(finished(t, exporter).Attributes)
	if a[KeyDataDetectedEntity].AsString() != "US_SSN" || a[KeyDataAction].AsString() != "mask" ||
		a[KeyDataRoutingTarget].AsString() != "local_model" || a[KeyDataConfidence].AsFloat64() != 0.91 ||
		a[KeyDataSource].AsString() != "presidio" {
		t.Errorf("wrong data keys: %v", a)
	}
}

func TestAttestationLabels(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "handshake", func(span trace.Span) {
		err := MarkAttestation(span, Attestation{JTI: "jti_01", ConstraintsHash: evHash,
			HandoffMode: "threshold", GoodCitizenPolicyHash: evHash, ConfirmationHitl: evBool(true),
			AgentID: "agent-7"})
		if err != nil {
			t.Fatal(err)
		}
	})
	a := attrs(finished(t, exporter).Attributes)
	if a[KeyAttestationJTI].AsString() != "jti_01" || a[KeyAttestationConstraintsHash].AsString() != evHash ||
		a[KeyHandoffMode].AsString() != "threshold" || a[KeyGoodCitizenPolicyHash].AsString() != evHash ||
		!a[KeyConfirmationHitl].AsBool() {
		t.Errorf("wrong attestation keys: %v", a)
	}
}

func TestEvidenceHelpersOmitWhatWasNotGiven(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "x", func(span trace.Span) {
		_ = MarkCotEvidence(span, CotEvidence{FaithfulnessScore: evFloat(0)})
	})
	a := attrs(finished(t, exporter).Attributes)
	if len(a) != 1 || a[KeyCotFaithfulnessScore].AsFloat64() != 0 {
		t.Errorf("only the score should be written: %v", a)
	}
}

func TestDataEntityTakesAStandardClassAndNeverAValue(t *testing.T) {
	for _, ok := range []string{"US_SSN", "EMAIL_ADDRESS"} {
		tracer, exporter := tracing(t)
		withSpan(tracer, "ok", func(span trace.Span) {
			if err := MarkDataPolicy(span, DataPolicy{DetectedEntity: ok}); err != nil {
				t.Errorf("%q refused: %v", ok, err)
			}
		})
		if got := attrs(finished(t, exporter).Attributes)[KeyDataDetectedEntity].AsString(); got != ok {
			t.Errorf("wrote %q, want %q", got, ok)
		}
	}
	for _, bad := range []string{"123-45-6789", "Jane Doe", "us_ssn", "custom:Project-Phoenix",
		"custom:" + strings.Repeat("ab", 8)} {
		tracer, exporter := tracing(t)
		withSpan(tracer, "bad", func(span trace.Span) {
			if err := MarkDataPolicy(span, DataPolicy{DetectedEntity: bad}); err == nil {
				t.Errorf("%q accepted", bad)
			}
		})
		if n := len(finished(t, exporter).Attributes); n != 0 {
			t.Errorf("%q: %d attributes written on a rejected call", bad, n)
		}
	}
}

func evCustomValue(t *testing.T, name string) string {
	t.Helper()
	tracer, exporter := tracing(t)
	withSpan(tracer, "c", func(span trace.Span) {
		if err := MarkDataPolicy(span, DataPolicy{CustomEntity: name, Action: DataActionBlock}); err != nil {
			t.Fatal(err)
		}
	})
	stub := finished(t, exporter)
	if s := everythingWritten(stub); strings.Contains(s, "Phoenix") || strings.Contains(s, "xxxx") {
		t.Errorf("the raw name reached a span: %s", s)
	}
	return attrs(stub.Attributes)[KeyDataDetectedEntity].AsString()
}

func TestARawCustomEntityNameIsNeverWritten(t *testing.T) {
	re := regexp.MustCompile(`^custom:[0-9a-f]{16}$`)
	for _, name := range []string{"Project-Phoenix", "Project Phoenix", strings.Repeat("x", 500)} {
		if got := evCustomValue(t, name); !re.MatchString(got) {
			t.Errorf("%q wrote %q", name, got)
		}
	}
}

func TestTheSameCustomEntityNameGivesTheSameValue(t *testing.T) {
	a, b, c := evCustomValue(t, "Project-Phoenix"), evCustomValue(t, "Project-Phoenix"), evCustomValue(t, "Project-Griffin")
	fp, err := CanonicalFP("Project-Phoenix")
	if err != nil {
		t.Fatal(err)
	}
	if a != b || a == c || a != "custom:"+fp {
		t.Errorf("a=%q b=%q c=%q, want a==b!=c and a == custom:%s", a, b, c, fp)
	}
}

func TestACustomEntityNeedsANameAndExcludesAStandardClass(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "x", func(span trace.Span) {
		if err := MarkDataPolicy(span, DataPolicy{CustomEntity: "Phoenix", DetectedEntity: "US_SSN"}); err == nil {
			t.Error("both entity fields accepted")
		}
		if err := MarkDataPolicy(span, DataPolicy{CustomEntity: ""}); err == nil {
			t.Error("an empty DataPolicy was accepted")
		}
	})
	if n := len(finished(t, exporter).Attributes); n != 0 {
		t.Errorf("%d attributes written on a rejected call", n)
	}
}

func evCalls() map[string]func(trace.Span) error {
	return map[string]func(trace.Span) error{
		"cot": func(s trace.Span) error {
			return MarkCotEvidence(s, CotEvidence{Present: evBool(true), AgentID: evSecret})
		},
		"twin": func(s trace.Span) error {
			return MarkDigitalTwin(s, DigitalTwin{RunID: "twin_01", AgentID: evSecret})
		},
		"template": func(s trace.Span) error {
			return MarkTemplateBinding(s, TemplateBinding{TemplateID: "tpl_01", AgentID: evSecret})
		},
		"data": func(s trace.Span) error {
			return MarkDataPolicy(s, DataPolicy{Action: DataActionBlock, AgentID: evSecret})
		},
		"attestation": func(s trace.Span) error {
			return MarkAttestation(s, Attestation{JTI: "jti_01", AgentID: evSecret})
		},
	}
}

func TestEvidenceHelpersNoOpWithoutARecordingSpan(t *testing.T) {
	for name, call := range evCalls() {
		if err := call(nil); err != nil {
			t.Errorf("%s: nil span returned %v", name, err)
		}
		if err := call(noop.Span{}); err != nil {
			t.Errorf("%s: non-recording span returned %v", name, err)
		}
	}
}

func TestEvidenceBadInputIsNotRaisedWhenTracingIsOff(t *testing.T) {
	// evCalls carries a bad agent id; a workload with tracing off must not see it.
	for name, call := range evCalls() {
		if err := call(noop.Span{}); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestEvidenceBadInputIsRejectedAndWritesNothing(t *testing.T) {
	nan, inf := math.NaN(), math.Inf(1)
	long := strings.Repeat("v", 65)
	bad := map[string]func(trace.Span) error{
		"faithfulness negative": func(s trace.Span) error { return MarkCotEvidence(s, CotEvidence{FaithfulnessScore: evFloat(-0.1)}) },
		"faithfulness over":     func(s trace.Span) error { return MarkCotEvidence(s, CotEvidence{FaithfulnessScore: evFloat(1.5)}) },
		"faithfulness nan":      func(s trace.Span) error { return MarkCotEvidence(s, CotEvidence{FaithfulnessScore: &nan}) },
		"load bearing over":     func(s trace.Span) error { return MarkCotEvidence(s, CotEvidence{CausalLoadBearingPct: evFloat(101)}) },
		"load bearing negative": func(s trace.Span) error { return MarkCotEvidence(s, CotEvidence{CausalLoadBearingPct: evFloat(-1)}) },
		"verifier":              func(s trace.Span) error { return MarkCotEvidence(s, CotEvidence{VerifierResult: "maybe"}) },
		"finding content":       func(s trace.Span) error { return MarkCotEvidence(s, CotEvidence{FindingID: evSecret}) },
		"annotation case":       func(s trace.Span) error { return MarkCotEvidence(s, CotEvidence{RiskAnnotation: "Authority Leakage"}) },
		"annotation content":    func(s trace.Span) error { return MarkCotEvidence(s, CotEvidence{RiskAnnotation: evSecret}) },
		"cot agent content": func(s trace.Span) error {
			return MarkCotEvidence(s, CotEvidence{Present: evBool(true), AgentID: evSecret})
		},
		"cot empty":            func(s trace.Span) error { return MarkCotEvidence(s, CotEvidence{}) },
		"expansion negative":   func(s trace.Span) error { return MarkDigitalTwin(s, DigitalTwin{ExpansionCount: evInt(-1)}) },
		"utility inf":          func(s trace.Span) error { return MarkDigitalTwin(s, DigitalTwin{UtilityDeltaPct: &inf}) },
		"utility nan":          func(s trace.Span) error { return MarkDigitalTwin(s, DigitalTwin{UtilityDeltaPct: &nan}) },
		"iteration negative":   func(s trace.Span) error { return MarkDigitalTwin(s, DigitalTwin{RsiIteration: evInt(-1)}) },
		"twin run content":     func(s trace.Span) error { return MarkDigitalTwin(s, DigitalTwin{RunID: evSecret}) },
		"twin empty":           func(s trace.Span) error { return MarkDigitalTwin(s, DigitalTwin{}) },
		"specialization short": func(s trace.Span) error { return MarkTemplateBinding(s, TemplateBinding{SpecializationHash: "abc"}) },
		"specialization upper": func(s trace.Span) error {
			return MarkTemplateBinding(s, TemplateBinding{SpecializationHash: strings.ToUpper(evHash)})
		},
		"template content":      func(s trace.Span) error { return MarkTemplateBinding(s, TemplateBinding{TemplateID: evSecret}) },
		"template version long": func(s trace.Span) error { return MarkTemplateBinding(s, TemplateBinding{Version: long}) },
		"template empty":        func(s trace.Span) error { return MarkTemplateBinding(s, TemplateBinding{}) },
		"action":                func(s trace.Span) error { return MarkDataPolicy(s, DataPolicy{Action: "allow"}) },
		"routing":               func(s trace.Span) error { return MarkDataPolicy(s, DataPolicy{RoutingTarget: "cloud"}) },
		"source":                func(s trace.Span) error { return MarkDataPolicy(s, DataPolicy{Source: "regex"}) },
		"confidence over":       func(s trace.Span) error { return MarkDataPolicy(s, DataPolicy{Confidence: evFloat(1.01)}) },
		"confidence negative":   func(s trace.Span) error { return MarkDataPolicy(s, DataPolicy{Confidence: evFloat(-0.5)}) },
		"entity content":        func(s trace.Span) error { return MarkDataPolicy(s, DataPolicy{DetectedEntity: evSecret}) },
		"data empty":            func(s trace.Span) error { return MarkDataPolicy(s, DataPolicy{}) },
		"constraints hash":      func(s trace.Span) error { return MarkAttestation(s, Attestation{ConstraintsHash: "xyz"}) },
		"good citizen hash": func(s trace.Span) error {
			return MarkAttestation(s, Attestation{GoodCitizenPolicyHash: strings.Repeat("ab", 31)})
		},
		"mode case":         func(s trace.Span) error { return MarkAttestation(s, Attestation{HandoffMode: "Threshold"}) },
		"mode content":      func(s trace.Span) error { return MarkAttestation(s, Attestation{HandoffMode: evSecret}) },
		"jti content":       func(s trace.Span) error { return MarkAttestation(s, Attestation{JTI: evSecret}) },
		"attestation empty": func(s trace.Span) error { return MarkAttestation(s, Attestation{}) },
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

func TestNoEvidenceContentReachesASpan(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "x", func(span trace.Span) {
		_ = MarkCotEvidence(span, CotEvidence{FindingID: evSecret})
		_ = MarkCotEvidence(span, CotEvidence{RiskAnnotation: evSecret})
		_ = MarkDigitalTwin(span, DigitalTwin{RunID: evSecret})
		_ = MarkTemplateBinding(span, TemplateBinding{TemplateID: evSecret})
		_ = MarkDataPolicy(span, DataPolicy{DetectedEntity: evSecret})
		_ = MarkAttestation(span, Attestation{JTI: evSecret})
		_ = MarkAttestation(span, Attestation{HandoffMode: evSecret})
	})
	if s := everythingWritten(finished(t, exporter)); strings.Contains(s, "Jane Doe") {
		t.Errorf("content reached a span: %s", s)
	}
}

func evManifest(t *testing.T) map[string]json.RawMessage {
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

func TestEvidenceEnumsMatchTheManifest(t *testing.T) {
	var enums map[string][]string
	if err := json.Unmarshal(evManifest(t)["enums"], &enums); err != nil {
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
	check("cot_verifier_result", sortedStrings(cotVerifierResults))
	check("data_action", sortedStrings(dataActions))
	check("data_routing_target", sortedStrings(dataRoutingTargets))
	check("data_source", sortedStrings(dataSources))
}

func TestEvidenceFeatureGroupsInTheManifestMatchTheKeysModule(t *testing.T) {
	var group map[string]json.RawMessage
	if err := json.Unmarshal(evManifest(t)["feature_labels_c"], &group); err != nil {
		t.Fatal(err)
	}
	var attrsList []string
	if err := json.Unmarshal(evManifest(t)["attributes"], &attrsList); err != nil {
		t.Fatal(err)
	}
	defined := definedStrings(t)
	for _, name := range []string{"cot", "twin", "template", "data", "attestation"} {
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

func TestEvidenceHelpersWriteNoKeyTheSpecSaysIsProducedElsewhere(t *testing.T) {
	var notEmitted map[string]json.RawMessage
	if err := json.Unmarshal(evManifest(t)["not_emitted_here"], &notEmitted); err != nil {
		t.Fatal(err)
	}
	var attrsList []string
	if err := json.Unmarshal(evManifest(t)["attributes"], &attrsList); err != nil {
		t.Fatal(err)
	}
	tracer, exporter := tracing(t)
	withSpan(tracer, "x", func(span trace.Span) {
		_ = MarkCotEvidence(span, CotEvidence{Present: evBool(true), FaithfulnessScore: evFloat(0.5),
			CausalLoadBearingPct: evFloat(50), EarlyAnswer: evBool(true), VerifierResult: CotVerifierPass,
			FindingID: "ebte_01", RiskAnnotation: "authority_leakage", AgentID: "a"})
		_ = MarkDigitalTwin(span, DigitalTwin{RunID: "t", ExpansionCount: evInt(1), UtilityDeltaPct: evFloat(1),
			RsiIteration: evInt(1), RsiAccepted: evBool(true)})
		_ = MarkTemplateBinding(span, TemplateBinding{TemplateID: "t", Version: "v1", SpecializationHash: evHash,
			BuildTime: evBool(true), ExceptionClauseID: "e"})
		_ = MarkDataPolicy(span, DataPolicy{DetectedEntity: "US_SSN", Action: DataActionMask,
			RoutingTarget: RoutePublic, Confidence: evFloat(1), Source: SourceSchema})
		_ = MarkAttestation(span, Attestation{JTI: "j", ConstraintsHash: evHash, HandoffMode: "threshold",
			GoodCitizenPolicyHash: evHash, ConfirmationHitl: evBool(true)})
	})
	written := attrs(finished(t, exporter).Attributes)
	ours := 0
	for key := range written {
		if _, banned := notEmitted[string(key)]; banned {
			t.Errorf("wrote %s, which the spec says another producer owns", key)
		}
		if string(key) == "trustabl.agent_id" {
			t.Error("wrote trustabl.agent_id; the agent is gen_ai.agent.id")
		}
		if slices.Contains(attrsList, key) {
			ours++
		} else if key != "gen_ai.agent.id" {
			t.Errorf("wrote %s, which the manifest does not name", key)
		}
	}
	if ours != 27 {
		t.Errorf("wrote %d manifest keys, want 27", ours)
	}
}

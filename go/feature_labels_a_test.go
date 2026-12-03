package otellabels

// Batch A labels: Graduated Containment, Sandbox Policy Assurance, Contract-Drift, Fleet Watch.
// Mirrors python/tests/test_feature_labels_a.py: bad input is rejected before anything is
// written, no-op without a usable span, no content reaches a span, enums pinned to spec/keys.json.

import (
	"context"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

const (
	featSecret = "patient Jane Doe, SSN 123-45-6789"
	featTip    = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	featLoaded = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
)

func ptrTo[T any](v T) *T { return &v }

// ---- Graduated Containment

func TestContainmentLabels(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "agent_session", func(span trace.Span) {
		err := MarkContainment(span, Containment{AgentID: "agent-7", ContainmentLevel: LevelConstrain,
			HookStatus: HookDisabled, PolicyCeilingHit: ptrTo(true), UnsandboxedRun: ptrTo(true),
			BridgeAccess: ptrTo(true), GoalBlocked: ptrTo(true)})
		if err != nil {
			t.Fatal(err)
		}
	})
	a := attrs(finished(t, exporter).Attributes)
	if a["gen_ai.agent.id"].AsString() != "agent-7" || a[KeyContainmentLevel].AsString() != "constrain" ||
		a[KeyHookStatus].AsString() != "disabled" {
		t.Errorf("wrong containment keys: %v", a)
	}
	for _, k := range []string{KeyPolicyCeilingHit, KeyUnsandboxedRun, KeyBridgeAccess, KeyGoalBlocked} {
		if v, ok := a[k]; !ok || !v.AsBool() {
			t.Errorf("%s not written as true", k)
		}
	}
}

func TestContainmentOmitsWhatWasNotGiven(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "agent_session", func(span trace.Span) {
		_ = MarkContainment(span, Containment{HookStatus: HookEnabled})
	})
	a := attrs(finished(t, exporter).Attributes)
	if len(a) != 1 || a[KeyHookStatus].AsString() != "enabled" {
		t.Errorf("want only the hook status, got %v", a)
	}
}

func TestContainmentFalseIsARealAnswer(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "agent_session", func(span trace.Span) {
		_ = MarkContainment(span, Containment{GoalBlocked: ptrTo(false), BridgeAccess: ptrTo(false)})
	})
	a := attrs(finished(t, exporter).Attributes)
	for _, k := range []string{KeyGoalBlocked, KeyBridgeAccess} {
		if v, ok := a[k]; !ok || v.AsBool() {
			t.Errorf("%s was not written as false", k)
		}
	}
}

func TestContainmentRejectsBadInputAndWritesNothing(t *testing.T) {
	good := Containment{ContainmentLevel: LevelConstrain, HookStatus: HookEnabled, BridgeAccess: ptrTo(true)}
	bad := map[string]func(Containment) Containment{
		"unknown level":    func(c Containment) Containment { c.ContainmentLevel = "locked"; return c },
		"unknown hook":     func(c Containment) Containment { c.HookStatus = "off"; return c },
		"agent whitespace": func(c Containment) Containment { c.AgentID = "two words"; return c },
		"agent newline":    func(c Containment) Containment { c.AgentID = "agent-7\n"; return c },
		"agent free text":  func(c Containment) Containment { c.AgentID = featSecret; return c },
		"agent too long":   func(c Containment) Containment { c.AgentID = strings.Repeat("a", 129); return c },
		"level free text":  func(c Containment) Containment { c.ContainmentLevel = featSecret; return c },
		"unicode space id": func(c Containment) Containment { c.AgentID = "a b"; return c },
	}
	for name, mutate := range bad {
		t.Run(name, func(t *testing.T) {
			tracer, exporter := tracing(t)
			withSpan(tracer, "agent_session", func(span trace.Span) {
				if err := MarkContainment(span, mutate(good)); err == nil {
					t.Error("bad input was accepted")
				}
			})
			if n := len(finished(t, exporter).Attributes); n != 0 {
				t.Errorf("a rejected call still wrote %d attributes", n)
			}
		})
	}
}

// ---- Sandbox Policy Assurance

func TestSandboxAssuranceLabels(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "sandbox_load", func(span trace.Span) {
		err := MarkSandboxAssurance(span, SandboxAssurance{AgentID: "agent-7", ProofResult: ProofPass,
			ProverResult: ProverUnsat, CeilingHit: ptrTo(false), TightenerProposed: ptrTo(true),
			SchemaVersion: "openshell-1.2", TipHash: featTip, LoadedHash: featLoaded})
		if err != nil {
			t.Fatal(err)
		}
	})
	a := attrs(finished(t, exporter).Attributes)
	if a[KeySandboxProofResult].AsString() != "pass" || a[KeySandboxProverResult].AsString() != "unsat" ||
		a[KeySandboxSchemaVersion].AsString() != "openshell-1.2" ||
		a[KeySandboxTipHash].AsString() != featTip || a[KeySandboxLoadedHash].AsString() != featLoaded ||
		a["gen_ai.agent.id"].AsString() != "agent-7" {
		t.Errorf("wrong sandbox keys: %v", a)
	}
	if v, ok := a[KeySandboxCeilingHit]; !ok || v.AsBool() {
		t.Error("ceiling_hit false was not written as false")
	}
	if v, ok := a[KeySandboxTightenerProposed]; !ok || !v.AsBool() {
		t.Error("tightener_proposed true was not written")
	}
}

func TestSandboxAssuranceOmitsWhatWasNotGiven(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "sandbox_load", func(span trace.Span) {
		_ = MarkSandboxAssurance(span, SandboxAssurance{ProverResult: ProverDisabled})
	})
	a := attrs(finished(t, exporter).Attributes)
	if len(a) != 1 || a[KeySandboxProverResult].AsString() != "disabled" {
		t.Errorf("want only the prover result, got %v", a)
	}
}

func TestSandboxAssuranceRejectsBadInputAndWritesNothing(t *testing.T) {
	good := SandboxAssurance{ProofResult: ProofPass, TipHash: featTip}
	bad := map[string]func(SandboxAssurance) SandboxAssurance{
		"unknown proof":    func(s SandboxAssurance) SandboxAssurance { s.ProofResult = "ok"; return s },
		"unknown prover":   func(s SandboxAssurance) SandboxAssurance { s.ProverResult = "maybe"; return s },
		"version space":    func(s SandboxAssurance) SandboxAssurance { s.SchemaVersion = "v 1"; return s },
		"version too long": func(s SandboxAssurance) SandboxAssurance { s.SchemaVersion = strings.Repeat("x", 65); return s },
		"tip uppercase":    func(s SandboxAssurance) SandboxAssurance { s.TipHash = strings.ToUpper(featTip); return s },
		"tip short":        func(s SandboxAssurance) SandboxAssurance { s.TipHash = featTip[:63]; return s },
		"tip trailing nl":  func(s SandboxAssurance) SandboxAssurance { s.TipHash = featTip + "\n"; return s },
		"loaded a path":    func(s SandboxAssurance) SandboxAssurance { s.LoadedHash = "/etc/passwd"; return s },
		"loaded free text": func(s SandboxAssurance) SandboxAssurance { s.LoadedHash = featSecret; return s },
	}
	for name, mutate := range bad {
		t.Run(name, func(t *testing.T) {
			tracer, exporter := tracing(t)
			withSpan(tracer, "sandbox_load", func(span trace.Span) {
				if err := MarkSandboxAssurance(span, mutate(good)); err == nil {
					t.Error("bad input was accepted")
				}
			})
			if n := len(finished(t, exporter).Attributes); n != 0 {
				t.Errorf("a rejected call still wrote %d attributes", n)
			}
		})
	}
}

func TestSandboxAssuranceHasNoCounterexampleKey(t *testing.T) {
	if slices.Contains(definedStrings(t), "trustabl.sandbox.prover_counterexample") {
		t.Error("prover_counterexample carries a host or path, which is content; it must not be defined")
	}
}

// ---- Contract-Drift

func TestContractDriftLabels(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "drift_check", func(span trace.Span) {
		err := MarkContractDrift(span, ContractDrift{AgentID: "agent-7", Detected: ptrTo(true),
			PEP: DriftPepOpenShell, Goal: ptrTo(false), CeilingNarrowed: ptrTo(true)})
		if err != nil {
			t.Fatal(err)
		}
	})
	a := attrs(finished(t, exporter).Attributes)
	if !a[KeyDriftDetected].AsBool() || a[KeyDriftPEP].AsString() != "openshell" ||
		!a[KeyDriftCeilingNarrowed].AsBool() || a["gen_ai.agent.id"].AsString() != "agent-7" {
		t.Errorf("wrong drift keys: %v", a)
	}
	if v, ok := a[KeyDriftGoal]; !ok || v.AsBool() {
		t.Error("goal false was not written as false")
	}
}

func TestContractDriftOmitsWhatWasNotGiven(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "drift_check", func(span trace.Span) {
		_ = MarkContractDrift(span, ContractDrift{Detected: ptrTo(true)})
	})
	a := attrs(finished(t, exporter).Attributes)
	if len(a) != 1 || !a[KeyDriftDetected].AsBool() {
		t.Errorf("want only detected, got %v", a)
	}
}

func TestContractDriftRejectsBadInputAndWritesNothing(t *testing.T) {
	good := ContractDrift{Detected: ptrTo(true), PEP: DriftPepGateway}
	bad := map[string]func(ContractDrift) ContractDrift{
		"unknown pep":      func(d ContractDrift) ContractDrift { d.PEP = "firewall"; return d },
		"stop-only pep":    func(d ContractDrift) ContractDrift { d.PEP = "hooks"; return d },
		"agent whitespace": func(d ContractDrift) ContractDrift { d.AgentID = "a b"; return d },
	}
	for name, mutate := range bad {
		t.Run(name, func(t *testing.T) {
			tracer, exporter := tracing(t)
			withSpan(tracer, "drift_check", func(span trace.Span) {
				if err := MarkContractDrift(span, mutate(good)); err == nil {
					t.Error("bad input was accepted")
				}
			})
			if n := len(finished(t, exporter).Attributes); n != 0 {
				t.Errorf("a rejected call still wrote %d attributes", n)
			}
		})
	}
}

// ---- Fleet Watch

func TestFleetWatchLabels(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "fleet_incident", func(span trace.Span) {
		err := MarkFleetWatch(span, FleetWatch{AgentID: "agent-7", IncidentID: "inc_01",
			TopCorrelation: "file:3fa9c2", CorrelationRank: ptrTo(1), AlsoExposed: ptrTo(4),
			BlacklistActive: ptrTo(true)})
		if err != nil {
			t.Fatal(err)
		}
	})
	a := attrs(finished(t, exporter).Attributes)
	if a[KeyFleetIncidentID].AsString() != "inc_01" || a[KeyFleetTopCorrelation].AsString() != "file:3fa9c2" ||
		a[KeyFleetCorrelationRank].AsInt64() != 1 || a[KeyFleetAlsoExposed].AsInt64() != 4 ||
		!a[KeyFleetBlacklistActive].AsBool() || a["gen_ai.agent.id"].AsString() != "agent-7" {
		t.Errorf("wrong fleet keys: %v", a)
	}
}

func TestFleetWatchAcceptsTheThreeCorrelationShapes(t *testing.T) {
	for _, value := range []string{"file:3fa9c2", "host:h_01", "class+multi-identity"} {
		tracer, exporter := tracing(t)
		withSpan(tracer, "fleet_incident", func(span trace.Span) {
			if err := MarkFleetWatch(span, FleetWatch{TopCorrelation: value}); err != nil {
				t.Errorf("%q rejected: %v", value, err)
			}
		})
		if got := attrs(finished(t, exporter).Attributes)[KeyFleetTopCorrelation].AsString(); got != value {
			t.Errorf("wrote %q, want %q", got, value)
		}
	}
}

func TestFleetWatchZeroAlsoExposedIsWritten(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "fleet_incident", func(span trace.Span) {
		_ = MarkFleetWatch(span, FleetWatch{AlsoExposed: ptrTo(0)})
	})
	v, ok := attrs(finished(t, exporter).Attributes)[KeyFleetAlsoExposed]
	if !ok || v.AsInt64() != 0 {
		t.Error("also_exposed 0 was not written as 0")
	}
}

func TestFleetWatchOmitsWhatWasNotGiven(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "fleet_incident", func(span trace.Span) {
		_ = MarkFleetWatch(span, FleetWatch{IncidentID: "inc_01"})
	})
	a := attrs(finished(t, exporter).Attributes)
	if len(a) != 1 || a[KeyFleetIncidentID].AsString() != "inc_01" {
		t.Errorf("want only the incident id, got %v", a)
	}
}

func TestFleetWatchRejectsBadInputAndWritesNothing(t *testing.T) {
	good := FleetWatch{IncidentID: "inc_01", AlsoExposed: ptrTo(2)}
	bad := map[string]func(FleetWatch) FleetWatch{
		"incident space":       func(f FleetWatch) FleetWatch { f.IncidentID = "inc 01"; return f },
		"incident too long":    func(f FleetWatch) FleetWatch { f.IncidentID = strings.Repeat("x", 65); return f },
		"incident trailing nl": func(f FleetWatch) FleetWatch { f.IncidentID = "inc_01\n"; return f },
		"incident free text":   func(f FleetWatch) FleetWatch { f.IncidentID = featSecret; return f },
		"file path":            func(f FleetWatch) FleetWatch { f.TopCorrelation = "file:/etc/passwd"; return f },
		"host name":            func(f FleetWatch) FleetWatch { f.TopCorrelation = "host:db.internal.example.com"; return f },
		"empty ref":            func(f FleetWatch) FleetWatch { f.TopCorrelation = "file:"; return f },
		"unknown kind":         func(f FleetWatch) FleetWatch { f.TopCorrelation = "user:abc"; return f },
		"correlation text":     func(f FleetWatch) FleetWatch { f.TopCorrelation = featSecret; return f },
		"kind trailing space":  func(f FleetWatch) FleetWatch { f.TopCorrelation = "class+multi-identity "; return f },
		"rank zero":            func(f FleetWatch) FleetWatch { f.CorrelationRank = ptrTo(0); return f },
		"also negative":        func(f FleetWatch) FleetWatch { f.AlsoExposed = ptrTo(-1); return f },
	}
	for name, mutate := range bad {
		t.Run(name, func(t *testing.T) {
			tracer, exporter := tracing(t)
			withSpan(tracer, "fleet_incident", func(span trace.Span) {
				if err := MarkFleetWatch(span, mutate(good)); err == nil {
					t.Error("bad input was accepted")
				}
			})
			if n := len(finished(t, exporter).Attributes); n != 0 {
				t.Errorf("a rejected call still wrote %d attributes", n)
			}
		})
	}
}

// ---- Shared

func callAllFeatureHelpers(span trace.Span) []error {
	return []error{
		MarkContainment(span, Containment{ContainmentLevel: LevelIsolate, HookStatus: HookEnabled,
			GoalBlocked: ptrTo(true)}),
		MarkSandboxAssurance(span, SandboxAssurance{ProofResult: ProofFail, TipHash: featTip, LoadedHash: featLoaded}),
		MarkContractDrift(span, ContractDrift{Detected: ptrTo(true), PEP: DriftPepMXC}),
		MarkFleetWatch(span, FleetWatch{IncidentID: "inc_01", TopCorrelation: "host:h1", AlsoExposed: ptrTo(3)}),
	}
}

func TestFeatureHelpersAreNoOpsWithoutAUsableSpan(t *testing.T) {
	tracer, exporter := tracing(t)
	for _, span := range []trace.Span{nil, noop.Span{}, trace.SpanFromContext(context.Background())} {
		for _, err := range callAllFeatureHelpers(span) {
			if err != nil {
				t.Errorf("unusable span returned %v", err)
			}
		}
	}
	var ended trace.Span
	withSpan(tracer, "ended", func(span trace.Span) { ended = span })
	_ = callAllFeatureHelpers(ended) // ended: not recording
	if n := len(finished(t, exporter).Attributes); n != 0 {
		t.Errorf("an ended span gained %d attributes", n)
	}
}

func TestFeatureHelpersDoNotRaiseOnABadValueWithoutAUsableSpan(t *testing.T) {
	// Absent tracing must never crash the workload; bad input surfaces when tracing is on.
	span := noop.Span{}
	for _, err := range []error{
		MarkContainment(nil, Containment{ContainmentLevel: "nonsense"}),
		MarkSandboxAssurance(span, SandboxAssurance{TipHash: "not a hash"}),
		MarkContractDrift(nil, ContractDrift{PEP: "nonsense"}),
		MarkFleetWatch(span, FleetWatch{TopCorrelation: "/etc/passwd"}),
	} {
		if err != nil {
			t.Errorf("unusable span returned %v", err)
		}
	}
}

func TestNoFreeTextReachesAFeatureLabel(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "everything", func(span trace.Span) {
		for _, err := range callAllFeatureHelpers(span) {
			if err != nil {
				t.Fatal(err)
			}
		}
		for _, err := range []error{
			MarkFleetWatch(span, FleetWatch{TopCorrelation: featSecret}),
			MarkFleetWatch(span, FleetWatch{IncidentID: featSecret}),
			MarkSandboxAssurance(span, SandboxAssurance{SchemaVersion: featSecret}),
			MarkContainment(span, Containment{AgentID: featSecret}),
		} {
			if err == nil {
				t.Error("free text was accepted")
			}
		}
	})
	b, _ := json.Marshal(finished(t, exporter).Attributes)
	if strings.Contains(string(b), "Jane Doe") || strings.Contains(string(b), "123-45-6789") {
		t.Error("free text reached a span attribute")
	}
}

func TestFeatureLabelValuesAreBoundedInLength(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "everything", func(span trace.Span) { _ = callAllFeatureHelpers(span) })
	for _, kv := range finished(t, exporter).Attributes {
		if s := kv.Value.AsString(); len(s) > 64 {
			t.Errorf("%s is unbounded (%d chars)", kv.Key, len(s))
		}
	}
}

type featureManifest struct {
	Enums          map[string][]string `json:"enums"`
	Attributes     []string            `json:"attributes"`
	FeatureLabelsA struct {
		Features map[string][]string `json:"features"`
	} `json:"feature_labels_a"`
}

func loadFeatureManifest(t *testing.T) featureManifest {
	t.Helper()
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	var m featureManifest
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestFeatureEnumsMatchTheManifest(t *testing.T) {
	enums := loadFeatureManifest(t).Enums
	for name, got := range map[string][]string{
		"hook_status":            sortedStrings(hookStatuses),
		"containment_level":      sortedStrings(containmentLevels),
		"proof_result":           sortedStrings(proofResults),
		"prover_result":          sortedStrings(proverResults),
		"drift_pep":              sortedStrings(driftPeps),
		"fleet_correlation_kind": sortedStrings(fleetCorrelationKinds),
	} {
		want := slices.Sorted(slices.Values(enums[name]))
		if !slices.Equal(got, want) {
			t.Errorf("%s = %v, manifest has %v", name, got, want)
		}
	}
	// The ladder order is the manifest's order.
	var ladder []string
	for _, l := range containmentLevels {
		ladder = append(ladder, string(l))
	}
	if !slices.Equal(ladder, enums["containment_level"]) {
		t.Errorf("containment ladder %v, manifest %v", ladder, enums["containment_level"])
	}
}

func TestFeatureLabelsAAreInTheManifestAttributes(t *testing.T) {
	m := loadFeatureManifest(t)
	listed := map[string]bool{}
	for _, keys := range m.FeatureLabelsA.Features {
		for _, k := range keys {
			listed[k] = true
			if !slices.Contains(m.Attributes, k) {
				t.Errorf("%s is listed under feature_labels_a but is not an attribute", k)
			}
		}
	}
	if len(listed) != 22 {
		t.Errorf("feature_labels_a lists %d labels, want 22", len(listed))
	}
}

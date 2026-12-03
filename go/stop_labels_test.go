package otellabels

// Stop Everywhere labels. Mirrors python/tests/test_stop_labels.py: ids and
// enums only, bad input rejected before anything is written, no-op without a
// recording span, enums pinned to spec/keys.json.

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

func boolPtr(b bool) *bool        { return &b }
func floatPtr(f float64) *float64 { return &f }

func TestStopCommandLabels(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "stop_everywhere", func(span trace.Span) {
		err := MarkStopCommand(span, StopCommand{CommandID: "stp_01", Scope: ScopeClass,
			Reversible: boolPtr(true), AgentID: "agent-7", DurationS: floatPtr(4.25)})
		if err != nil {
			t.Fatal(err)
		}
	})
	a := attrs(finished(t, exporter).Attributes)
	if a[KeyStopCommandID].AsString() != "stp_01" || a[KeyStopScope].AsString() != "class" ||
		!a[KeyStopReversible].AsBool() || a[KeyStopDurationS].AsFloat64() != 4.25 ||
		a["gen_ai.agent.id"].AsString() != "agent-7" {
		t.Errorf("wrong stop command keys: %v", a)
	}
	if _, ok := a[KeyPep]; ok {
		t.Error("the command span must not carry trustabl.pep")
	}
}

func TestStopCommandOmitsWhatWasNotGiven(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "stop_everywhere", func(span trace.Span) {
		_ = MarkStopCommand(span, StopCommand{CommandID: "stp_01", Scope: ScopeInstance})
	})
	a := attrs(finished(t, exporter).Attributes)
	for _, k := range []string{KeyStopReversible, KeyStopDurationS, "gen_ai.agent.id"} {
		if _, ok := a[k]; ok {
			t.Errorf("%s written though not given", k)
		}
	}
}

func TestReversibleFalseIsARealAnswer(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "stop_everywhere", func(span trace.Span) {
		_ = MarkStopCommand(span, StopCommand{CommandID: "stp_01", Scope: ScopeOwner, Reversible: boolPtr(false)})
	})
	v, ok := attrs(finished(t, exporter).Attributes)[KeyStopReversible]
	if !ok || v.AsBool() {
		t.Error("reversible=false was not written as false")
	}
}

func TestStopPepLabels(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "stop_pep", func(span trace.Span) {
		err := MarkStopPEP(span, StopPepResult{CommandID: "stp_01", PEP: PepHooks, Status: StopPending,
			Reason: ReasonOffline, AgentID: "agent-7", DurationS: floatPtr(0)})
		if err != nil {
			t.Fatal(err)
		}
	})
	a := attrs(finished(t, exporter).Attributes)
	v, ok := a[KeyStopDurationS]
	if a[KeyPep].AsString() != "hooks" || a[KeyStopPepStatus].AsString() != "pending" ||
		a[KeyStopPepReason].AsString() != "offline" || !ok || v.AsFloat64() != 0 {
		t.Errorf("wrong stop pep keys: %v", a)
	}
}

func TestAckedPepHasNoReason(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "stop_pep", func(span trace.Span) {
		if err := MarkStopPEP(span, StopPepResult{CommandID: "stp_01", PEP: PepGateway,
			Status: StopAcked, Reason: ReasonError}); err == nil {
			t.Error("a reason was accepted with acked")
		}
	})
	if _, ok := attrs(finished(t, exporter).Attributes)[KeyStopPepReason]; ok {
		t.Error("a rejected call still wrote the reason")
	}
}

func TestStopPepRejectsBadInputAndWritesNothing(t *testing.T) {
	good := StopPepResult{CommandID: "stp_01", PEP: PepGateway, Status: StopFailed, Reason: ReasonError}
	bad := map[string]func(StopPepResult) StopPepResult{
		"empty command":  func(r StopPepResult) StopPepResult { r.CommandID = ""; return r },
		"unknown pep":    func(r StopPepResult) StopPepResult { r.PEP = "firewall"; return r },
		"unknown status": func(r StopPepResult) StopPepResult { r.Status = "stopped"; return r },
		"unknown reason": func(r StopPepResult) StopPepResult { r.Reason = "slow"; return r },
		"negative time":  func(r StopPepResult) StopPepResult { r.DurationS = floatPtr(-1); return r },
		"nan time":       func(r StopPepResult) StopPepResult { r.DurationS = floatPtr(math.NaN()); return r },
		"infinite time":  func(r StopPepResult) StopPepResult { r.DurationS = floatPtr(math.Inf(1)); return r },
	}
	for name, mutate := range bad {
		t.Run(name, func(t *testing.T) {
			tracer, exporter := tracing(t)
			withSpan(tracer, "stop_pep", func(span trace.Span) {
				if err := MarkStopPEP(span, mutate(good)); err == nil {
					t.Error("bad input was accepted")
				}
			})
			if _, ok := attrs(finished(t, exporter).Attributes)[KeyStopCommandID]; ok {
				t.Error("a rejected call still wrote the command id")
			}
		})
	}
}

func TestStopCommandRejectsBadInput(t *testing.T) {
	tracer, _ := tracing(t)
	withSpan(tracer, "stop_everywhere", func(span trace.Span) {
		for _, c := range []StopCommand{
			{CommandID: "stp_01", Scope: "fleet"},
			{CommandID: "", Scope: ScopeInstance},
			{CommandID: "stp_01", Scope: ScopeInstance, DurationS: floatPtr(-0.1)},
		} {
			if err := MarkStopCommand(span, c); err == nil {
				t.Errorf("accepted %+v", c)
			}
		}
	})
}

func TestResidualAndResumedFlags(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "execute_tool", func(span trace.Span) {
		_ = MarkStopResidual(span, "stp_01", "agent-7")
	})
	a := attrs(finished(t, exporter).Attributes)
	if !a[KeyStopResidualActivity].AsBool() || a[KeyStopCommandID].AsString() != "stp_01" {
		t.Errorf("wrong residual keys: %v", a)
	}
	exporter.Reset()
	withSpan(tracer, "resume", func(span trace.Span) { _ = MarkStopResumed(span, "stp_01", "") })
	if !attrs(finished(t, exporter).Attributes)[KeyStopResumed].AsBool() {
		t.Error("resumed not written")
	}
	if err := MarkStopResidual(noop.Span{}, "", ""); err != nil {
		t.Error("non-recording span returned an error")
	}
}

func TestEveryPepStatusAndScopeIsAccepted(t *testing.T) {
	tracer, exporter := tracing(t)
	for _, scope := range stopScopes {
		for _, status := range stopPepStatuses {
			withSpan(tracer, "s", func(span trace.Span) {
				if err := MarkStopCommand(span, StopCommand{CommandID: "c", Scope: scope}); err != nil {
					t.Error(err)
				}
				if err := MarkStopPEP(span, StopPepResult{CommandID: "c", PEP: PepOpenShell, Status: status}); err != nil {
					t.Error(err)
				}
			})
		}
	}
	if n := len(exporter.GetSpans()); n != 9 {
		t.Errorf("finished %d spans, want 9", n)
	}
}

func TestNoOpOnANonRecordingSpanEvenWithBadInput(t *testing.T) {
	for _, span := range []trace.Span{nil, noop.Span{}} {
		if err := MarkStopCommand(span, StopCommand{CommandID: "", Scope: "nope"}); err != nil {
			t.Error(err)
		}
		if err := MarkStopPEP(span, StopPepResult{PEP: "nope", Status: "nope", DurationS: floatPtr(-1)}); err != nil {
			t.Error(err)
		}
		_ = MarkStopResidual(span, "", "")
		_ = MarkStopResumed(span, "", "")
	}
}

func TestIdsAndEnumsOnlyNoContentAndBounded(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "stop_pep", func(span trace.Span) {
		_ = MarkStopPEP(span, StopPepResult{CommandID: "stp_01", PEP: PepOkta, Status: StopFailed,
			Reason: ReasonError, AgentID: "agent-7", DurationS: floatPtr(1.5)})
	})
	for k, v := range attrs(finished(t, exporter).Attributes) {
		if s := v.Emit(); strings.Contains(s, "Jane Doe") || len(s) > 64 {
			t.Errorf("%s carries %q", k, s)
		}
	}
}

func TestStopEnumsMatchTheManifest(t *testing.T) {
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	var m struct{ Enums map[string][]string }
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	for name, got := range map[string][]string{
		"stop_scope":      sortedStrings(stopScopes),
		"stop_pep_status": sortedStrings(stopPepStatuses),
		"pep":             sortedStrings(peps),
		"stop_pep_reason": sortedStrings(stopPepReasons),
	} {
		if want := slices.Sorted(slices.Values(m.Enums[name])); !slices.Equal(got, want) {
			t.Errorf("%s = %v, manifest has %v", name, got, want)
		}
	}
}

func TestCollectionNamesAreExact(t *testing.T) {
	// Section 2.7 of the Complete Collection. Do not rename.
	for got, want := range map[string]string{
		KeyStopCommandID:  "trustabl.stop.command_id",
		KeyStopScope:      "trustabl.stop.scope",
		KeyStopPepStatus:  "trustabl.stop.pep_status",
		KeyStopReversible: "trustabl.stop.reversible",
		KeyPep:            "trustabl.pep",
	} {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	if !slices.Equal(sortedStrings(stopScopes), []string{"class", "instance", "owner"}) ||
		!slices.Equal(sortedStrings(stopPepStatuses), []string{"acked", "failed", "pending"}) {
		t.Error("scope or status values differ from the collection")
	}
}

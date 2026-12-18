package otellabels

// Egress TLS posture: was the certificate checked on the connection that
// carried a model or tool request, and did a retry drop the check? Mirrors
// python/tests/test_egress_tls.py. TestNoActiveSpanIsASilentNoOp lives in
// noop_test.go.

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

// egressTLSAfter marks each call in order on one span and returns the
// finished span's tls_verify and tls_downgrade.
func egressTLSAfter(t *testing.T, calls ...EgressTLS) (verify, downgrade string) {
	t.Helper()
	tracer, exporter := tracing(t)
	withSpan(tracer, "chat gpt", func(span trace.Span) {
		for _, c := range calls {
			if err := MarkEgressTLS(span, c); err != nil {
				t.Errorf("MarkEgressTLS(%+v) = %v", c, err)
			}
		}
	})
	return egressTLSPair(t, exporter)
}

func egressTLSPair(t *testing.T, exporter *tracetest.InMemoryExporter) (verify, downgrade string) {
	t.Helper()
	a := attrs(finished(t, exporter).Attributes)
	v, d := a[KeyEgressTLSVerify], a[KeyEgressTLSDowngrade]
	if v.Type() != attribute.STRING || d.Type() != attribute.STRING {
		t.Fatalf("tls_verify = %v, tls_downgrade = %v, want two strings", v.Emit(), d.Emit())
	}
	return v.AsString(), d.AsString()
}

func noEgressTLSWritten(t *testing.T, exporter *tracetest.InMemoryExporter) {
	t.Helper()
	for k := range attrs(finished(t, exporter).Attributes) {
		if strings.HasPrefix(k, "trustabl.egress.") {
			t.Errorf("%s written for an invalid call", k)
		}
	}
}

func TestWritesBothEgressTlsLabels(t *testing.T) {
	v, d := egressTLSAfter(t, EgressTLS{Verify: TLSOff, Downgrade: DowngradeRetryUnverified})
	if v != "off" || d != "retry_unverified" {
		t.Errorf("got %s/%s, want off/retry_unverified", v, d)
	}
}

func TestDowngradeDefaultsToNone(t *testing.T) {
	v, d := egressTLSAfter(t, EgressTLS{Verify: TLSFull})
	if v != "full" || d != "none" {
		t.Errorf("got %s/%s, want full/none", v, d)
	}
}

func TestAMissingDowngradeMeansNone(t *testing.T) {
	// The empty value is "not given", as Python's None and TypeScript's
	// null/undefined are.
	v, d := egressTLSAfter(t, EgressTLS{Verify: TLSOff, Downgrade: ""})
	if v != "off" || d != "none" {
		t.Errorf("got %s/%s, want off/none", v, d)
	}
}

func TestRejectsAnInvalidEgressTlsValue(t *testing.T) {
	// Go's types rule out Python's list and dict cases: both fields are
	// strings. A Verify left out is "", rejected like Python's None; a
	// Downgrade left out means DowngradeNone.
	for name, c := range map[string]struct {
		field string
		call  EgressTLS
	}{
		"verify yes":      {"verify", EgressTLS{Verify: "yes"}},
		"downgrade retry": {"downgrade", EgressTLS{Verify: TLSOff, Downgrade: "retry"}},
		"verify FULL":     {"verify", EgressTLS{Verify: "FULL"}},
		"verify missing":  {"verify", EgressTLS{}},
	} {
		t.Run(name, func(t *testing.T) {
			tracer, exporter := tracing(t)
			withSpan(tracer, "chat gpt", func(span trace.Span) {
				err := MarkEgressTLS(span, c.call)
				if err == nil || !strings.Contains(err.Error(), "egress tls "+c.field) {
					t.Errorf("err = %v, want one naming egress tls %s", err, c.field)
				}
			})
			noEgressTLSWritten(t, exporter)
		})
	}
}

func TestAnUnverifiedRetryOnOneSpanIsADowngrade(t *testing.T) {
	for _, verified := range []EgressTLSVerify{TLSFull, TLSCustomCA} {
		t.Run(string(verified), func(t *testing.T) {
			v, d := egressTLSAfter(t, EgressTLS{Verify: verified}, EgressTLS{Verify: TLSOff})
			if v != "off" || d != "retry_unverified" {
				t.Errorf("got %s/%s, want off/retry_unverified", v, d)
			}
		})
	}
}

func TestAStrongerLaterCallKeepsTheWeakerPosture(t *testing.T) {
	v, d := egressTLSAfter(t, EgressTLS{Verify: TLSOff, Downgrade: DowngradeRetryUnverified}, EgressTLS{Verify: TLSFull})
	if v != "off" || d != "retry_unverified" {
		t.Errorf("got %s/%s, want off/retry_unverified", v, d)
	}
}

func TestACustomCaCallAfterAFullOneIsNotADowngrade(t *testing.T) {
	// Both were checked: the weaker posture is kept, but nothing was dropped.
	v, d := egressTLSAfter(t, EgressTLS{Verify: TLSFull}, EgressTLS{Verify: TLSCustomCA})
	if v != "custom_ca" || d != "none" {
		t.Errorf("got %s/%s, want custom_ca/none", v, d)
	}
}

func TestAnExplicitRetryUnverifiedSticks(t *testing.T) {
	v, d := egressTLSAfter(t, EgressTLS{Verify: TLSOff, Downgrade: DowngradeRetryUnverified}, EgressTLS{Verify: TLSOff})
	if v != "off" || d != "retry_unverified" {
		t.Errorf("got %s/%s, want off/retry_unverified", v, d)
	}
}

func TestAVerifiedCallAfterADowngradeDoesNotUndoIt(t *testing.T) {
	// full, then off (detected), then full again: the span still says off and
	// retry_unverified.
	v, d := egressTLSAfter(t, EgressTLS{Verify: TLSFull}, EgressTLS{Verify: TLSOff}, EgressTLS{Verify: TLSFull})
	if v != "off" || d != "retry_unverified" {
		t.Errorf("got %s/%s, want off/retry_unverified", v, d)
	}
}

func TestASwitchToPlainHttpIsNotADowngrade(t *testing.T) {
	// A router falling back to a local http:// server is a new URL, not a retry.
	v, d := egressTLSAfter(t, EgressTLS{Verify: TLSFull}, EgressTLS{Verify: TLSNotTLS})
	if v != "not_tls" || d != "none" {
		t.Errorf("got %s/%s, want not_tls/none", v, d)
	}
}

func TestALaterOffAfterNotTlsIsNotADowngrade(t *testing.T) {
	// Nothing was verified to drop: not_tls is kept and no downgrade is invented.
	v, d := egressTLSAfter(t, EgressTLS{Verify: TLSNotTLS}, EgressTLS{Verify: TLSOff})
	if v != "not_tls" || d != "none" {
		t.Errorf("got %s/%s, want not_tls/none", v, d)
	}
}

func TestAnEarlierUnverifiedPostureMeansALaterOffIsNotADowngrade(t *testing.T) {
	// The span keeps no call history, only the weakest posture so far: after
	// full then not_tls it is not_tls, which is unverified, so a later off is
	// not detected as a downgrade.
	v, d := egressTLSAfter(t, EgressTLS{Verify: TLSFull}, EgressTLS{Verify: TLSNotTLS}, EgressTLS{Verify: TLSOff})
	if v != "not_tls" || d != "none" {
		t.Errorf("got %s/%s, want not_tls/none", v, d)
	}
}

func TestAnExplicitRetryWithNotTlsIsAccepted(t *testing.T) {
	// A caller that knows its plain-HTTP call is a retry says so itself.
	v, d := egressTLSAfter(t, EgressTLS{Verify: TLSNotTLS, Downgrade: DowngradeRetryUnverified})
	if v != "not_tls" || d != "retry_unverified" {
		t.Errorf("got %s/%s, want not_tls/retry_unverified", v, d)
	}
}

func TestRejectsAVerifiedCallMarkedAsADowngrade(t *testing.T) {
	for _, verified := range []EgressTLSVerify{TLSFull, TLSCustomCA} {
		t.Run(string(verified), func(t *testing.T) {
			tracer, exporter := tracing(t)
			withSpan(tracer, "chat gpt", func(span trace.Span) {
				err := MarkEgressTLS(span, EgressTLS{Verify: verified, Downgrade: DowngradeRetryUnverified})
				if err == nil || !strings.Contains(err.Error(), "retry_unverified") {
					t.Errorf("err = %v, want one naming retry_unverified", err)
				}
			})
			noEgressTLSWritten(t, exporter)
		})
	}
}

func TestAWrongTypeEarlierEgressTlsValueIsIgnored(t *testing.T) {
	// An earlier value that is not a string counts as absent: a slice holding
	// "full" is not a verified call, so off after it is not a downgrade, and a
	// slice holding "not_tls" is not a weaker posture to keep.
	for _, earlier := range []string{"full", "not_tls"} {
		t.Run(earlier, func(t *testing.T) {
			tracer, exporter := tracing(t)
			withSpan(tracer, "chat gpt", func(span trace.Span) {
				span.SetAttributes(
					attribute.StringSlice(KeyEgressTLSVerify, []string{earlier}),
					attribute.StringSlice(KeyEgressTLSDowngrade, []string{"retry_unverified"}),
				)
				if err := MarkEgressTLS(span, EgressTLS{Verify: TLSOff}); err != nil {
					t.Error(err)
				}
			})
			if v, d := egressTLSPair(t, exporter); v != "off" || d != "none" {
				t.Errorf("got %s/%s, want off/none", v, d)
			}
		})
	}
}

func TestAnUnreadableSpanTakesEachEgressTlsCallAsGiven(t *testing.T) {
	// A limit, not a goal: with nothing to merge with, a later call overwrites
	// and a downgrade can't be detected. Real SDK spans are readable.
	span := newOpaqueSpan()
	for _, c := range []EgressTLS{{Verify: TLSFull}, {Verify: TLSOff}} {
		if err := MarkEgressTLS(span, c); err != nil {
			t.Fatal(err)
		}
	}
	w := span.written
	if len(w) != 2 || w[KeyEgressTLSVerify].AsString() != "off" || w[KeyEgressTLSDowngrade].AsString() != "none" {
		t.Errorf("written = %v, want the second call as given", w)
	}
}

func TestEgressTlsIsANoOpOnANonRecordingSpanEvenWithBadInput(t *testing.T) {
	span := &attrSpySpan{}
	if err := MarkEgressTLS(span, EgressTLS{Verify: "yes", Downgrade: "retry"}); err != nil {
		t.Error(err)
	}
	if len(span.written) != 0 {
		t.Errorf("attributes written: %v", span.written)
	}
}

func TestEgressGroupInTheManifestMatchesTheKeysModule(t *testing.T) {
	m := evManifest(t)
	var group struct {
		Attributes []string `json:"attributes"`
	}
	if err := json.Unmarshal(m["egress"], &group); err != nil {
		t.Fatal(err)
	}
	want := []string{KeyEgressTLSVerify, KeyEgressTLSDowngrade}
	if !slices.Equal(group.Attributes, want) {
		t.Errorf("egress.attributes = %v, want %v", group.Attributes, want)
	}
	var attrsList []string
	if err := json.Unmarshal(m["attributes"], &attrsList); err != nil {
		t.Fatal(err)
	}
	for _, k := range want {
		if !slices.Contains(attrsList, k) {
			t.Errorf("%s is not in the manifest attributes", k)
		}
	}
	var defined []string
	for _, s := range definedStrings(t) {
		if strings.HasPrefix(s, "trustabl.egress.") {
			defined = append(defined, s)
		}
	}
	slices.Sort(defined)
	sortedWant := slices.Sorted(slices.Values(want))
	if !slices.Equal(defined, sortedWant) {
		t.Errorf("keys.go defines %v, want %v", defined, sortedWant)
	}
}

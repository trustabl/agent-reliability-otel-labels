package otellabels

// Agent handoff: in what form did an agent take in context handed over by
// another agent, and was it checked on the receiving side before use?
// Mirrors python/tests/test_agent_handoff.py.
//
// arXiv 2611.34278 ("Latent-in-the-Middle"): a target model follows injected
// instructions far more often when its context arrives as another model's
// translated KV cache than as text. Its mitigation is a guard on the receiving
// side.

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

var (
	unguarded         = AgentHandoff{Medium: MediumKVCache, Mapper: MapperNone, TargetGuard: TargetGuardNone}
	guardedProjection = AgentHandoff{Medium: MediumHiddenState, Mapper: MapperPinned, TargetGuard: TargetGuardApplied}
	textHandoff       = AgentHandoff{Medium: MediumText}
)

// handoffAfter marks each call in order on one fresh span and returns its
// medium, mapper and target_guard ("" where absent or not a string).
func handoffAfter(t *testing.T, calls ...AgentHandoff) [3]string {
	t.Helper()
	tracer, exporter := tracing(t)
	withSpan(tracer, "invoke_agent researcher", func(span trace.Span) {
		for _, c := range calls {
			if err := MarkAgentHandoff(span, c); err != nil {
				t.Errorf("MarkAgentHandoff(%+v) = %v", c, err)
			}
		}
	})
	return handoffLabels(finished(t, exporter).Attributes)
}

func handoffLabels(kvs []attribute.KeyValue) [3]string {
	a := attrs(kvs)
	return [3]string{a[KeyAgentHandoffMedium].AsString(), a[KeyAgentHandoffMapper].AsString(), a[KeyAgentHandoffTargetGuard].AsString()}
}

// handoffRejected checks that the call returns an error containing want and
// writes nothing.
func handoffRejected(t *testing.T, want string, call AgentHandoff) {
	t.Helper()
	tracer, exporter := tracing(t)
	withSpan(tracer, "invoke_agent researcher", func(span trace.Span) {
		if err := MarkAgentHandoff(span, call); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("MarkAgentHandoff(%+v) = %v, want an error containing %q", call, err, want)
		}
	})
	for k := range attrs(finished(t, exporter).Attributes) {
		if strings.HasPrefix(k, "trustabl.agent_handoff.") {
			t.Errorf("%s written for a rejected call", k)
		}
	}
}

func TestWritesAllThreeAgentHandoffLabels(t *testing.T) {
	call := unguarded
	call.TargetGuard = TargetGuardApplied
	if got := handoffAfter(t, call); got != [3]string{"kv_cache", "none", "applied"} {
		t.Errorf("got %v, want kv_cache/none/applied", got)
	}
}

func TestTextWritesOnlyTheMedium(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "invoke_agent researcher", func(span trace.Span) {
		if err := MarkAgentHandoff(span, textHandoff); err != nil {
			t.Error(err)
		}
	})
	a := attrs(finished(t, exporter).Attributes)
	if a[KeyAgentHandoffMedium].AsString() != "text" {
		t.Errorf("medium = %v, want text", a[KeyAgentHandoffMedium].Emit())
	}
	for _, k := range []string{KeyAgentHandoffMapper, KeyAgentHandoffTargetGuard} {
		if _, ok := a[k]; ok {
			t.Errorf("%s written for a text handoff", k)
		}
	}
}

func TestRejectsAnInvalidAgentHandoffValue(t *testing.T) {
	for name, c := range map[string]struct {
		label string
		call  AgentHandoff
	}{
		"medium latent":         {"medium", AgentHandoff{Medium: "latent", Mapper: MapperNone, TargetGuard: TargetGuardNone}},
		"medium KV_CACHE":       {"medium", AgentHandoff{Medium: "KV_CACHE", Mapper: MapperNone, TargetGuard: TargetGuardNone}},
		"mapper not_applicable": {"mapper", AgentHandoff{Medium: MediumKVCache, Mapper: "not_applicable", TargetGuard: TargetGuardNone}},
		"target_guard absent":   {"target_guard", AgentHandoff{Medium: MediumKVCache, Mapper: MapperNone, TargetGuard: "absent"}},
	} {
		t.Run(name, func(t *testing.T) { handoffRejected(t, "agent handoff "+c.label, c.call) })
	}
}

func TestRejectsANonStringAgentHandoffValue(t *testing.T) {
	// Go's types rule out Python's list, dict and boolean cases: every field
	// is a string. A Medium left out is "", rejected like Python's None.
	handoffRejected(t, "agent handoff medium", AgentHandoff{Mapper: MapperNone, TargetGuard: TargetGuardNone})
}

func TestRejectsTextWithAMapperOrTargetGuard(t *testing.T) {
	for name, call := range map[string]AgentHandoff{
		"mapper":       {Medium: MediumText, Mapper: MapperNone},
		"target_guard": {Medium: MediumText, TargetGuard: TargetGuardApplied},
		"both":         {Medium: MediumText, Mapper: MapperPinned, TargetGuard: TargetGuardNone},
	} {
		t.Run(name, func(t *testing.T) { handoffRejected(t, "takes no mapper or target_guard", call) })
	}
}

func TestRejectsANonTextMediumWithoutMapperOrTargetGuard(t *testing.T) {
	for name, call := range map[string]AgentHandoff{
		"mapper only":       {Medium: MediumHiddenState, Mapper: MapperNone},
		"target_guard only": {Medium: MediumHiddenState, TargetGuard: TargetGuardNone},
		"neither":           {Medium: MediumHiddenState},
	} {
		t.Run(name, func(t *testing.T) { handoffRejected(t, "needs both mapper and target_guard", call) })
	}
}

func TestANonTextCallAfterTextReplacesIt(t *testing.T) {
	later := AgentHandoff{Medium: MediumHiddenState, Mapper: MapperUnpinned, TargetGuard: TargetGuardNone}
	if got := handoffAfter(t, textHandoff, later); got != [3]string{"hidden_state", "unpinned", "none"} {
		t.Errorf("got %v, want hidden_state/unpinned/none", got)
	}
}

func TestATextCallAfterANonTextOneWritesNothing(t *testing.T) {
	if got := handoffAfter(t, unguarded, textHandoff); got != [3]string{"kv_cache", "none", "none"} {
		t.Errorf("got %v, want kv_cache/none/none", got)
	}
}

func TestTheSameMediumTwiceStays(t *testing.T) {
	guarded := unguarded
	guarded.TargetGuard = TargetGuardApplied
	if got := handoffAfter(t, guarded, guarded); got != [3]string{"kv_cache", "none", "applied"} {
		t.Errorf("got %v, want kv_cache/none/applied", got)
	}
}

func TestDifferingNonTextMediaBecomeOther(t *testing.T) {
	first := unguarded
	first.TargetGuard = TargetGuardApplied
	if got := handoffAfter(t, first, guardedProjection); got != [3]string{"other", "pinned", "applied"} {
		t.Errorf("got %v, want other/pinned/applied", got)
	}
}

func TestTheMapperKeepsTheRiskiest(t *testing.T) {
	call := func(m AgentHandoffMapper) AgentHandoff {
		return AgentHandoff{Medium: MediumHiddenState, Mapper: m, TargetGuard: TargetGuardApplied}
	}
	for _, tc := range []struct{ first, second, kept AgentHandoffMapper }{
		{MapperNone, MapperPinned, MapperPinned},
		{MapperPinned, MapperUnpinned, MapperUnpinned},
		{MapperUnpinned, MapperNone, MapperUnpinned},
	} {
		t.Run(string(tc.first)+" then "+string(tc.second), func(t *testing.T) {
			want := [3]string{"hidden_state", string(tc.kept), "applied"}
			if got := handoffAfter(t, call(tc.first), call(tc.second)); got != want {
				t.Errorf("got %v, want %v", got, want)
			}
		})
	}
}

func TestANoneTargetGuardSticks(t *testing.T) {
	for _, tc := range [][2]AgentHandoffTargetGuard{
		{TargetGuardNone, TargetGuardApplied},
		{TargetGuardApplied, TargetGuardNone},
	} {
		t.Run(string(tc[0])+" then "+string(tc[1]), func(t *testing.T) {
			first, second := unguarded, unguarded
			first.TargetGuard, second.TargetGuard = tc[0], tc[1]
			if got := handoffAfter(t, first, second); got != [3]string{"kv_cache", "none", "none"} {
				t.Errorf("got %v, want kv_cache/none/none", got)
			}
		})
	}
}

// handoffMerged is D7's model of two calls on one span: text is the identity;
// otherwise equal media stay and differing ones become other, the riskier
// mapper wins and a none guard sticks.
func handoffMerged(a, b AgentHandoff) [3]string {
	if a.Medium == MediumText {
		a, b = b, a
	}
	if b.Medium == MediumText {
		return [3]string{string(a.Medium), string(a.Mapper), string(a.TargetGuard)}
	}
	medium, mapper, guard := a.Medium, a.Mapper, a.TargetGuard
	if a.Medium != b.Medium {
		medium = MediumOther
	}
	if slices.Index(agentHandoffMappers, b.Mapper) > slices.Index(agentHandoffMappers, a.Mapper) {
		mapper = b.Mapper
	}
	if b.TargetGuard == TargetGuardNone {
		guard = TargetGuardNone
	}
	return [3]string{string(medium), string(mapper), string(guard)}
}

func TestAgentHandoffMergeDoesNotDependOnCallOrder(t *testing.T) {
	calls := []AgentHandoff{textHandoff}
	for _, m := range []AgentHandoffMedium{MediumKVCache, MediumHiddenState, MediumOther} {
		for _, p := range agentHandoffMappers {
			for _, g := range agentHandoffTargetGuards {
				calls = append(calls, AgentHandoff{Medium: m, Mapper: p, TargetGuard: g})
			}
		}
	}
	for _, a := range calls {
		for _, b := range calls {
			want := handoffMerged(a, b)
			if ab, ba := handoffAfter(t, a, b), handoffAfter(t, b, a); ab != want || ba != want {
				t.Errorf("%+v then %+v = %v, reversed = %v, want %v", a, b, ab, ba, want)
			}
		}
	}
	// Fan-in: a guarded handoff between two others never clears the unguarded one.
	for _, order := range [][]AgentHandoff{
		{unguarded, guardedProjection, textHandoff}, {unguarded, textHandoff, guardedProjection},
		{guardedProjection, unguarded, textHandoff}, {guardedProjection, textHandoff, unguarded},
		{textHandoff, unguarded, guardedProjection}, {textHandoff, guardedProjection, unguarded},
	} {
		if got := handoffAfter(t, order...); got != [3]string{"other", "pinned", "none"} {
			t.Errorf("%+v = %v, want other/pinned/none", order, got)
		}
	}
}

func TestAWrongTypeEarlierAgentHandoffValueIsIgnored(t *testing.T) {
	// A recorded value that is not one of its strings (a slice, or an unknown
	// string such as "latent") counts as absent, key by key.
	for name, earlier := range map[string][]attribute.KeyValue{
		"all slices": {
			attribute.StringSlice(KeyAgentHandoffMedium, []string{"kv_cache"}),
			attribute.StringSlice(KeyAgentHandoffMapper, []string{"unpinned"}),
			attribute.StringSlice(KeyAgentHandoffTargetGuard, []string{"none"}),
		},
		"medium string, others slices": {
			attribute.String(KeyAgentHandoffMedium, "kv_cache"),
			attribute.StringSlice(KeyAgentHandoffMapper, []string{"unpinned"}),
			attribute.StringSlice(KeyAgentHandoffTargetGuard, []string{"none"}),
		},
		"unknown medium": {
			attribute.String(KeyAgentHandoffMedium, "latent"),
			attribute.String(KeyAgentHandoffMapper, "unpinned"),
			attribute.String(KeyAgentHandoffTargetGuard, "none"),
		},
	} {
		t.Run(name, func(t *testing.T) {
			tracer, exporter := tracing(t)
			withSpan(tracer, "invoke_agent researcher", func(span trace.Span) {
				span.SetAttributes(earlier...)
				if err := MarkAgentHandoff(span, AgentHandoff{Medium: MediumKVCache, Mapper: MapperPinned, TargetGuard: TargetGuardApplied}); err != nil {
					t.Error(err)
				}
			})
			if got := handoffLabels(finished(t, exporter).Attributes); got != [3]string{"kv_cache", "pinned", "applied"} {
				t.Errorf("got %v, want kv_cache/pinned/applied", got)
			}
		})
	}
}

func TestAnUnreadableSpanTakesEachAgentHandoffCallAsGiven(t *testing.T) {
	// A limit, not a goal: with nothing to merge with, the last non-text call
	// wins. A text call writes nothing there: it never lowers a medium, even
	// one it cannot see. Real SDK spans are readable.
	span := newOpaqueSpan()
	if err := MarkAgentHandoff(span, textHandoff); err != nil {
		t.Fatal(err)
	}
	if len(span.written) != 0 {
		t.Errorf("a text call on an unreadable span wrote %v", span.written)
	}
	for _, c := range []AgentHandoff{unguarded, guardedProjection, textHandoff} {
		if err := MarkAgentHandoff(span, c); err != nil {
			t.Fatal(err)
		}
	}
	w := span.written
	if len(w) != 3 || w[KeyAgentHandoffMedium].AsString() != "hidden_state" ||
		w[KeyAgentHandoffMapper].AsString() != "pinned" || w[KeyAgentHandoffTargetGuard].AsString() != "applied" {
		t.Errorf("written = %v, want the second call as given", w)
	}
}

func TestNoActiveSpanIsASilentNoOpForAgentHandoff(t *testing.T) {
	if err := MarkAgentHandoff(nil, unguarded); err != nil {
		t.Error(err)
	}
}

func TestAgentHandoffIsANoOpOnANonRecordingSpanEvenWithBadInput(t *testing.T) {
	span := &attrSpySpan{}
	if err := MarkAgentHandoff(span, AgentHandoff{Medium: "latent", Mapper: "x"}); err != nil {
		t.Error(err)
	}
	if len(span.written) != 0 {
		t.Errorf("attributes written: %v", span.written)
	}
}

func TestAgentHandoffGroupInTheManifestMatchesTheKeysModule(t *testing.T) {
	m := evManifest(t)
	var group struct {
		Attributes []string `json:"attributes"`
	}
	if err := json.Unmarshal(m["agent_handoff"], &group); err != nil {
		t.Fatal(err)
	}
	want := []string{KeyAgentHandoffMedium, KeyAgentHandoffMapper, KeyAgentHandoffTargetGuard}
	if !slices.Equal(group.Attributes, want) {
		t.Errorf("agent_handoff.attributes = %v, want %v", group.Attributes, want)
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
		if strings.HasPrefix(s, "trustabl.agent_handoff.") {
			defined = append(defined, s)
		}
	}
	slices.Sort(defined)
	sortedWant := slices.Sorted(slices.Values(want))
	if !slices.Equal(defined, sortedWant) {
		t.Errorf("keys.go defines %v, want %v", defined, sortedWant)
	}
}

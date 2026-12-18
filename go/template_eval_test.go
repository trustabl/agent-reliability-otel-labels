package otellabels

// Template evaluation: did a template engine evaluate outside text, and how
// many times? Mirrors python/tests/test_template_eval.py.
// TestNoActiveSpanIsASilentNoOp lives in noop_test.go.

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

var okTemplateEval = TemplateEval{InputOrigin: TemplateEvalOperator, RenderPasses: 1, Renderer: TemplateEvalTaskRunner}

func templateEvalAttrs(t *testing.T, exporter *tracetest.InMemoryExporter) map[string]attribute.Value {
	t.Helper()
	return attrs(finished(t, exporter).Attributes)
}

func TestWritesTheFourTemplateEvalLabels(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "execute_task", func(span trace.Span) {
		if err := MarkTemplateEval(span, TemplateEval{InputOrigin: TemplateEvalExternalContent, RenderPasses: 2, Renderer: TemplateEvalTaskRunner, ContextSecrets: true}); err != nil {
			t.Error(err)
		}
	})
	a := templateEvalAttrs(t, exporter)
	if got := a[KeyTemplateEvalInputOrigin].AsString(); got != "external_content" {
		t.Errorf("input_origin = %q, want external_content", got)
	}
	if v := a[KeyTemplateEvalRenderPasses]; v.Type() != attribute.INT64 || v.AsInt64() != 2 {
		t.Errorf("render_passes = %v, want int 2", v.Emit())
	}
	if got := a[KeyTemplateEvalRenderer].AsString(); got != "task_runner" {
		t.Errorf("renderer = %q, want task_runner", got)
	}
	if v := a[KeyTemplateEvalContextSecrets]; v.Type() != attribute.BOOL || !v.AsBool() {
		t.Errorf("context_secrets = %v, want bool true", v.Emit())
	}
}

func TestRejectsAnInvalidTemplateEvalValue(t *testing.T) {
	// Go's types rule out Python's 1.5, True, "yes", list and dict cases:
	// RenderPasses is an int, ContextSecrets a bool and the enums strings. A field left out is its zero value, which
	// is rejected like Python's None.
	for name, c := range map[string]struct {
		field string
		mod   func(*TemplateEval)
	}{
		"origin user":      {"input origin", func(e *TemplateEval) { e.InputOrigin = "user" }},
		"renderer jinja":   {"renderer", func(e *TemplateEval) { e.Renderer = "jinja" }},
		"passes 0":         {"render passes", func(e *TemplateEval) { e.RenderPasses = 0 }},
		"passes negative":  {"render passes", func(e *TemplateEval) { e.RenderPasses = -1 }},
		"origin missing":   {"input origin", func(e *TemplateEval) { e.InputOrigin = "" }},
		"renderer missing": {"renderer", func(e *TemplateEval) { e.Renderer = "" }},
	} {
		t.Run(name, func(t *testing.T) {
			tracer, exporter := tracing(t)
			te := okTemplateEval
			c.mod(&te)
			withSpan(tracer, "execute_task", func(span trace.Span) {
				err := MarkTemplateEval(span, te)
				if err == nil || !strings.Contains(err.Error(), c.field) {
					t.Errorf("err = %v, want one naming %q", err, c.field)
				}
			})
			for k := range templateEvalAttrs(t, exporter) {
				if strings.HasPrefix(k, "trustabl.template_eval.") {
					t.Errorf("%s written for an invalid value", k)
				}
			}
		})
	}
}

func TestASecondFieldMergesIntoTheSpan(t *testing.T) {
	// Differing origins become mixed, passes keep the highest, secrets stick,
	// the renderer with more passes stays.
	tracer, exporter := tracing(t)
	withSpan(tracer, "execute_task", func(span trace.Span) {
		_ = MarkTemplateEval(span, TemplateEval{InputOrigin: TemplateEvalOperator, RenderPasses: 2, Renderer: TemplateEvalTaskRunner, ContextSecrets: true})
		_ = MarkTemplateEval(span, TemplateEval{InputOrigin: TemplateEvalModelOutput, RenderPasses: 1, Renderer: TemplateEvalDecorator, ContextSecrets: false})
	})
	a := templateEvalAttrs(t, exporter)
	if got := a[KeyTemplateEvalInputOrigin].AsString(); got != "mixed" {
		t.Errorf("input_origin = %q, want mixed", got)
	}
	if got := a[KeyTemplateEvalRenderPasses].AsInt64(); got != 2 {
		t.Errorf("render_passes = %d, want 2", got)
	}
	if !a[KeyTemplateEvalContextSecrets].AsBool() {
		t.Error("context_secrets = false, want the earlier true to stick")
	}
	if got := a[KeyTemplateEvalRenderer].AsString(); got != "task_runner" {
		t.Errorf("renderer = %q, want task_runner", got)
	}
}

func TestTheSameOriginTwiceStaysThatOrigin(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "execute_task", func(span trace.Span) {
		first, second := okTemplateEval, okTemplateEval
		first.InputOrigin, second.InputOrigin, second.RenderPasses = TemplateEvalRunConf, TemplateEvalRunConf, 3
		_ = MarkTemplateEval(span, first)
		_ = MarkTemplateEval(span, second)
	})
	a := templateEvalAttrs(t, exporter)
	if got := a[KeyTemplateEvalInputOrigin].AsString(); got != "run_conf" {
		t.Errorf("input_origin = %q, want run_conf", got)
	}
	if got := a[KeyTemplateEvalRenderPasses].AsInt64(); got != 3 {
		t.Errorf("render_passes = %d, want 3", got)
	}
}

func TestTheRendererThatRanTheExtraPassIsKept(t *testing.T) {
	// Airflow CVE-2026-120353: the runner rendered once, the decorator again.
	tracer, exporter := tracing(t)
	withSpan(tracer, "execute_task", func(span trace.Span) {
		again := okTemplateEval
		again.RenderPasses, again.Renderer = 2, TemplateEvalDecorator
		_ = MarkTemplateEval(span, okTemplateEval)
		_ = MarkTemplateEval(span, again)
	})
	a := templateEvalAttrs(t, exporter)
	if got := a[KeyTemplateEvalRenderPasses].AsInt64(); got != 2 {
		t.Errorf("render_passes = %d, want 2", got)
	}
	if got := a[KeyTemplateEvalRenderer].AsString(); got != "decorator" {
		t.Errorf("renderer = %q, want decorator", got)
	}
}

func TestATieOnPassesKeepsTheEarlierRenderer(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "execute_task", func(span trace.Span) {
		first, second := okTemplateEval, okTemplateEval
		first.RenderPasses, second.RenderPasses, second.Renderer = 2, 2, TemplateEvalHarness
		_ = MarkTemplateEval(span, first)
		_ = MarkTemplateEval(span, second)
	})
	a := templateEvalAttrs(t, exporter)
	if got := a[KeyTemplateEvalRenderPasses].AsInt64(); got != 2 {
		t.Errorf("render_passes = %d, want 2", got)
	}
	if got := a[KeyTemplateEvalRenderer].AsString(); got != "task_runner" {
		t.Errorf("renderer = %q, want task_runner", got)
	}
}

func TestThreeCallsMergeIntoOneAnswer(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "execute_task", func(span trace.Span) {
		_ = MarkTemplateEval(span, TemplateEval{InputOrigin: TemplateEvalOperator, RenderPasses: 1, Renderer: TemplateEvalTaskRunner})
		_ = MarkTemplateEval(span, TemplateEval{InputOrigin: TemplateEvalOperator, RenderPasses: 2, Renderer: TemplateEvalDecorator})
		_ = MarkTemplateEval(span, TemplateEval{InputOrigin: TemplateEvalRunConf, RenderPasses: 2, Renderer: TemplateEvalHarness, ContextSecrets: true})
	})
	a := templateEvalAttrs(t, exporter)
	if got := a[KeyTemplateEvalInputOrigin].AsString(); got != "mixed" {
		t.Errorf("input_origin = %q, want mixed", got)
	}
	if got := a[KeyTemplateEvalRenderPasses].AsInt64(); got != 2 {
		t.Errorf("render_passes = %d, want 2", got)
	}
	if got := a[KeyTemplateEvalRenderer].AsString(); got != "decorator" {
		t.Errorf("renderer = %q, want decorator", got)
	}
	if !a[KeyTemplateEvalContextSecrets].AsBool() {
		t.Error("context_secrets = false, want true")
	}
}

func TestMixedStaysMixedWhenAnEarlierOriginReturns(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "execute_task", func(span trace.Span) {
		other := okTemplateEval
		other.InputOrigin = TemplateEvalRunConf
		_ = MarkTemplateEval(span, okTemplateEval)
		_ = MarkTemplateEval(span, other)
		_ = MarkTemplateEval(span, okTemplateEval)
	})
	if got := templateEvalAttrs(t, exporter)[KeyTemplateEvalInputOrigin].AsString(); got != "mixed" {
		t.Errorf("input_origin = %q, want mixed", got)
	}
}

func TestAWrongTypeEarlierPassCountIsIgnored(t *testing.T) {
	// An earlier pass count that is not an integer counts as absent: the new
	// call's passes and renderer win.
	tracer, exporter := tracing(t)
	withSpan(tracer, "execute_task", func(span trace.Span) {
		span.SetAttributes(
			attribute.String(KeyTemplateEvalInputOrigin, "operator"),
			attribute.String(KeyTemplateEvalRenderPasses, "3"),
			attribute.String(KeyTemplateEvalRenderer, "task_runner"),
		)
		again := okTemplateEval
		again.RenderPasses, again.Renderer = 2, TemplateEvalDecorator
		_ = MarkTemplateEval(span, again)
	})
	a := templateEvalAttrs(t, exporter)
	if v := a[KeyTemplateEvalRenderPasses]; v.Type() != attribute.INT64 || v.AsInt64() != 2 {
		t.Errorf("render_passes = %v, want int 2", v.Emit())
	}
	if got := a[KeyTemplateEvalRenderer].AsString(); got != "decorator" {
		t.Errorf("renderer = %q, want decorator", got)
	}
}

func TestASpanWhoseAttributesCannotBeReadTakesEachCallAsGiven(t *testing.T) {
	// A limit, not a goal: with nothing to merge with, a later call overwrites.
	span := newOpaqueSpan()
	if err := MarkTemplateEval(span, TemplateEval{InputOrigin: TemplateEvalModelOutput, RenderPasses: 2, Renderer: TemplateEvalDecorator, ContextSecrets: true}); err != nil {
		t.Fatal(err)
	}
	if err := MarkTemplateEval(span, okTemplateEval); err != nil {
		t.Fatal(err)
	}
	w := span.written
	if w[KeyTemplateEvalInputOrigin].AsString() != "operator" || w[KeyTemplateEvalRenderPasses].AsInt64() != 1 ||
		w[KeyTemplateEvalRenderer].AsString() != "task_runner" || w[KeyTemplateEvalContextSecrets].AsBool() {
		t.Errorf("written = %v, want the second call as given", w)
	}
}

// attrSpySpan is a non-recording span that remembers any attribute written to it.
type attrSpySpan struct {
	noop.Span
	written []attribute.KeyValue
}

func (s *attrSpySpan) SetAttributes(kv ...attribute.KeyValue) { s.written = append(s.written, kv...) }

func TestTemplateEvalIsANoOpOnANonRecordingSpanEvenWithBadInput(t *testing.T) {
	span := &attrSpySpan{}
	if err := MarkTemplateEval(span, TemplateEval{InputOrigin: "user", RenderPasses: 0, Renderer: "jinja"}); err != nil {
		t.Error(err)
	}
	if len(span.written) != 0 {
		t.Errorf("attributes written: %v", span.written)
	}
}

func TestTemplateEvalGroupInTheManifestMatchesTheKeysModule(t *testing.T) {
	m := evManifest(t)
	var group struct {
		Attributes []string `json:"attributes"`
	}
	if err := json.Unmarshal(m["template_eval"], &group); err != nil {
		t.Fatal(err)
	}
	want := []string{KeyTemplateEvalInputOrigin, KeyTemplateEvalRenderPasses, KeyTemplateEvalRenderer, KeyTemplateEvalContextSecrets}
	if !slices.Equal(group.Attributes, want) {
		t.Errorf("template_eval.attributes = %v, want %v", group.Attributes, want)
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
		if strings.HasPrefix(s, "trustabl.template_eval.") {
			defined = append(defined, s)
		}
	}
	slices.Sort(defined)
	sortedWant := slices.Sorted(slices.Values(want))
	if !slices.Equal(defined, sortedWant) {
		t.Errorf("keys.go defines %v, want %v", defined, sortedWant)
	}
}

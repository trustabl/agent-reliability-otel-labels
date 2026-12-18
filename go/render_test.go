package otellabels

// Render events: one per display. Mirrors python/tests/test_render.py.
// TestNoActiveSpanIsASilentNoOp lives in noop_test.go.

import (
	"testing"

	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

func renderEvents(t *testing.T, exporter *tracetest.InMemoryExporter) []map[string]string {
	t.Helper()
	var out []map[string]string
	for _, e := range finished(t, exporter).Events {
		if e.Name != EventRender {
			t.Errorf("unexpected event %q", e.Name)
		}
		m := map[string]string{}
		for key, value := range attrs(e.Attributes) {
			m[key] = value.Emit()
		}
		out = append(out, m)
	}
	return out
}

func TestWritesOneRenderEvent(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "chat_turn", func(span trace.Span) {
		_ = MarkRender(span, Render{Surface: RenderChatFinal, Origin: OriginModelOutput, Mode: RenderRawHTML, RendererPrivilege: RendererNodeIntegration})
	})
	evs := renderEvents(t, exporter)
	if len(evs) != 1 {
		t.Fatalf("%d events, want 1", len(evs))
	}
	want := map[string]string{KeyRenderSurface: "chat_final", KeyRenderOrigin: "model_output", KeyRenderMode: "raw_html", KeyRenderRendererPrivilege: "node_integration"}
	if len(evs[0]) != len(want) {
		t.Errorf("attributes = %v, want %v", evs[0], want)
	}
	for k, v := range want {
		if evs[0][k] != v {
			t.Errorf("%s = %q, want %q", k, evs[0][k], v)
		}
	}
}

func TestOptionalRenderLabelsAreLeftOutWhenNotGiven(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "chat_turn", func(span trace.Span) {
		// Go reads an empty LinkScheme or RendererPrivilege as "not given",
		// as it does for side_effect, so "" is left out instead of rejected.
		// Python and TypeScript reject "" (test_rejects_an_unknown_render_value).
		_ = MarkRender(span, Render{Surface: RenderChatStream, Origin: OriginModelOutput, Mode: RenderText, LinkScheme: "", RendererPrivilege: ""})
	})
	evs := renderEvents(t, exporter)
	if len(evs) != 1 {
		t.Fatalf("%d events, want 1: an empty optional label must not be an error", len(evs))
	}
	ev := evs[0]
	for _, k := range []string{KeyRenderLinkScheme, KeyRenderRendererPrivilege} {
		if _, ok := ev[k]; ok {
			t.Errorf("%s written, want left out", k)
		}
	}
}

func TestEachDisplayIsItsOwnRenderEvent(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "chat_turn", func(span trace.Span) {
		_ = MarkRender(span, Render{Surface: RenderChatStream, Origin: OriginModelOutput, Mode: RenderText})
		_ = MarkRender(span, Render{Surface: RenderChatFinal, Origin: OriginModelOutput, Mode: RenderRawHTML})
	})
	evs := renderEvents(t, exporter)
	if len(evs) != 2 || evs[0][KeyRenderMode] != "text" || evs[1][KeyRenderMode] != "raw_html" {
		t.Errorf("events = %v, want text then raw_html", evs)
	}
}

func TestAStatusLinkRecordsItsSchemeCheck(t *testing.T) {
	tracer, exporter := tracing(t)
	withSpan(tracer, "chat_turn", func(span trace.Span) {
		_ = MarkRender(span, Render{Surface: RenderStatusLink, Origin: OriginAgentReported, Mode: RenderText, LinkScheme: LinkSchemeUnchecked})
	})
	if got := renderEvents(t, exporter)[0][KeyRenderLinkScheme]; got != "unchecked" {
		t.Errorf("link_scheme = %q, want unchecked", got)
	}
}

func TestRejectsAnUnknownRenderValue(t *testing.T) {
	base := Render{Surface: RenderChatFinal, Origin: OriginModelOutput, Mode: RenderText}
	cases := map[string]Render{}
	r := base
	r.Surface = "sidebar"
	cases["surface"] = r
	r = base
	r.Origin = "operator"
	cases["origin"] = r
	r = base
	r.Mode = "html"
	cases["mode"] = r
	r = base
	r.LinkScheme = "javascript"
	cases["link_scheme"] = r
	r = base
	r.RendererPrivilege = "root"
	cases["renderer_privilege"] = r
	r = base
	r.Surface = ""
	cases["surface_missing"] = r
	r = base
	r.Origin = ""
	cases["origin_missing"] = r
	r = base
	r.Mode = ""
	cases["mode_missing"] = r
	for name, bad := range cases {
		t.Run(name, func(t *testing.T) {
			tracer, exporter := tracing(t)
			var err error
			withSpan(tracer, "chat_turn", func(span trace.Span) { err = MarkRender(span, bad) })
			if err == nil {
				t.Error("want an error")
			}
			if n := len(finished(t, exporter).Events); n != 0 {
				t.Errorf("%d events written, want 0", n)
			}
		})
	}
}

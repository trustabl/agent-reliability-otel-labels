package otellabels

// One Go test for the Python test of this name in test_tool_span.py,
// test_run.py, test_authority.py, test_constraint.py, test_render.py, test_template_eval.py, test_egress_tls.py, test_trace_context.py and test_agent_handoff.py: Go test names are
// package-wide, so each Python module is a subtest.

import (
	"strings"
	"testing"

	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

func TestNoActiveSpanIsASilentNoOp(t *testing.T) {
	binding := Binding{ID: "openshell-seccomp-v3", Type: Sandbox, SHA256: strings.Repeat("a", 64), Version: "3.1.0", Required: true, Source: Entrypoint}
	t.Run("tool_span", func(t *testing.T) {
		if err := MarkToolSpan(nil, ToolCall{Args: map[string]any{"a": 1}, Result: map[string]any{}, Attempt: 1, SideEffect: Read}); err != nil {
			t.Error(err)
		}
	})
	t.Run("reasoning", func(t *testing.T) {
		if err := MarkReasoning(nil, Reasoning{Text: "compare both fares", Mode: ModeExplicitCot}); err != nil {
			t.Error(err)
		}
	})
	t.Run("run", func(t *testing.T) {
		NewRun("").MarkStart(nil)
		if err := MarkRunEnd(nil, FinalAnswer); err != nil {
			t.Error(err)
		}
		MarkHandoff(nil, "ho-1")
	})
	t.Run("authority", func(t *testing.T) {
		if err := BindAuthority(nil, []Binding{binding}); err != nil {
			t.Error(err)
		}
	})
	t.Run("constraint", func(t *testing.T) {
		MarkConstraint(nil, map[string]any{KeyConstraintDecision: "deny"})
	})
	t.Run("render", func(t *testing.T) {
		if err := MarkRender(nil, Render{Surface: RenderChatFinal, Origin: OriginModelOutput, Mode: RenderRawHTML}); err != nil {
			t.Error(err)
		}
	})
	t.Run("template_eval", func(t *testing.T) {
		if err := MarkTemplateEval(nil, TemplateEval{InputOrigin: TemplateEvalOperator, RenderPasses: 1, Renderer: TemplateEvalTaskRunner}); err != nil {
			t.Error(err)
		}
	})
	t.Run("egress_tls", func(t *testing.T) {
		if err := MarkEgressTLS(nil, EgressTLS{Verify: TLSOff}); err != nil {
			t.Error(err)
		}
	})
	t.Run("trace_context", func(t *testing.T) {
		if err := MarkTraceContext(nil, TraceContextSent{Hop: HopMCPServer, Carrier: CarrierNone}); err != nil {
			t.Error(err)
		}
	})
	t.Run("agent_handoff", func(t *testing.T) {
		if err := MarkAgentHandoff(nil, AgentHandoff{Medium: MediumKVCache, Mapper: MapperNone, TargetGuard: TargetGuardNone}); err != nil {
			t.Error(err)
		}
	})
}

// spySpan is a non-recording span that remembers any event written to it.
type spySpan struct {
	noop.Span
	events []string
}

func (s *spySpan) AddEvent(name string, _ ...trace.EventOption) { s.events = append(s.events, name) }

// One Go test for the Python test of this name in test_stop_labels.py and
// test_render.py; each Python module is a subtest.
func TestNoOpOnANonRecordingSpanEvenWithBadInput(t *testing.T) {
	t.Run("stop_labels", func(t *testing.T) {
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
	})
	t.Run("render", func(t *testing.T) {
		span := &spySpan{}
		bad := Render{Surface: "sidebar", Origin: "operator", Mode: "html", LinkScheme: "javascript", RendererPrivilege: "root"}
		if err := MarkRender(span, bad); err != nil {
			t.Error(err)
		}
		if len(span.events) != 0 {
			t.Errorf("events written: %v", span.events)
		}
	})
}

package otellabels

// One Go test for the Python test of this name in test_tool_span.py,
// test_run.py, test_authority.py, test_constraint.py and test_render.py: Go test names are package-wide, so each
// Python module is a subtest.

import (
	"strings"
	"testing"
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
}

package otellabels

// Template evaluation: did a template engine evaluate text from outside its
// author? Written on the span of the task or tool that rendered the field.
// Repeat calls on one span merge, so a dangerous earlier field is never
// overwritten. Only enums, a count and a boolean are recorded, never the
// template or its values.

import (
	"fmt"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// TemplateEval is one template-field evaluation.
type TemplateEval struct {
	// InputOrigin is where the template text itself came from, not the values
	// it inserts ({{ dag_run.conf.x }} in an author's template is operator).
	// Text built at run time by another component is mixed unless known
	// constant.
	InputOrigin TemplateEvalInputOrigin
	// RenderPasses is the field's total engine passes, counting passes made by
	// other components: re-rendering an already-rendered field writes the
	// earlier count + 1.
	RenderPasses int
	Renderer     TemplateEvalRenderer
	// ContextSecrets says the template context could reach connections,
	// variables or the environment.
	ContextSecrets bool
}

// MarkTemplateEval records one evaluation on this span. An invalid value
// returns an error and writes nothing.
//
// A second call on the same span merges with the first: differing origins
// become mixed, passes keep the highest, ContextSecrets true sticks, and the
// renderer comes from the call that ran the most passes (the earlier one on a
// tie). A span whose attributes cannot be read has nothing to merge with, so
// each call is written as given.
func MarkTemplateEval(span trace.Span, t TemplateEval) error {
	if unusable(span) {
		return nil
	}
	if err := checkEnum("template_eval input origin", t.InputOrigin, templateEvalInputOrigins); err != nil {
		return err
	}
	if err := checkEnum("template_eval renderer", t.Renderer, templateEvalRenderers); err != nil {
		return err
	}
	if t.RenderPasses < 1 {
		return fmt.Errorf("otellabels: template_eval render passes must be an integer >= 1, got %d", t.RenderPasses)
	}
	origin, passes, secrets, renderer := string(t.InputOrigin), int64(t.RenderPasses), t.ContextSecrets, string(t.Renderer)
	if v, found, _ := existing(span, KeyTemplateEvalInputOrigin); found {
		if v.AsString() != origin {
			origin = string(TemplateEvalMixed)
		}
		if s, ok, _ := existing(span, KeyTemplateEvalContextSecrets); ok && s.Type() == attribute.BOOL && s.AsBool() {
			secrets = true
		}
		// The call with more passes names the renderer; the earlier one on a tie.
		if p, ok, _ := existing(span, KeyTemplateEvalRenderPasses); ok && p.Type() == attribute.INT64 && p.AsInt64() >= passes {
			passes = p.AsInt64()
			if r, ok, _ := existing(span, KeyTemplateEvalRenderer); ok && r.Type() == attribute.STRING {
				renderer = r.AsString()
			}
		}
	}
	safely(func() {
		span.SetAttributes(
			attribute.String(KeyTemplateEvalInputOrigin, origin),
			attribute.Int64(KeyTemplateEvalRenderPasses, passes),
			attribute.String(KeyTemplateEvalRenderer, renderer),
			attribute.Bool(KeyTemplateEvalContextSecrets, secrets),
		)
	})
	return nil
}

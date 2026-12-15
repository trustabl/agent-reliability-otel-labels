/**
 * Template evaluation: did a template engine evaluate text from outside its author?
 *
 * Written on the span of the task or tool that rendered the field. Repeat calls
 * on one span merge, so a dangerous earlier field is never overwritten. Only
 * enums, a count and a boolean are recorded, never the template or its values.
 */

import type { Span } from "@opentelemetry/api";

import {
  TEMPLATE_EVAL_CONTEXT_SECRETS,
  TEMPLATE_EVAL_INPUT_ORIGIN,
  TEMPLATE_EVAL_INPUT_ORIGINS,
  TEMPLATE_EVAL_RENDER_PASSES,
  TEMPLATE_EVAL_RENDERER,
  TEMPLATE_EVAL_RENDERERS,
  type TemplateEvalInputOrigin,
  type TemplateEvalRenderer,
} from "./keys.js";
import { UNREADABLE, checkEnum, existing, isUnusable } from "./spans.js";

export interface TemplateEval {
  /**
   * Where the template text itself came from, not the values it inserts
   * (`{{ dag_run.conf.x }}` in an author's template is "operator"). Text built
   * at run time by another component is "mixed" unless known constant.
   */
  readonly inputOrigin: TemplateEvalInputOrigin;
  /**
   * The field's total engine passes, counting passes made by other components:
   * re-rendering an already-rendered field writes the earlier count + 1.
   */
  readonly renderPasses: number;
  readonly renderer: TemplateEvalRenderer;
  /** The template context could reach connections, variables or the environment. */
  readonly contextSecrets: boolean;
}

/**
 * Record one template-field evaluation on this span. An invalid value throws
 * RangeError and writes nothing.
 *
 * A second call on the same span merges with the first: differing origins
 * become "mixed", passes keep the highest, contextSecrets true sticks, and the
 * renderer comes from the call that ran the most passes (the earlier one on a
 * tie). A span whose attributes cannot be read has nothing to merge with, so
 * each call is written as given.
 */
export function markTemplateEval(span: Span | undefined, t: TemplateEval): void {
  if (isUnusable(span)) return;
  checkEnum("template_eval input origin", t.inputOrigin, TEMPLATE_EVAL_INPUT_ORIGINS);
  checkEnum("template_eval renderer", t.renderer, TEMPLATE_EVAL_RENDERERS);
  if (typeof t.renderPasses !== "number" || !Number.isInteger(t.renderPasses) || t.renderPasses < 1) {
    throw new RangeError(`template_eval render passes must be an integer >= 1, got ${String(t.renderPasses)}`);
  }
  if (typeof t.contextSecrets !== "boolean") {
    throw new RangeError(`template_eval context secrets must be a boolean, got ${String(t.contextSecrets)}`);
  }
  let origin: string = t.inputOrigin;
  let passes = t.renderPasses;
  let secrets = t.contextSecrets;
  let renderer: string = t.renderer;
  const earlier = existing(span, TEMPLATE_EVAL_INPUT_ORIGIN);
  if (earlier !== undefined && earlier !== UNREADABLE) {
    if (earlier !== origin) origin = "mixed";
    secrets = secrets || existing(span, TEMPLATE_EVAL_CONTEXT_SECRETS) === true;
    const p = existing(span, TEMPLATE_EVAL_RENDER_PASSES);
    if (typeof p === "number" && Number.isInteger(p) && p >= passes) {
      passes = p; // the call with more passes names the renderer
      const r = existing(span, TEMPLATE_EVAL_RENDERER);
      if (typeof r === "string") renderer = r;
    }
  }
  span.setAttributes({
    [TEMPLATE_EVAL_INPUT_ORIGIN]: origin,
    [TEMPLATE_EVAL_RENDER_PASSES]: passes,
    [TEMPLATE_EVAL_RENDERER]: renderer,
    [TEMPLATE_EVAL_CONTEXT_SECRETS]: secrets,
  });
}

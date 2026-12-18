"""Template evaluation: did a template engine evaluate text from outside its author?

Written on the span of the task or tool that rendered the field. A task that
renders several fields calls this once per field; the calls merge, so a
dangerous earlier field is never overwritten by a harmless later one. Only
enums, a count and a boolean are recorded, never the template or its values.
"""

from agent_reliability_otel_labels import keys
from agent_reliability_otel_labels.spans import _UNREADABLE, _existing, _unusable


def _check(name, value, allowed):
    if not isinstance(value, str) or value not in allowed:
        raise ValueError(f"template_eval {name} must be one of {sorted(allowed)}, got {value!r}")


def mark_template_eval(span, *, input_origin, render_passes, renderer, context_secrets) -> None:
    """Record one template-field evaluation on this span.

    input_origin is where the template text itself came from, not the values it
    inserts ({{ dag_run.conf.x }} in an author's template is "operator"); text
    built at run time by another component is "mixed" unless known constant.
    render_passes is the field's total engine passes, counting passes made by
    other components: re-rendering an already-rendered field writes the earlier
    count + 1. An invalid value raises ValueError and writes nothing.

    A second call on the same span merges with the first: differing origins
    become "mixed", passes keep the highest, context_secrets True sticks, and
    the renderer comes from the call that ran the most passes (the earlier one
    on a tie). A span whose attributes cannot be read has nothing to merge
    with, so each call is written as given.
    """
    if _unusable(span):
        return
    _check("input origin", input_origin, keys.TEMPLATE_EVAL_INPUT_ORIGINS)
    _check("renderer", renderer, keys.TEMPLATE_EVAL_RENDERERS)
    if isinstance(render_passes, bool) or not isinstance(render_passes, int) or render_passes < 1:
        raise ValueError(f"template_eval render passes must be an integer >= 1, got {render_passes!r}")
    if not isinstance(context_secrets, bool):
        raise ValueError(f"template_eval context secrets must be a bool, got {context_secrets!r}")

    origin, passes, secrets, by = input_origin, render_passes, context_secrets, renderer
    earlier = _existing(span, keys.TEMPLATE_EVAL_INPUT_ORIGIN)
    if earlier is not None and earlier is not _UNREADABLE:
        if earlier != origin:
            origin = "mixed"
        secrets = secrets or _existing(span, keys.TEMPLATE_EVAL_CONTEXT_SECRETS) is True
        earlier_passes = _existing(span, keys.TEMPLATE_EVAL_RENDER_PASSES)
        if (isinstance(earlier_passes, int) and not isinstance(earlier_passes, bool)
                and earlier_passes >= passes):
            passes = earlier_passes  # the call with more passes names the renderer
            earlier_by = _existing(span, keys.TEMPLATE_EVAL_RENDERER)
            if isinstance(earlier_by, str):
                by = earlier_by
    span.set_attributes({
        keys.TEMPLATE_EVAL_INPUT_ORIGIN: origin,
        keys.TEMPLATE_EVAL_RENDER_PASSES: passes,
        keys.TEMPLATE_EVAL_RENDERER: by,
        keys.TEMPLATE_EVAL_CONTEXT_SECRETS: secrets,
    })

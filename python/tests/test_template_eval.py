"""Template evaluation: did a template engine evaluate outside text, and how many times?

The Airflow common-ai bug (CVE-2026-120353) rendered a prompt field twice: the
second pass evaluated ticket text the first pass had inserted.
"""

import json
import pathlib

import pytest
from opentelemetry import trace

from agent_reliability_otel_labels import keys, mark_template_eval

MANIFEST = pathlib.Path(__file__).resolve().parents[2] / "spec" / "keys.json"

OK = dict(input_origin="operator", render_passes=1, renderer="task_runner", context_secrets=False)


def _attrs(exporter):
    spans = exporter.get_finished_spans()
    assert len(spans) == 1
    return dict(spans[0].attributes)


class _OpaqueSpan:
    """A recording span that does not expose its attributes, which the
    OpenTelemetry API allows: reading them is an SDK affordance."""

    def __init__(self):
        self.written = {}

    def is_recording(self):
        return True

    def set_attributes(self, attributes):
        self.written.update(attributes)


def test_writes_the_four_template_eval_labels(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("execute_task") as span:
        mark_template_eval(span, input_origin="external_content", render_passes=2,
                           renderer="task_runner", context_secrets=True)
    attrs = _attrs(exporter)
    assert attrs["trustabl.template_eval.input_origin"] == "external_content"
    assert attrs["trustabl.template_eval.render_passes"] == 2
    assert attrs["trustabl.template_eval.renderer"] == "task_runner"
    assert attrs["trustabl.template_eval.context_secrets"] is True


@pytest.mark.parametrize("field,value", [
    ("input_origin", "user"), ("renderer", "jinja"), ("render_passes", 0),
    ("render_passes", 1.5), ("render_passes", True), ("context_secrets", "yes"),
    ("input_origin", None), ("renderer", None), ("render_passes", None),
    ("context_secrets", None), ("input_origin", ["operator"]), ("renderer", {}),
])
def test_rejects_an_invalid_template_eval_value(tracing, field, value):
    tracer, exporter = tracing
    with tracer.start_as_current_span("execute_task") as span:
        with pytest.raises(ValueError, match=field.replace("_", " ")):
            mark_template_eval(span, **{**OK, field: value})
    assert not any(k.startswith("trustabl.template_eval.") for k in _attrs(exporter))


def test_a_second_field_merges_into_the_span(tracing):
    """Differing origins become mixed, passes keep the highest, secrets stick, the renderer with more passes stays."""
    tracer, exporter = tracing
    with tracer.start_as_current_span("execute_task") as span:
        mark_template_eval(span, input_origin="operator", render_passes=2,
                           renderer="task_runner", context_secrets=True)
        mark_template_eval(span, input_origin="model_output", render_passes=1,
                           renderer="decorator", context_secrets=False)
    attrs = _attrs(exporter)
    assert attrs["trustabl.template_eval.input_origin"] == "mixed"
    assert attrs["trustabl.template_eval.render_passes"] == 2
    assert attrs["trustabl.template_eval.context_secrets"] is True
    assert attrs["trustabl.template_eval.renderer"] == "task_runner"


def test_the_same_origin_twice_stays_that_origin(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("execute_task") as span:
        mark_template_eval(span, **{**OK, "input_origin": "run_conf"})
        mark_template_eval(span, **{**OK, "input_origin": "run_conf", "render_passes": 3})
    attrs = _attrs(exporter)
    assert attrs["trustabl.template_eval.input_origin"] == "run_conf"
    assert attrs["trustabl.template_eval.render_passes"] == 3


def test_the_renderer_that_ran_the_extra_pass_is_kept(tracing):
    """Airflow CVE-2026-120353: the runner rendered once, the decorator again."""
    tracer, exporter = tracing
    with tracer.start_as_current_span("execute_task") as span:
        mark_template_eval(span, **OK)
        mark_template_eval(span, **{**OK, "render_passes": 2, "renderer": "decorator"})
    attrs = _attrs(exporter)
    assert attrs["trustabl.template_eval.render_passes"] == 2
    assert attrs["trustabl.template_eval.renderer"] == "decorator"


def test_a_tie_on_passes_keeps_the_earlier_renderer(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("execute_task") as span:
        mark_template_eval(span, **{**OK, "render_passes": 2})
        mark_template_eval(span, **{**OK, "render_passes": 2, "renderer": "harness"})
    attrs = _attrs(exporter)
    assert attrs["trustabl.template_eval.render_passes"] == 2
    assert attrs["trustabl.template_eval.renderer"] == "task_runner"


def test_three_calls_merge_into_one_answer(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("execute_task") as span:
        mark_template_eval(span, input_origin="operator", render_passes=1,
                           renderer="task_runner", context_secrets=False)
        mark_template_eval(span, input_origin="operator", render_passes=2,
                           renderer="decorator", context_secrets=False)
        mark_template_eval(span, input_origin="run_conf", render_passes=2,
                           renderer="harness", context_secrets=True)
    attrs = _attrs(exporter)
    assert attrs["trustabl.template_eval.input_origin"] == "mixed"
    assert attrs["trustabl.template_eval.render_passes"] == 2
    assert attrs["trustabl.template_eval.renderer"] == "decorator"
    assert attrs["trustabl.template_eval.context_secrets"] is True


def test_mixed_stays_mixed_when_an_earlier_origin_returns(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("execute_task") as span:
        mark_template_eval(span, **OK)
        mark_template_eval(span, **{**OK, "input_origin": "run_conf"})
        mark_template_eval(span, **OK)
    assert _attrs(exporter)["trustabl.template_eval.input_origin"] == "mixed"


def test_a_wrong_type_earlier_pass_count_is_ignored(tracing):
    """An earlier pass count that is not an integer counts as absent: the new
    call's passes and renderer win. True is a bool, not a count of 1."""
    tracer, exporter = tracing
    with tracer.start_as_current_span("execute_task") as span:
        span.set_attributes({
            "trustabl.template_eval.input_origin": "operator",
            "trustabl.template_eval.render_passes": True,
            "trustabl.template_eval.renderer": "task_runner",
        })
        mark_template_eval(span, **{**OK, "render_passes": 1, "renderer": "decorator"})
    attrs = _attrs(exporter)
    passes = attrs["trustabl.template_eval.render_passes"]
    assert type(passes) is int and passes == 1
    assert attrs["trustabl.template_eval.renderer"] == "decorator"


def test_a_span_whose_attributes_cannot_be_read_takes_each_call_as_given():
    """A limit, not a goal: with nothing to merge with, a later call overwrites.
    Real SDK spans are readable; only wrapper spans hit this."""
    span = _OpaqueSpan()
    mark_template_eval(span, input_origin="model_output", render_passes=2,
                       renderer="decorator", context_secrets=True)
    mark_template_eval(span, **OK)
    assert span.written == {
        "trustabl.template_eval.input_origin": "operator",
        "trustabl.template_eval.render_passes": 1,
        "trustabl.template_eval.renderer": "task_runner",
        "trustabl.template_eval.context_secrets": False,
    }


def test_no_active_span_is_a_silent_no_op():
    mark_template_eval(None, **OK)


def test_template_eval_is_a_no_op_on_a_non_recording_span_even_with_bad_input():
    written = []

    class _Spy(trace.NonRecordingSpan):
        def set_attributes(self, attributes):
            written.append(attributes)

        def set_attribute(self, key, value):
            written.append({key: value})

    mark_template_eval(_Spy(trace.INVALID_SPAN_CONTEXT), input_origin="user", render_passes=0,
                       renderer="jinja", context_secrets="yes")
    assert written == []


def test_template_eval_group_in_the_manifest_matches_the_keys_module():
    m = json.loads(MANIFEST.read_text())
    group = m["template_eval"]["attributes"]
    assert group == [keys.TEMPLATE_EVAL_INPUT_ORIGIN, keys.TEMPLATE_EVAL_RENDER_PASSES,
                     keys.TEMPLATE_EVAL_RENDERER, keys.TEMPLATE_EVAL_CONTEXT_SECRETS]
    assert set(group) <= set(m["attributes"])
    assert {v for k, v in vars(keys).items() if k.startswith("TEMPLATE_EVAL_") and isinstance(v, str)} == set(group)

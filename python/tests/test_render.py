"""Render events: how the host showed model, agent or tool output to a person.

One event per display. A reply that was safe while streaming and raw HTML once
final (the SiYuan advisory) is two events, and only the second one is the
finding.
"""

import pytest
from opentelemetry import trace

from agent_reliability_otel_labels import mark_render


def _events(exporter):
    spans = exporter.get_finished_spans()
    assert len(spans) == 1
    return list(spans[0].events)


def test_writes_one_render_event(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("chat_turn") as span:
        mark_render(span, surface="chat_final", origin="model_output", mode="raw_html",
                    renderer_privilege="node_integration")
    (event,) = _events(exporter)
    assert event.name == "trustabl.render"
    assert dict(event.attributes) == {
        "trustabl.render.surface": "chat_final",
        "trustabl.render.origin": "model_output",
        "trustabl.render.mode": "raw_html",
        "trustabl.render.renderer_privilege": "node_integration",
    }


def test_optional_render_labels_are_left_out_when_not_given(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("chat_turn") as span:
        mark_render(span, surface="chat_stream", origin="model_output", mode="text")
    attrs = _events(exporter)[0].attributes
    assert "trustabl.render.link_scheme" not in attrs
    assert "trustabl.render.renderer_privilege" not in attrs


def test_each_display_is_its_own_render_event(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("chat_turn") as span:
        mark_render(span, surface="chat_stream", origin="model_output", mode="text")
        mark_render(span, surface="chat_final", origin="model_output", mode="raw_html")
    modes = [e.attributes["trustabl.render.mode"] for e in _events(exporter)]
    assert modes == ["text", "raw_html"]


def test_a_status_link_records_its_scheme_check(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("chat_turn") as span:
        mark_render(span, surface="status_link", origin="agent_reported", mode="text",
                    link_scheme="unchecked")
    assert _events(exporter)[0].attributes["trustabl.render.link_scheme"] == "unchecked"


@pytest.mark.parametrize("field,value", [
    ("surface", "sidebar"), ("origin", "operator"), ("mode", "html"),
    ("link_scheme", "javascript"), ("renderer_privilege", "root"),
    ("surface", None), ("origin", None), ("mode", None),
    ("link_scheme", ""), ("surface", ["chat_final"]),
])
def test_rejects_an_unknown_render_value(tracing, field, value):
    tracer, exporter = tracing
    args = dict(surface="chat_final", origin="model_output", mode="text")
    args[field] = value
    with tracer.start_as_current_span("chat_turn") as span:
        with pytest.raises(ValueError, match=field.replace("_", " ")):
            mark_render(span, **args)
    assert _events(exporter) == []


def test_no_active_span_is_a_silent_no_op():
    mark_render(None, surface="chat_final", origin="model_output", mode="raw_html")


def test_no_op_on_a_non_recording_span_even_with_bad_input():
    written = []

    class _Spy(trace.NonRecordingSpan):
        def add_event(self, name, attributes=None, timestamp=None):
            written.append(name)

    mark_render(_Spy(trace.INVALID_SPAN_CONTEXT), surface="sidebar", origin="operator",
                mode="html", link_scheme="javascript", renderer_privilege="root")
    assert written == []

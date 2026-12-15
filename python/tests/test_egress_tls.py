"""Egress TLS posture: was the certificate checked on the connection that
carried a model or tool request, and did a retry drop the check?

nanobot (GHSA-mxwj-93g9-cc5r) retried a failed request with verification off
and sent its API key to whoever answered.
"""

import json
import pathlib

import pytest
from opentelemetry import trace

from agent_reliability_otel_labels import keys, mark_egress_tls

MANIFEST = pathlib.Path(__file__).resolve().parents[2] / "spec" / "keys.json"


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


def test_writes_both_egress_tls_labels(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("chat gpt") as span:
        mark_egress_tls(span, verify="off", downgrade="retry_unverified")
    attrs = _attrs(exporter)
    assert attrs["trustabl.egress.tls_verify"] == "off"
    assert attrs["trustabl.egress.tls_downgrade"] == "retry_unverified"


def test_downgrade_defaults_to_none(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("chat gpt") as span:
        mark_egress_tls(span, verify="full")
    attrs = _attrs(exporter)
    assert attrs["trustabl.egress.tls_verify"] == "full"
    assert attrs["trustabl.egress.tls_downgrade"] == "none"


def test_a_missing_downgrade_means_none(tracing):
    """None is "not given", as TypeScript's null/undefined and Go's "" are."""
    tracer, exporter = tracing
    with tracer.start_as_current_span("chat gpt") as span:
        mark_egress_tls(span, verify="off", downgrade=None)
    attrs = _attrs(exporter)
    assert attrs["trustabl.egress.tls_verify"] == "off"
    assert attrs["trustabl.egress.tls_downgrade"] == "none"


@pytest.mark.parametrize("field,value", [
    ("verify", "yes"), ("downgrade", "retry"), ("verify", "FULL"), ("verify", None),
    ("verify", ["full"]), ("downgrade", {}), ("verify", {}), ("downgrade", ["none"]),
])
def test_rejects_an_invalid_egress_tls_value(tracing, field, value):
    tracer, exporter = tracing
    args = {"verify": "off", field: value}
    with tracer.start_as_current_span("chat gpt") as span:
        with pytest.raises(ValueError, match=f"egress tls {field}"):
            mark_egress_tls(span, **args)
    assert not any(k.startswith("trustabl.egress.") for k in _attrs(exporter))


@pytest.mark.parametrize("verified", ["full", "custom_ca"])
def test_an_unverified_retry_on_one_span_is_a_downgrade(tracing, verified):
    tracer, exporter = tracing
    with tracer.start_as_current_span("chat gpt") as span:
        mark_egress_tls(span, verify=verified)
        mark_egress_tls(span, verify="off")
    attrs = _attrs(exporter)
    assert attrs["trustabl.egress.tls_verify"] == "off"
    assert attrs["trustabl.egress.tls_downgrade"] == "retry_unverified"


def test_a_stronger_later_call_keeps_the_weaker_posture(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("chat gpt") as span:
        mark_egress_tls(span, verify="off", downgrade="retry_unverified")
        mark_egress_tls(span, verify="full")
    attrs = _attrs(exporter)
    assert attrs["trustabl.egress.tls_verify"] == "off"
    assert attrs["trustabl.egress.tls_downgrade"] == "retry_unverified"


def test_a_custom_ca_call_after_a_full_one_is_not_a_downgrade(tracing):
    """Both were checked: the weaker posture is kept, but nothing was dropped."""
    tracer, exporter = tracing
    with tracer.start_as_current_span("chat gpt") as span:
        mark_egress_tls(span, verify="full")
        mark_egress_tls(span, verify="custom_ca")
    attrs = _attrs(exporter)
    assert attrs["trustabl.egress.tls_verify"] == "custom_ca"
    assert attrs["trustabl.egress.tls_downgrade"] == "none"


def test_an_explicit_retry_unverified_sticks(tracing):
    tracer, exporter = tracing
    with tracer.start_as_current_span("chat gpt") as span:
        mark_egress_tls(span, verify="off", downgrade="retry_unverified")
        mark_egress_tls(span, verify="off")
    attrs = _attrs(exporter)
    assert attrs["trustabl.egress.tls_verify"] == "off"
    assert attrs["trustabl.egress.tls_downgrade"] == "retry_unverified"


def test_a_verified_call_after_a_downgrade_does_not_undo_it(tracing):
    """full, then off (detected), then full again: the span still says off and retry_unverified."""
    tracer, exporter = tracing
    with tracer.start_as_current_span("chat gpt") as span:
        mark_egress_tls(span, verify="full")
        mark_egress_tls(span, verify="off")
        mark_egress_tls(span, verify="full")
    attrs = _attrs(exporter)
    assert attrs["trustabl.egress.tls_verify"] == "off"
    assert attrs["trustabl.egress.tls_downgrade"] == "retry_unverified"


def test_a_switch_to_plain_http_is_not_a_downgrade(tracing):
    """A router falling back to a local http:// server is a new URL, not a retry."""
    tracer, exporter = tracing
    with tracer.start_as_current_span("chat gpt") as span:
        mark_egress_tls(span, verify="full")
        mark_egress_tls(span, verify="not_tls")
    attrs = _attrs(exporter)
    assert attrs["trustabl.egress.tls_verify"] == "not_tls"
    assert attrs["trustabl.egress.tls_downgrade"] == "none"


def test_a_later_off_after_not_tls_is_not_a_downgrade(tracing):
    """Nothing was verified to drop: not_tls is kept and no downgrade is invented."""
    tracer, exporter = tracing
    with tracer.start_as_current_span("chat gpt") as span:
        mark_egress_tls(span, verify="not_tls")
        mark_egress_tls(span, verify="off")
    attrs = _attrs(exporter)
    assert attrs["trustabl.egress.tls_verify"] == "not_tls"
    assert attrs["trustabl.egress.tls_downgrade"] == "none"


def test_an_earlier_unverified_posture_means_a_later_off_is_not_a_downgrade(tracing):
    """The span keeps no call history, only the weakest posture so far: after
    full then not_tls it is not_tls, which is unverified, so a later off is
    not detected as a downgrade."""
    tracer, exporter = tracing
    with tracer.start_as_current_span("chat gpt") as span:
        mark_egress_tls(span, verify="full")
        mark_egress_tls(span, verify="not_tls")
        mark_egress_tls(span, verify="off")
    attrs = _attrs(exporter)
    assert attrs["trustabl.egress.tls_verify"] == "not_tls"
    assert attrs["trustabl.egress.tls_downgrade"] == "none"


def test_an_explicit_retry_with_not_tls_is_accepted(tracing):
    """A caller that knows its plain-HTTP call is a retry says so itself."""
    tracer, exporter = tracing
    with tracer.start_as_current_span("chat gpt") as span:
        mark_egress_tls(span, verify="not_tls", downgrade="retry_unverified")
    attrs = _attrs(exporter)
    assert attrs["trustabl.egress.tls_verify"] == "not_tls"
    assert attrs["trustabl.egress.tls_downgrade"] == "retry_unverified"


@pytest.mark.parametrize("verified", ["full", "custom_ca"])
def test_rejects_a_verified_call_marked_as_a_downgrade(tracing, verified):
    tracer, exporter = tracing
    with tracer.start_as_current_span("chat gpt") as span:
        with pytest.raises(ValueError, match="retry_unverified"):
            mark_egress_tls(span, verify=verified, downgrade="retry_unverified")
    assert not any(k.startswith("trustabl.egress.") for k in _attrs(exporter))


@pytest.mark.parametrize("earlier", ["full", "not_tls"])
def test_a_wrong_type_earlier_egress_tls_value_is_ignored(tracing, earlier):
    """An earlier value that is not a string counts as absent: a list holding
    "full" is not a verified call, so off after it is not a downgrade, and a
    list holding "not_tls" is not a weaker posture to keep."""
    tracer, exporter = tracing
    with tracer.start_as_current_span("chat gpt") as span:
        span.set_attributes({
            "trustabl.egress.tls_verify": [earlier],
            "trustabl.egress.tls_downgrade": ["retry_unverified"],
        })
        mark_egress_tls(span, verify="off")
    attrs = _attrs(exporter)
    assert attrs["trustabl.egress.tls_verify"] == "off"
    assert attrs["trustabl.egress.tls_downgrade"] == "none"


def test_an_unreadable_span_takes_each_egress_tls_call_as_given():
    """A limit, not a goal: with nothing to merge with, a later call overwrites
    and a downgrade can't be detected. Real SDK spans are readable."""
    span = _OpaqueSpan()
    mark_egress_tls(span, verify="full")
    mark_egress_tls(span, verify="off")
    assert span.written == {
        "trustabl.egress.tls_verify": "off",
        "trustabl.egress.tls_downgrade": "none",
    }


def test_no_active_span_is_a_silent_no_op():
    mark_egress_tls(None, verify="off")


def test_egress_tls_is_a_no_op_on_a_non_recording_span_even_with_bad_input():
    written = []

    class _Spy(trace.NonRecordingSpan):
        def set_attributes(self, attributes):
            written.append(attributes)

        def set_attribute(self, key, value):
            written.append({key: value})

    mark_egress_tls(_Spy(trace.INVALID_SPAN_CONTEXT), verify="yes", downgrade=["retry"])
    assert written == []


def test_egress_group_in_the_manifest_matches_the_keys_module():
    m = json.loads(MANIFEST.read_text())
    group = m["egress"]["attributes"]
    assert group == [keys.EGRESS_TLS_VERIFY, keys.EGRESS_TLS_DOWNGRADE]
    assert set(group) <= set(m["attributes"])
    assert {v for k, v in vars(keys).items() if k.startswith("EGRESS_") and isinstance(v, str)} == set(group)

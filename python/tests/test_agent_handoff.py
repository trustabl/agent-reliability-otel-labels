"""Agent handoff: in what form did an agent take in context handed over by
another agent, and was it checked on the receiving side before use?

arXiv 2611.34278 ("Latent-in-the-Middle"): a target model follows injected
instructions far more often when its context arrives as another model's
translated KV cache than as text. Its mitigation is a guard on the receiving
side.
"""

import itertools
import json
import pathlib

import pytest
from opentelemetry import trace

from agent_reliability_otel_labels import keys, mark_agent_handoff

MANIFEST = pathlib.Path(__file__).resolve().parents[2] / "spec" / "keys.json"
MEDIUM = "trustabl.agent_handoff.medium"
MAPPER = "trustabl.agent_handoff.mapper"
GUARD = "trustabl.agent_handoff.target_guard"
UNGUARDED = {"medium": "kv_cache", "mapper": "none", "target_guard": "none"}
GUARDED_PROJECTION = {"medium": "hidden_state", "mapper": "pinned", "target_guard": "applied"}

#: Every valid call: text, and each non-text medium with each mapper and guard.
VALID_CALLS = [{"medium": "text"}] + [
    {"medium": m, "mapper": p, "target_guard": g}
    for m in ("kv_cache", "hidden_state", "other")
    for p in ("none", "pinned", "unpinned")
    for g in ("applied", "none")
]


class _OpaqueSpan:
    """A recording span that does not expose its attributes, which the
    OpenTelemetry API allows: reading them is an SDK affordance."""

    def __init__(self):
        self.written = {}

    def is_recording(self):
        return True

    def set_attributes(self, attributes):
        self.written.update(attributes)


def _handoff(exporter):
    """The three labels on the last finished span; None where absent."""
    a = exporter.get_finished_spans()[-1].attributes
    return a.get(MEDIUM), a.get(MAPPER), a.get(GUARD)


def _after(tracer, exporter, *calls):
    """Mark each call in order on one fresh span; return its three labels."""
    with tracer.start_as_current_span("invoke_agent researcher") as span:
        for call in calls:
            mark_agent_handoff(span, **call)
    return _handoff(exporter)


def _rejected(tracing, match, **call):
    tracer, exporter = tracing
    with tracer.start_as_current_span("invoke_agent researcher") as span:
        with pytest.raises(ValueError, match=match):
            mark_agent_handoff(span, **call)
    assert _handoff(exporter) == (None, None, None)


def test_writes_all_three_agent_handoff_labels(tracing):
    assert _after(*tracing, {**UNGUARDED, "target_guard": "applied"}) == ("kv_cache", "none", "applied")


def test_text_writes_only_the_medium(tracing):
    assert _after(*tracing, {"medium": "text"}) == ("text", None, None)


@pytest.mark.parametrize("field,value", [
    ("medium", "latent"), ("medium", "KV_CACHE"), ("mapper", "not_applicable"), ("target_guard", "absent"),
])
def test_rejects_an_invalid_agent_handoff_value(tracing, field, value):
    _rejected(tracing, f"agent handoff {field}", **{**UNGUARDED, field: value})


@pytest.mark.parametrize("field,value", [
    ("medium", ["kv_cache"]), ("medium", None), ("mapper", {}), ("target_guard", True),
])
def test_rejects_a_non_string_agent_handoff_value(tracing, field, value):
    _rejected(tracing, f"agent handoff {field}", **{**UNGUARDED, field: value})


@pytest.mark.parametrize("extra", [
    {"mapper": "none"}, {"target_guard": "applied"}, {"mapper": "pinned", "target_guard": "none"},
])
def test_rejects_text_with_a_mapper_or_target_guard(tracing, extra):
    _rejected(tracing, "takes no mapper or target_guard", medium="text", **extra)


@pytest.mark.parametrize("given", [{"mapper": "none"}, {"target_guard": "none"}, {}])
def test_rejects_a_non_text_medium_without_mapper_or_target_guard(tracing, given):
    _rejected(tracing, "needs both mapper and target_guard", medium="hidden_state", **given)


def test_a_non_text_call_after_text_replaces_it(tracing):
    later = {"medium": "hidden_state", "mapper": "unpinned", "target_guard": "none"}
    assert _after(*tracing, {"medium": "text"}, later) == ("hidden_state", "unpinned", "none")


def test_a_text_call_after_a_non_text_one_writes_nothing(tracing):
    assert _after(*tracing, UNGUARDED, {"medium": "text"}) == ("kv_cache", "none", "none")


def test_the_same_medium_twice_stays(tracing):
    guarded = {**UNGUARDED, "target_guard": "applied"}
    assert _after(*tracing, guarded, guarded) == ("kv_cache", "none", "applied")


def test_differing_non_text_media_become_other(tracing):
    first = {**UNGUARDED, "target_guard": "applied"}
    assert _after(*tracing, first, GUARDED_PROJECTION) == ("other", "pinned", "applied")


@pytest.mark.parametrize("first,second,kept", [
    ("none", "pinned", "pinned"), ("pinned", "unpinned", "unpinned"), ("unpinned", "none", "unpinned"),
])
def test_the_mapper_keeps_the_riskiest(tracing, first, second, kept):
    def call(mapper):
        return {"medium": "hidden_state", "mapper": mapper, "target_guard": "applied"}
    assert _after(*tracing, call(first), call(second)) == ("hidden_state", kept, "applied")


@pytest.mark.parametrize("first,second", [("none", "applied"), ("applied", "none")])
def test_a_none_target_guard_sticks(tracing, first, second):
    assert _after(*tracing, {**UNGUARDED, "target_guard": first},
                  {**UNGUARDED, "target_guard": second}) == ("kv_cache", "none", "none")


def _merged(a, b):
    """D7's model of two calls on one span: text is the identity; otherwise
    equal media stay and differing ones become other, the riskier mapper
    wins and a none guard sticks."""
    if a["medium"] == "text":
        return b
    if b["medium"] == "text":
        return a
    risk = ["none", "pinned", "unpinned"]
    return {
        "medium": a["medium"] if a["medium"] == b["medium"] else "other",
        "mapper": max(a["mapper"], b["mapper"], key=risk.index),
        "target_guard": "none" if "none" in (a["target_guard"], b["target_guard"]) else "applied",
    }


def test_agent_handoff_merge_does_not_depend_on_call_order(tracing):
    for a, b in itertools.product(VALID_CALLS, repeat=2):
        m = _merged(a, b)
        want = (m["medium"], m.get("mapper"), m.get("target_guard"))
        assert _after(*tracing, a, b) == want == _after(*tracing, b, a), (a, b)
    # Fan-in: a guarded handoff between two others never clears the unguarded one.
    for order in itertools.permutations([UNGUARDED, GUARDED_PROJECTION, {"medium": "text"}]):
        assert _after(*tracing, *order) == ("other", "pinned", "none"), order


@pytest.mark.parametrize("earlier", [
    {MEDIUM: ["kv_cache"], MAPPER: ["unpinned"], GUARD: ["none"]},
    {MEDIUM: "kv_cache", MAPPER: ["unpinned"], GUARD: ["none"]},
    {MEDIUM: "latent", MAPPER: "unpinned", GUARD: "none"},
])
def test_a_wrong_type_earlier_agent_handoff_value_is_ignored(tracing, earlier):
    """A recorded value that is not one of its strings (a list, or an unknown
    string such as "latent") counts as absent, key by key."""
    tracer, exporter = tracing
    with tracer.start_as_current_span("invoke_agent researcher") as span:
        span.set_attributes(earlier)
        mark_agent_handoff(span, medium="kv_cache", mapper="pinned", target_guard="applied")
    assert _handoff(exporter) == ("kv_cache", "pinned", "applied")


def test_an_unreadable_span_takes_each_agent_handoff_call_as_given():
    """A limit, not a goal: with nothing to merge with, the last non-text call
    wins. A text call writes nothing there: it never lowers a medium, even
    one it cannot see. Real SDK spans are readable."""
    span = _OpaqueSpan()
    mark_agent_handoff(span, medium="text")
    assert span.written == {}
    mark_agent_handoff(span, **UNGUARDED)
    mark_agent_handoff(span, **GUARDED_PROJECTION)
    mark_agent_handoff(span, medium="text")
    assert span.written == {MEDIUM: "hidden_state", MAPPER: "pinned", GUARD: "applied"}


def test_no_active_span_is_a_silent_no_op_for_agent_handoff():
    mark_agent_handoff(None, **UNGUARDED)


def test_agent_handoff_is_a_no_op_on_a_non_recording_span_even_with_bad_input():
    written = []

    class _Spy(trace.NonRecordingSpan):
        def set_attributes(self, attributes):
            written.append(attributes)

        def set_attribute(self, key, value):
            written.append({key: value})

    mark_agent_handoff(_Spy(trace.INVALID_SPAN_CONTEXT), medium="latent", mapper=["x"])
    assert written == []


def test_agent_handoff_group_in_the_manifest_matches_the_keys_module():
    m = json.loads(MANIFEST.read_text())
    group = m["agent_handoff"]["attributes"]
    assert group == [keys.AGENT_HANDOFF_MEDIUM, keys.AGENT_HANDOFF_MAPPER, keys.AGENT_HANDOFF_TARGET_GUARD]
    assert set(group) <= set(m["attributes"])
    assert {v for k, v in vars(keys).items() if k.startswith("AGENT_HANDOFF_") and isinstance(v, str)} == set(group)

"""mark_constraint copies a Guardian's answer onto a tool call somebody else
spanned. These tests pin that it never writes a value it does not recognise:
a missing label says "unknown", and a wrong one reads as evidence."""

from agent_reliability_otel_labels import keys, mark_constraint

CONSTRAINT_KEYS = (keys.CONSTRAINT_DECISION, keys.CONSTRAINT_KIND, keys.CONSTRAINT_REASON_CODE)


def _constraint_on(tracing, *answers):
    """Mark one span with each answer in turn; return the constraint keys it ended with."""
    tracer, exporter = tracing
    with tracer.start_as_current_span("execute_tool") as span:
        for answer in answers:
            mark_constraint(span, answer)
    spans = exporter.get_finished_spans()
    assert len(spans) == 1
    return {k: v for k, v in spans[0].attributes.items() if k in CONSTRAINT_KEYS}


def test_mark_constraint_copies_a_guard_answer(tracing):
    answer = {
        keys.CONSTRAINT_DECISION: "deny",
        keys.CONSTRAINT_KIND: "sandbox",
        keys.CONSTRAINT_REASON_CODE: "GRANT_MISSING",
    }
    assert _constraint_on(tracing, answer) == answer


def test_a_missing_kind_stays_missing(tracing):
    assert _constraint_on(tracing, {keys.CONSTRAINT_DECISION: "allow"}) == {
        keys.CONSTRAINT_DECISION: "allow",
    }


def test_unknown_keys_and_values_are_dropped(tracing):
    got = _constraint_on(tracing, {
        keys.CONSTRAINT_DECISION: "approve",
        keys.CONSTRAINT_KIND: "garbage",
        keys.CONSTRAINT_REASON_CODE: 7,
        "trustabl.constraint.binding_id": "b-1",
    })
    assert got == {keys.CONSTRAINT_DECISION: "approve"}


def test_no_decision_writes_nothing(tracing):
    got = _constraint_on(
        tracing,
        {keys.CONSTRAINT_KIND: "tool_class", keys.CONSTRAINT_REASON_CODE: "CEILING"},
        {keys.CONSTRAINT_DECISION: "block"},
    )
    assert got == {}


def test_an_earlier_decision_stands(tracing):
    got = _constraint_on(
        tracing,
        {keys.CONSTRAINT_DECISION: "allow", keys.CONSTRAINT_KIND: "tool_class"},
        {keys.CONSTRAINT_DECISION: "deny", keys.CONSTRAINT_KIND: "sandbox",
         keys.CONSTRAINT_REASON_CODE: "GRANT_MISSING"},
    )
    assert got == {keys.CONSTRAINT_DECISION: "allow", keys.CONSTRAINT_KIND: "tool_class"}


def test_no_labels_is_a_no_op(tracing):
    assert _constraint_on(tracing, None, {}) == {}


def test_no_active_span_is_a_silent_no_op():
    mark_constraint(None, {keys.CONSTRAINT_DECISION: "deny"})

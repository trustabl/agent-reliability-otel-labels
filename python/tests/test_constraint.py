"""mark_constraint copies a Guardian's answer onto a tool call somebody else
spanned. These tests pin that it never writes a value it does not recognise:
a missing label says "unknown", and a wrong one reads as evidence."""

from agent_reliability_otel_labels import keys, mark_constraint, mark_guardian_unreachable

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


def _data_class_on(tracing, *answers):
    """Mark one span with each answer in turn; return the data class it ended with, or None."""
    tracer, exporter = tracing
    with tracer.start_as_current_span("execute_tool") as span:
        for answer in answers:
            mark_constraint(span, answer)
    value = exporter.get_finished_spans()[0].attributes.get(keys.CONSTRAINT_DATA_CLASS)
    return None if value is None else list(value)


def test_the_data_class_is_copied_as_a_sorted_list(tracing):
    got = _data_class_on(tracing, {
        keys.CONSTRAINT_DECISION: "deny",
        keys.CONSTRAINT_DATA_CLASS: ["pii", "financial", "pii"],
    })
    assert got == ["financial", "pii"]


def test_one_data_class_may_be_a_string(tracing):
    got = _data_class_on(tracing, {keys.CONSTRAINT_DECISION: "allow", keys.CONSTRAINT_DATA_CLASS: "phi"})
    assert got == ["phi"]


def test_unknown_data_classes_are_dropped(tracing):
    got = _data_class_on(tracing, {
        keys.CONSTRAINT_DECISION: "deny",
        keys.CONSTRAINT_DATA_CLASS: ["phi_hipaa", 7, "payment_card"],
    })
    assert got == ["payment_card"]


def test_a_data_class_without_a_decision_is_not_written(tracing):
    assert _data_class_on(tracing, {keys.CONSTRAINT_DATA_CLASS: "pii"}) is None


def test_a_host_may_record_that_the_guardian_was_unreachable(tracing):
    answer = {
        keys.CONSTRAINT_DECISION: "deny",
        keys.CONSTRAINT_REASON_CODE: keys.REASON_GUARDIAN_UNREACHABLE,
    }
    assert _constraint_on(tracing, answer) == {
        keys.CONSTRAINT_DECISION: "deny",
        keys.CONSTRAINT_REASON_CODE: "GUARDIAN_UNREACHABLE",
    }


def _unreachable_on(tracing, before=None):
    """Run before(span), then mark_guardian_unreachable; return the span's attributes."""
    tracer, exporter = tracing
    with tracer.start_as_current_span("execute_tool") as span:
        if before:
            before(span)
        mark_guardian_unreachable(span)
    spans = exporter.get_finished_spans()
    assert len(spans) == 1
    return dict(spans[0].attributes)


def test_mark_guardian_unreachable_writes_a_deny_with_its_reason_and_error_type(tracing):
    assert _unreachable_on(tracing) == {
        keys.CONSTRAINT_DECISION: "deny",
        keys.CONSTRAINT_REASON_CODE: "GUARDIAN_UNREACHABLE",
        "error.type": "guardian_unreachable",
    }


def test_mark_guardian_unreachable_keeps_an_earlier_decision(tracing):
    got = _unreachable_on(tracing, lambda s: mark_constraint(s, {keys.CONSTRAINT_DECISION: "allow"}))
    assert got == {keys.CONSTRAINT_DECISION: "allow"}


def test_mark_guardian_unreachable_keeps_an_existing_error_type(tracing):
    got = _unreachable_on(tracing, lambda s: s.set_attribute("error.type", "timeout"))
    assert got == {
        keys.CONSTRAINT_DECISION: "deny",
        keys.CONSTRAINT_REASON_CODE: "GUARDIAN_UNREACHABLE",
        "error.type": "timeout",
    }

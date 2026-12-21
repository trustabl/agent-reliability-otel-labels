/**
 * markConstraint copies a Guardian's answer onto a tool call somebody else
 * spanned. These tests pin that it never writes a value it does not recognise.
 * Mirrors python/tests/test_constraint.py.
 */

import { expect, it } from "vitest";

import type { Span } from "@opentelemetry/api";

import { keys, markConstraint, markGuardianUnreachable } from "../src/index.js";
import { finished, tracing, withSpan } from "./tracing.js";

const CONSTRAINT_KEYS: string[] = [keys.CONSTRAINT_DECISION, keys.CONSTRAINT_KIND, keys.CONSTRAINT_REASON_CODE];

/** Mark one span with each answer in turn; return the constraint keys it ended with. */
function constraintOn(...answers: Array<Record<string, unknown> | null | undefined>): Record<string, unknown> {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "execute_tool", (span) => {
    for (const a of answers) markConstraint(span, a);
  });
  const attrs = finished(exporter).attributes;
  return Object.fromEntries(Object.entries(attrs).filter(([k]) => CONSTRAINT_KEYS.includes(k)));
}

it("test_mark_constraint_copies_a_guard_answer", () => {
  const answer = {
    [keys.CONSTRAINT_DECISION]: "deny",
    [keys.CONSTRAINT_KIND]: "sandbox",
    [keys.CONSTRAINT_REASON_CODE]: "GRANT_MISSING",
  };
  expect(constraintOn(answer)).toEqual(answer);
});

it("test_a_missing_kind_stays_missing", () => {
  expect(constraintOn({ [keys.CONSTRAINT_DECISION]: "allow" })).toEqual({ [keys.CONSTRAINT_DECISION]: "allow" });
});

it("test_unknown_keys_and_values_are_dropped", () => {
  const got = constraintOn({
    [keys.CONSTRAINT_DECISION]: "approve",
    [keys.CONSTRAINT_KIND]: "garbage",
    [keys.CONSTRAINT_REASON_CODE]: 7,
    "trustabl.constraint.binding_id": "b-1",
  });
  expect(got).toEqual({ [keys.CONSTRAINT_DECISION]: "approve" });
});

it("test_no_decision_writes_nothing", () => {
  const got = constraintOn(
    { [keys.CONSTRAINT_KIND]: "tool_class", [keys.CONSTRAINT_REASON_CODE]: "CEILING" },
    { [keys.CONSTRAINT_DECISION]: "block" },
  );
  expect(got).toEqual({});
});

it("test_an_earlier_decision_stands", () => {
  const got = constraintOn(
    { [keys.CONSTRAINT_DECISION]: "allow", [keys.CONSTRAINT_KIND]: "tool_class" },
    {
      [keys.CONSTRAINT_DECISION]: "deny", [keys.CONSTRAINT_KIND]: "sandbox",
      [keys.CONSTRAINT_REASON_CODE]: "GRANT_MISSING",
    },
  );
  expect(got).toEqual({ [keys.CONSTRAINT_DECISION]: "allow", [keys.CONSTRAINT_KIND]: "tool_class" });
});

it("test_no_labels_is_a_no_op", () => {
  expect(constraintOn(null, undefined, {})).toEqual({});
});

it("test_no_active_span_is_a_silent_no_op", () => {
  markConstraint(undefined, { [keys.CONSTRAINT_DECISION]: "deny" });
});

/** Mark one span with each answer in turn; return the data class it ended with, or undefined. */
function dataClassOn(...answers: Array<Record<string, unknown>>): unknown {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "execute_tool", (span) => {
    for (const a of answers) markConstraint(span, a);
  });
  return finished(exporter).attributes[keys.CONSTRAINT_DATA_CLASS];
}

it("test_the_data_class_is_copied_as_a_sorted_list", () => {
  const got = dataClassOn({
    [keys.CONSTRAINT_DECISION]: "deny",
    [keys.CONSTRAINT_DATA_CLASS]: ["pii", "financial", "pii"],
  });
  expect(got).toEqual(["financial", "pii"]);
});

it("test_one_data_class_may_be_a_string", () => {
  expect(dataClassOn({ [keys.CONSTRAINT_DECISION]: "allow", [keys.CONSTRAINT_DATA_CLASS]: "phi" })).toEqual(["phi"]);
});

it("test_unknown_data_classes_are_dropped", () => {
  const got = dataClassOn({
    [keys.CONSTRAINT_DECISION]: "deny",
    [keys.CONSTRAINT_DATA_CLASS]: ["phi_hipaa", 7, "payment_card"],
  });
  expect(got).toEqual(["payment_card"]);
});

it("test_a_data_class_without_a_decision_is_not_written", () => {
  expect(dataClassOn({ [keys.CONSTRAINT_DATA_CLASS]: "pii" })).toBeUndefined();
});

it("test_a_host_may_record_that_the_guardian_was_unreachable", () => {
  const answer = {
    [keys.CONSTRAINT_DECISION]: "deny",
    [keys.CONSTRAINT_REASON_CODE]: keys.REASON_GUARDIAN_UNREACHABLE,
  };
  expect(constraintOn(answer)).toEqual({
    [keys.CONSTRAINT_DECISION]: "deny",
    [keys.CONSTRAINT_REASON_CODE]: "GUARDIAN_UNREACHABLE",
  });
});

/** Run before(span), then markGuardianUnreachable; return the span's attributes. */
function unreachableOn(before?: (span: Span) => void): Record<string, unknown> {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "execute_tool", (span) => {
    before?.(span);
    markGuardianUnreachable(span);
  });
  return { ...finished(exporter).attributes };
}

it("test_mark_guardian_unreachable_writes_a_deny_with_its_reason_and_error_type", () => {
  expect(unreachableOn()).toEqual({
    [keys.CONSTRAINT_DECISION]: "deny",
    [keys.CONSTRAINT_REASON_CODE]: "GUARDIAN_UNREACHABLE",
    "error.type": "guardian_unreachable",
  });
});

it("test_mark_guardian_unreachable_keeps_an_earlier_decision", () => {
  const got = unreachableOn((s) => markConstraint(s, { [keys.CONSTRAINT_DECISION]: "allow" }));
  expect(got).toEqual({ [keys.CONSTRAINT_DECISION]: "allow" });
});

it("test_mark_guardian_unreachable_keeps_an_existing_error_type", () => {
  const got = unreachableOn((s) => s.setAttribute("error.type", "timeout"));
  expect(got).toEqual({
    [keys.CONSTRAINT_DECISION]: "deny",
    [keys.CONSTRAINT_REASON_CODE]: "GUARDIAN_UNREACHABLE",
    "error.type": "timeout",
  });
});

/**
 * Labelling a tool call with the decision an enforcement point made about it.
 *
 * The OWASP ACS Guardian answers each tool call with a trustabl_constraint
 * object. The host owns the execute_tool span, so the host copies that object
 * onto it here. Nothing is decided in this library: it only refuses to write a
 * value it does not recognise.
 */

import type { Attributes, Span } from "@opentelemetry/api";

import {
  CONSTRAINT_DATA_CLASS,
  CONSTRAINT_DATA_CLASSES,
  CONSTRAINT_DECISION,
  CONSTRAINT_DECISIONS,
  CONSTRAINT_KIND,
  CONSTRAINT_KINDS,
  CONSTRAINT_REASON_CODE,
  CONSTRAINT_REASON_CODES,
  REASON_GUARDIAN_UNREACHABLE,
} from "./keys.js";
import { existing, isUnusable, UNREADABLE } from "./spans.js";

/** The keys markConstraint copies and the values each may hold. Anything else in an answer is left behind. */
const CONSTRAINT_VALUES: ReadonlyArray<readonly [string, ReadonlySet<string>]> = [
  [CONSTRAINT_DECISION, CONSTRAINT_DECISIONS],
  [CONSTRAINT_KIND, CONSTRAINT_KINDS],
  [CONSTRAINT_REASON_CODE, CONSTRAINT_REASON_CODES],
];

/**
 * Copy the trustabl_constraint object from a Guardian's answer onto one
 * execute_tool span.
 *
 * labels is that object as decoded from JSON. Each key is copied only when its
 * value is a string the attribute spec defines; every other key and value is
 * dropped, never thrown, because the answer comes from another process at run
 * time and a workload must not fail on it.
 *
 * Nothing is written when there is no valid decision (a kind or reason without
 * its decision is half a claim), or when the span already carries a decision
 * (one decision per span: mixing two answers would describe a decision nobody
 * made). A missing kind stays missing: it means no check examined the call,
 * and a rule reads exactly that.
 *
 * trustabl.constraint.data_class may be one class or a list of them; it is
 * written as a sorted list of the classes the spec defines, each once, and left
 * off when none is.
 */
export function markConstraint(span: Span | undefined, labels?: Record<string, unknown> | null): void {
  if (isUnusable(span) || labels == null || typeof labels !== "object") return;
  const earlier = existing(span, CONSTRAINT_DECISION);
  if (earlier !== undefined && earlier !== UNREADABLE) return;
  const attrs: Attributes = {};
  for (const [key, allowed] of CONSTRAINT_VALUES) {
    const value = labels[key];
    if (typeof value === "string" && allowed.has(value)) attrs[key] = value;
  }
  if (!(CONSTRAINT_DECISION in attrs)) return;
  const classes = dataClasses(labels[CONSTRAINT_DATA_CLASS]);
  if (classes.length > 0) attrs[CONSTRAINT_DATA_CLASS] = classes;
  span.setAttributes(attrs);
}

/** The error.type markGuardianUnreachable writes. */
export const ERROR_TYPE_GUARDIAN_UNREACHABLE = "guardian_unreachable";

/** OpenTelemetry's error.type, not a trustabl.* key. */
const ERROR_TYPE = "error.type";

/**
 * Label one execute_tool span: a tool call the host refused because it asked
 * the Guardian and got no answer (OWASP ACS on_decision_failure: deny). It writes
 * trustabl.constraint.decision "deny" and reason_code GUARDIAN_UNREACHABLE, so
 * the rules count an outage apart from a policy denial, and OpenTelemetry's
 * error.type "guardian_unreachable" when the span has none and its attributes
 * can be read (error.type is OTel's key, so one already there is never
 * overwritten). The cause of the failure is not written: a timeout or
 * connection message can name a host. Nothing is written when the span already
 * carries a decision.
 */
export function markGuardianUnreachable(span: Span | undefined): void {
  if (isUnusable(span)) return;
  const earlier = existing(span, CONSTRAINT_DECISION);
  if (earlier !== undefined && earlier !== UNREADABLE) return;
  markConstraint(span, {
    [CONSTRAINT_DECISION]: "deny",
    [CONSTRAINT_REASON_CODE]: REASON_GUARDIAN_UNREACHABLE,
  });
  if (existing(span, ERROR_TYPE) === undefined) span.setAttribute(ERROR_TYPE, ERROR_TYPE_GUARDIAN_UNREACHABLE);
}

/**
 * Read the data class from an answer: a string or a list of strings, as JSON
 * decodes it. Keep the classes the spec defines, each once, sorted, so one set
 * of classes is always written the same way.
 */
function dataClasses(value: unknown): string[] {
  const list = typeof value === "string" ? [value] : Array.isArray(value) ? value : [];
  const kept = new Set<string>();
  for (const c of list) if (typeof c === "string" && CONSTRAINT_DATA_CLASSES.has(c)) kept.add(c);
  return [...kept].sort();
}

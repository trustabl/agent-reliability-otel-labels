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
  CONSTRAINT_DECISION,
  CONSTRAINT_DECISIONS,
  CONSTRAINT_KIND,
  CONSTRAINT_KINDS,
  CONSTRAINT_REASON_CODE,
  CONSTRAINT_REASON_CODES,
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
  span.setAttributes(attrs);
}

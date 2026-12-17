/**
 * Agent handoff, on the receiving agent's span.
 *
 * Records in what form an agent took in context handed over by another agent,
 * and whether that context was checked on the receiving side before the
 * receiver generated from it. Written by the receiving host on the receiving
 * agent's span (its invoke_agent span, else the model call that consumed the
 * handed-over context) when it takes the context in, never on the sender's
 * span.
 *
 * Observe, don't infer: label what the host observed it took in (with AVP,
 * the negotiated SessionInfo), never the call's arguments or settings; a host
 * that cannot observe it does not call.
 *
 * A text handoff writes medium only and rejects mapper and targetGuard; any
 * other medium requires both. Repeat calls on one span keep the riskiest: a
 * text call after a non-text one writes nothing, differing non-text media
 * become other, mapper keeps unpinned > pinned > none, and a none target
 * guard sticks. On a span whose attributes cannot be read, a text call writes
 * nothing.
 *
 * Enums only: no cache bytes, state, model hash, map id or mapper identifier.
 */

import type { Span } from "@opentelemetry/api";

import {
  AGENT_HANDOFF_MAPPER,
  AGENT_HANDOFF_MAPPERS,
  AGENT_HANDOFF_MEDIUM,
  AGENT_HANDOFF_MEDIUMS,
  AGENT_HANDOFF_TARGET_GUARD,
  AGENT_HANDOFF_TARGET_GUARDS,
  type AgentHandoffMapper,
  type AgentHandoffMedium,
  type AgentHandoffTargetGuard,
} from "./keys.js";
import { checkEnum, existing, isUnusable, UNREADABLE } from "./spans.js";

/** Riskiest wins: a translation nobody checked over a checked one over none. */
const MAPPER_RISK: Readonly<Record<string, number>> = { none: 0, pinned: 1, unpinned: 2 };

export interface AgentHandoff {
  /** The form the handed-over context arrived in, as the host observed it. */
  readonly medium: AgentHandoffMedium;
  /**
   * Off text only: "none" (no translation: the same model on both sides),
   * "pinned" (the host checked, before use, that the translation was the one
   * fixed ahead of time) or "unpinned".
   */
  readonly mapper?: AgentHandoffMapper;
  /**
   * Off text only: "applied" (a check ran on the received state itself before
   * the receiver generated from it) or "none".
   */
  readonly targetGuard?: AgentHandoffTargetGuard;
}

/** The recorded value when it is one of its strings, else undefined. */
function known(span: Span, key: string, allowed: ReadonlySet<string>): string | undefined {
  const value = existing(span, key);
  return typeof value === "string" && allowed.has(value) ? value : undefined;
}

/**
 * Record how the receiving agent took in handed-over context.
 *
 * Call it on the span of the agent that received the work (its invoke_agent
 * span, else the model call that consumed the context), when it takes the
 * context in. Label what you observed you took in, never what you asked for:
 * with AVP, read the negotiated SessionInfo after the handshake, not
 * cross_model=. If you cannot observe it, do not call this.
 *
 * A "text" handoff writes medium only, and passing mapper or targetGuard with
 * it throws. Any other medium needs both. An invalid or non-string value
 * throws RangeError and writes nothing; null and undefined both mean "not
 * given".
 *
 * Repeat calls on one span keep the riskiest: a "text" call after a non-text
 * one writes nothing, a non-text call after "text" writes its three values,
 * two non-text calls keep a medium they agree on and turn differing media
 * into "other", mapper keeps "unpinned" over "pinned" over "none", and a
 * "none" target guard sticks. A recorded value that is not one of its strings
 * counts as absent. A span whose attributes cannot be read has nothing to
 * merge with: each non-text call is written as given, and a "text" call
 * writes nothing, since it might hide an earlier non-text one it cannot see.
 */
export function markAgentHandoff(span: Span | undefined, h: AgentHandoff): void {
  if (isUnusable(span)) return;
  let medium: string = h.medium;
  let mapper: string | undefined = h.mapper ?? undefined;
  let targetGuard: string | undefined = h.targetGuard ?? undefined;
  checkEnum("agent handoff medium", medium, AGENT_HANDOFF_MEDIUMS);
  if (mapper !== undefined) checkEnum("agent handoff mapper", mapper, AGENT_HANDOFF_MAPPERS);
  if (targetGuard !== undefined) checkEnum("agent handoff target_guard", targetGuard, AGENT_HANDOFF_TARGET_GUARDS);
  if (medium === "text") {
    if (mapper !== undefined || targetGuard !== undefined) {
      throw new RangeError("agent handoff medium 'text' takes no mapper or target_guard");
    }
  } else if (mapper === undefined || targetGuard === undefined) {
    throw new RangeError(`agent handoff medium '${medium}' needs both mapper and target_guard`);
  }

  // Nothing to merge with on an unreadable span: a non-text call is written as given.
  const blind = existing(span, AGENT_HANDOFF_MEDIUM) === UNREADABLE;
  const earlier = blind ? undefined : known(span, AGENT_HANDOFF_MEDIUM, AGENT_HANDOFF_MEDIUMS);
  if (medium === "text") {
    // A text call never lowers a recorded medium, even one it cannot see.
    if (earlier === undefined && !blind) span.setAttributes({ [AGENT_HANDOFF_MEDIUM]: "text" });
    return;
  }
  if (earlier !== undefined && earlier !== "text") {
    if (earlier !== medium) medium = "other";
    const recorded = known(span, AGENT_HANDOFF_MAPPER, AGENT_HANDOFF_MAPPERS);
    if (recorded !== undefined && MAPPER_RISK[recorded] > MAPPER_RISK[mapper!]) mapper = recorded;
    if (known(span, AGENT_HANDOFF_TARGET_GUARD, AGENT_HANDOFF_TARGET_GUARDS) === "none") targetGuard = "none";
  }
  span.setAttributes({
    [AGENT_HANDOFF_MEDIUM]: medium,
    [AGENT_HANDOFF_MAPPER]: mapper,
    [AGENT_HANDOFF_TARGET_GUARD]: targetGuard,
  });
}

/**
 * Graduated Containment labels: hook status, containment level, ceiling hits, goal blocked.
 *
 * Emitted by the endpoint hooks or local supervisor (Local) and the control plane (CP) on spans
 * they already create. Nothing here starts a span. The agent is identified by gen_ai.agent.id
 * (the `agentId` option), not by a trustabl.* key. Booleans and enums only: no prompts, paths,
 * tool arguments or policy text. Names are from section 2.1 of the Complete Collection.
 *
 * Each label is written only when given. true and false are both real answers for a boolean.
 */

import type { Span } from "@opentelemetry/api";

import {
  BRIDGE_ACCESS,
  CONTAINMENT_LEVEL,
  CONTAINMENT_LEVELS,
  type ContainmentLevel,
  GOAL_BLOCKED,
  HOOK_STATUS,
  HOOK_STATUSES,
  type HookStatus,
  POLICY_CEILING_HIT,
  UNSANDBOXED_RUN,
} from "./keys.js";
import { checkEnum, isUnusable } from "./spans.js";
import { AGENT_ID, checkAgentId, checkBool, writeGiven } from "./validate.js";

export interface ContainmentOptions {
  /** The agent (gen_ai.agent.id). */
  agentId?: string;
  /** "discover", "constrain", "isolate" or "graduate". The control plane writes it. */
  containmentLevel?: ContainmentLevel;
  /** "enabled" or "disabled". The endpoint writes it. */
  hookStatus?: HookStatus;
  /** The agent tried to exceed its ceiling. */
  policyCeilingHit?: boolean;
  /** The agent ran outside any sandbox. */
  unsandboxedRun?: boolean;
  /** The Level-3 local file bridge was used. */
  bridgeAccess?: boolean;
  /** A constrained agent could not reach a goal it could when only discovered. */
  goalBlocked?: boolean;
}

/** Label a span with the agent's containment state. */
export function markContainment(span: Span | undefined, opts: ContainmentOptions): void {
  if (isUnusable(span)) return;
  if (opts.agentId != null) checkAgentId(opts.agentId);
  if (opts.containmentLevel != null) checkEnum("containmentLevel", opts.containmentLevel, CONTAINMENT_LEVELS);
  if (opts.hookStatus != null) checkEnum("hookStatus", opts.hookStatus, HOOK_STATUSES);
  for (const [label, value] of [
    ["policyCeilingHit", opts.policyCeilingHit],
    ["unsandboxedRun", opts.unsandboxedRun],
    ["bridgeAccess", opts.bridgeAccess],
    ["goalBlocked", opts.goalBlocked],
  ] as const) {
    if (value != null) checkBool(label, value);
  }

  writeGiven(span, [
    [AGENT_ID, opts.agentId],
    [CONTAINMENT_LEVEL, opts.containmentLevel],
    [HOOK_STATUS, opts.hookStatus],
    [POLICY_CEILING_HIT, opts.policyCeilingHit],
    [UNSANDBOXED_RUN, opts.unsandboxedRun],
    [BRIDGE_ACCESS, opts.bridgeAccess],
    [GOAL_BLOCKED, opts.goalBlocked],
  ]);
}

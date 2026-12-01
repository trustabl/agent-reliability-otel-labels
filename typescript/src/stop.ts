/**
 * Stop Everywhere labels: a stop command, each PEP's result, residual activity, resume.
 *
 * Emitted by the Console, endpoint agent, hooks or launcher on spans they
 * already create. Nothing here starts a span. The stopped agent is identified
 * by gen_ai.agent.id (the `agentId` option), not by a trustabl.* key. Ids and
 * enums only: no tool arguments, prompts, policy text or error messages.
 *
 * trustabl.stop.command_id, .scope, .pep_status, .reversible and trustabl.pep
 * come from the Complete Collection (section 2.7). trustabl.stop.pep_reason,
 * .duration_s, .residual_activity and .resumed are PROPOSED and not yet in the
 * attribute spec; see spec/keys.json, "stop_everywhere".
 */

import type { Span } from "@opentelemetry/api";

import {
  PEP,
  PEPS,
  type Pep,
  STOP_COMMAND_ID,
  STOP_DURATION_S,
  STOP_PEP_REASON,
  STOP_PEP_REASONS,
  STOP_PEP_STATUS,
  STOP_PEP_STATUSES,
  STOP_RESIDUAL_ACTIVITY,
  STOP_RESUMED,
  STOP_REVERSIBLE,
  STOP_SCOPE,
  STOP_SCOPES,
  type StopPepReason,
  type StopPepStatus,
  type StopScope,
} from "./keys.js";
import { checkEnum, isUnusable } from "./spans.js";

const AGENT_ID = "gen_ai.agent.id";

function checkId(label: string, value: unknown): void {
  if (typeof value !== "string" || value === "") {
    throw new RangeError(`${label} must be a non-empty string, got ${JSON.stringify(value)}`);
  }
}

function checkDuration(durationS: unknown): void {
  if (typeof durationS !== "number" || !Number.isFinite(durationS) || durationS < 0) {
    throw new RangeError(
      `durationS must be a finite number of seconds >= 0, got ${JSON.stringify(durationS)}`,
    );
  }
}

export interface StopCommandOptions {
  commandId: string;
  scope: StopScope;
  /** Written when given: true and false are both real answers. */
  reversible?: boolean;
  /** The stopped agent (gen_ai.agent.id). */
  agentId?: string;
  /** PROPOSED. Overall time to stop, in seconds (decimal). */
  durationS?: number;
}

/** Label the span for one stop command. */
export function markStopCommand(span: Span | undefined, opts: StopCommandOptions): void {
  if (isUnusable(span)) return;
  checkId("commandId", opts.commandId);
  checkEnum("scope", opts.scope, STOP_SCOPES);
  if (opts.reversible != null && typeof opts.reversible !== "boolean") {
    throw new RangeError(`reversible must be a boolean, got ${JSON.stringify(opts.reversible)}`);
  }
  if (opts.durationS != null) checkDuration(opts.durationS);
  if (opts.agentId != null) checkId("agentId", opts.agentId);

  span.setAttribute(STOP_COMMAND_ID, opts.commandId);
  span.setAttribute(STOP_SCOPE, opts.scope);
  if (opts.reversible != null) span.setAttribute(STOP_REVERSIBLE, opts.reversible);
  if (opts.durationS != null) span.setAttribute(STOP_DURATION_S, opts.durationS);
  if (opts.agentId != null) span.setAttribute(AGENT_ID, opts.agentId);
}

export interface StopPepOptions {
  commandId: string;
  pep: Pep;
  status: StopPepStatus;
  /** The stopped agent (gen_ai.agent.id). */
  agentId?: string;
  /** PROPOSED. Why the PEP is pending or failed. Refused with "acked". */
  reason?: StopPepReason;
  /** PROPOSED. This PEP's time to stop, in seconds (decimal). */
  durationS?: number;
}

/**
 * Label one enforcement point's result for a stop command. Emit a new span or
 * event when a pending PEP later acks; a rule reads the latest status per
 * command and PEP.
 */
export function markStopPep(span: Span | undefined, opts: StopPepOptions): void {
  if (isUnusable(span)) return;
  checkId("commandId", opts.commandId);
  checkEnum("pep", opts.pep, PEPS);
  checkEnum("status", opts.status, STOP_PEP_STATUSES);
  if (opts.reason != null) {
    checkEnum("reason", opts.reason, STOP_PEP_REASONS);
    if (opts.status === "acked") {
      throw new RangeError("reason is for a pending or failed PEP, not an acked one");
    }
  }
  if (opts.durationS != null) checkDuration(opts.durationS);
  if (opts.agentId != null) checkId("agentId", opts.agentId);

  span.setAttribute(STOP_COMMAND_ID, opts.commandId);
  span.setAttribute(PEP, opts.pep);
  span.setAttribute(STOP_PEP_STATUS, opts.status);
  if (opts.reason != null) span.setAttribute(STOP_PEP_REASON, opts.reason);
  if (opts.durationS != null) span.setAttribute(STOP_DURATION_S, opts.durationS);
  if (opts.agentId != null) span.setAttribute(AGENT_ID, opts.agentId);
}

/** PROPOSED. Flag a span as activity by an agent after its stop was confirmed. */
export function markStopResidual(
  span: Span | undefined,
  opts: { commandId: string; agentId?: string },
): void {
  if (isUnusable(span)) return;
  checkId("commandId", opts.commandId);
  if (opts.agentId != null) checkId("agentId", opts.agentId);
  span.setAttribute(STOP_COMMAND_ID, opts.commandId);
  span.setAttribute(STOP_RESIDUAL_ACTIVITY, true);
  if (opts.agentId != null) span.setAttribute(AGENT_ID, opts.agentId);
}

/** PROPOSED. Flag the span that resumes (reverses) a stop command. */
export function markStopResumed(
  span: Span | undefined,
  opts: { commandId: string; agentId?: string },
): void {
  if (isUnusable(span)) return;
  checkId("commandId", opts.commandId);
  if (opts.agentId != null) checkId("agentId", opts.agentId);
  span.setAttribute(STOP_COMMAND_ID, opts.commandId);
  span.setAttribute(STOP_RESUMED, true);
  if (opts.agentId != null) span.setAttribute(AGENT_ID, opts.agentId);
}

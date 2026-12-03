/**
 * Contract-Drift labels: the runtime diverged from its contract, and where it was seen.
 *
 * Emitted by the control plane (CP) and enforcement points (PEP) on spans they already create.
 * Nothing here starts a span. The agent is identified by gen_ai.agent.id (the `agentId` option).
 * Booleans and an enum only. Names are from section 2.5 of the Complete Collection.
 *
 * `pep` takes the six values of trustabl.pep in the collection's section 1 (openshell,
 * strands_box, mxc, hypershield, gateway, opa). trustabl.pep itself is added by the Stop
 * Everywhere branch.
 */

import type { Span } from "@opentelemetry/api";

import {
  DRIFT_CEILING_NARROWED,
  DRIFT_DETECTED,
  DRIFT_GOAL,
  DRIFT_PEP,
  DRIFT_PEPS,
  type DriftPep,
} from "./keys.js";
import { checkEnum, isUnusable } from "./spans.js";
import { AGENT_ID, checkAgentId, checkBool, writeGiven } from "./validate.js";

export interface ContractDriftOptions {
  /** The agent (gen_ai.agent.id). */
  agentId?: string;
  /** The runtime diverged from its contract. */
  detected?: boolean;
  /** Where the drift was observed. */
  pep?: DriftPep;
  /** Goal drift, which is a different thing from contract drift. */
  goal?: boolean;
  /** An identity ceiling tightened the contract. */
  ceilingNarrowed?: boolean;
}

/** Label a span with contract-drift facts. Each is written only when given; false is real. */
export function markContractDrift(span: Span | undefined, opts: ContractDriftOptions): void {
  if (isUnusable(span)) return;
  if (opts.agentId != null) checkAgentId(opts.agentId);
  if (opts.pep != null) checkEnum("pep", opts.pep, DRIFT_PEPS);
  for (const [label, value] of [
    ["detected", opts.detected],
    ["goal", opts.goal],
    ["ceilingNarrowed", opts.ceilingNarrowed],
  ] as const) {
    if (value != null) checkBool(label, value);
  }

  writeGiven(span, [
    [AGENT_ID, opts.agentId],
    [DRIFT_DETECTED, opts.detected],
    [DRIFT_PEP, opts.pep],
    [DRIFT_GOAL, opts.goal],
    [DRIFT_CEILING_NARROWED, opts.ceilingNarrowed],
  ]);
}

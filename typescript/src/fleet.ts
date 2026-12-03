/**
 * Fleet Watch labels: a correlated incident, its root-cause key, and how far it reaches.
 *
 * Emitted by the control plane (CP) on spans it already creates. Nothing here starts a span. The
 * agent is identified by gen_ai.agent.id (the `agentId` option). Ids, counts, booleans and one
 * enum-shaped key only. Names are from section 2.6 of the Complete Collection.
 *
 * topCorrelation is "file:<ref>", "host:<ref>" or "class+multi-identity". <ref> must be an id or
 * a hash of the file or host, never a path or a host name: those are content and are rejected.
 */

import type { Span } from "@opentelemetry/api";

import {
  FLEET_ALSO_EXPOSED,
  FLEET_BLACKLIST_ACTIVE,
  FLEET_CORRELATION_RANK,
  FLEET_INCIDENT_ID,
  FLEET_TOP_CORRELATION,
} from "./keys.js";
import { isUnusable } from "./spans.js";
import {
  AGENT_ID,
  checkAgentId,
  checkBool,
  checkCorrelation,
  checkCount,
  checkToken,
  writeGiven,
} from "./validate.js";

export interface FleetWatchOptions {
  /** The agent (gen_ai.agent.id). */
  agentId?: string;
  /** The correlated incident, such as "inc_01". */
  incidentId?: string;
  /** The highest-ranked root-cause key. */
  topCorrelation?: string;
  /** Its rank among several correlations (1 is the top). */
  correlationRank?: number;
  /** How many other agents touched the same artifact. Zero is written. */
  alsoExposed?: number;
  /** A temporary root-cause deny is in force. */
  blacklistActive?: boolean;
}

/** Label a span with Fleet Watch facts about one incident. Each is written only when given. */
export function markFleetWatch(span: Span | undefined, opts: FleetWatchOptions): void {
  if (isUnusable(span)) return;
  if (opts.agentId != null) checkAgentId(opts.agentId);
  if (opts.incidentId != null) checkToken("incidentId", opts.incidentId);
  if (opts.topCorrelation != null) checkCorrelation("topCorrelation", opts.topCorrelation);
  if (opts.correlationRank != null) checkCount("correlationRank", opts.correlationRank, 1);
  if (opts.alsoExposed != null) checkCount("alsoExposed", opts.alsoExposed, 0);
  if (opts.blacklistActive != null) checkBool("blacklistActive", opts.blacklistActive);

  writeGiven(span, [
    [AGENT_ID, opts.agentId],
    [FLEET_INCIDENT_ID, opts.incidentId],
    [FLEET_TOP_CORRELATION, opts.topCorrelation],
    [FLEET_CORRELATION_RANK, opts.correlationRank],
    [FLEET_ALSO_EXPOSED, opts.alsoExposed],
    [FLEET_BLACKLIST_ACTIVE, opts.blacklistActive],
  ]);
}

/**
 * Egress TLS posture on the client span of a model or tool request.
 *
 * Repeat calls on one span keep the weakest posture, and a verified call
 * followed by one with verification off on the same span is recorded as a
 * downgrade even when the caller didn't say so: that retry is the nanobot bug.
 * A switch to plain HTTP is a different URL and is not detected. Enums only:
 * no host, URL or certificate data.
 */

import type { Span } from "@opentelemetry/api";

import {
  EGRESS_TLS_DOWNGRADE,
  EGRESS_TLS_DOWNGRADES,
  EGRESS_TLS_VERIFIES,
  EGRESS_TLS_VERIFY,
  type EgressTlsDowngrade,
  type EgressTlsVerify,
} from "./keys.js";
import { checkEnum, existing, isUnusable } from "./spans.js";

/** Strongest first. not_tls is weakest: nothing was encrypted at all. */
const STRENGTH: Readonly<Record<string, number>> = { full: 3, custom_ca: 2, off: 1, not_tls: 0 };
const VERIFIED: ReadonlySet<string> = new Set(["full", "custom_ca"]);

export interface EgressTls {
  readonly verify: EgressTlsVerify;
  /** Defaults to "none" (so does null). Pass "retry_unverified" when the unverified retry is a separate span. */
  readonly downgrade?: EgressTlsDowngrade;
}

/**
 * Record the TLS posture of the connection that carried this request. An
 * invalid value, or a verified verify ("full", "custom_ca") with downgrade
 * "retry_unverified", throws RangeError and writes nothing.
 *
 * A second call on the same span keeps the weakest posture (full > custom_ca
 * > off > not_tls). If the span's posture so far is verified
 * ("full"/"custom_ca") and this call is "off", tls_downgrade becomes
 * "retry_unverified". The span keeps no call history, so once an unverified
 * posture is recorded a later "off" is not a new downgrade (full, not_tls, off
 * ends "not_tls" / "none"). A later "not_tls" is a different URL and is not
 * detected. "retry_unverified" never goes back to "none" on one span. A span
 * whose attributes cannot be read has nothing to merge with, so each call is
 * written as given.
 */
export function markEgressTls(span: Span | undefined, t: EgressTls): void {
  if (isUnusable(span)) return;
  let verify: string = t.verify;
  let downgrade: string = t.downgrade ?? "none";
  checkEnum("egress tls verify", verify, EGRESS_TLS_VERIFIES);
  checkEnum("egress tls downgrade", downgrade, EGRESS_TLS_DOWNGRADES);
  if (VERIFIED.has(verify) && downgrade === "retry_unverified") {
    throw new RangeError(`egress tls downgrade "retry_unverified" needs an unverified connection, got verify "${verify}"`);
  }
  const earlier = existing(span, EGRESS_TLS_VERIFY);
  if (typeof earlier === "string" && Object.hasOwn(STRENGTH, earlier)) {
    if (VERIFIED.has(earlier) && verify === "off") downgrade = "retry_unverified";
    if (STRENGTH[earlier] < STRENGTH[verify]) verify = earlier;
  }
  // Never goes back to none on one span.
  if (existing(span, EGRESS_TLS_DOWNGRADE) === "retry_unverified") downgrade = "retry_unverified";
  span.setAttributes({ [EGRESS_TLS_VERIFY]: verify, [EGRESS_TLS_DOWNGRADE]: downgrade });
}

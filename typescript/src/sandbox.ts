/**
 * Sandbox Policy Assurance labels: proof and prover results, ceiling hits, policy hashes.
 *
 * Emitted by the control plane (CP) and the sandbox supervisor or enforcement point (PEP) on
 * spans they already create. Nothing here starts a span. The agent is identified by
 * gen_ai.agent.id (the `agentId` option). Enums, booleans, a version token and hashes only: no
 * policy text, hosts or paths. Names are from section 2.4 of the Complete Collection.
 *
 * trustabl.sandbox.prover_counterexample is not emitted: its value is a host or path, which is
 * content. See spec/keys.json, "feature_labels_a", "skipped".
 *
 * tipHash is the compiled policy's Merkle-DAG tip; loadedHash is the hash of what the PEP
 * actually loaded. A rule compares them, so both must be 64 lowercase hex characters.
 */

import type { Span } from "@opentelemetry/api";

import {
  PROOF_RESULTS,
  PROVER_RESULTS,
  type ProofResult,
  type ProverResult,
  SANDBOX_CEILING_HIT,
  SANDBOX_LOADED_HASH,
  SANDBOX_PROOF_RESULT,
  SANDBOX_PROVER_RESULT,
  SANDBOX_SCHEMA_VERSION,
  SANDBOX_TIGHTENER_PROPOSED,
  SANDBOX_TIP_HASH,
} from "./keys.js";
import { checkEnum, isUnusable } from "./spans.js";
import { AGENT_ID, checkAgentId, checkBool, checkSha256, checkVersion, writeGiven } from "./validate.js";

export interface SandboxAssuranceOptions {
  /** The agent (gen_ai.agent.id). */
  agentId?: string;
  /** "pass" or "fail". */
  proofResult?: ProofResult;
  /** "unsat", "sat", "unknown" or "disabled". */
  proverResult?: ProverResult;
  /** An identity or contract ceiling blocked something. */
  ceilingHit?: boolean;
  /** A narrower policy was offered. */
  tightenerProposed?: boolean;
  /** A version token such as "openshell-1.2". */
  schemaVersion?: string;
  /** sha256 hex of the compiled policy's tip. */
  tipHash?: string;
  /** sha256 hex of the policy actually loaded. */
  loadedHash?: string;
}

/** Label a span with a sandbox policy's assurance state. Each label is written only when given. */
export function markSandboxAssurance(span: Span | undefined, opts: SandboxAssuranceOptions): void {
  if (isUnusable(span)) return;
  if (opts.agentId != null) checkAgentId(opts.agentId);
  if (opts.proofResult != null) checkEnum("proofResult", opts.proofResult, PROOF_RESULTS);
  if (opts.proverResult != null) checkEnum("proverResult", opts.proverResult, PROVER_RESULTS);
  if (opts.ceilingHit != null) checkBool("ceilingHit", opts.ceilingHit);
  if (opts.tightenerProposed != null) checkBool("tightenerProposed", opts.tightenerProposed);
  if (opts.schemaVersion != null) checkVersion("schemaVersion", opts.schemaVersion);
  if (opts.tipHash != null) checkSha256("tipHash", opts.tipHash);
  if (opts.loadedHash != null) checkSha256("loadedHash", opts.loadedHash);

  writeGiven(span, [
    [AGENT_ID, opts.agentId],
    [SANDBOX_PROOF_RESULT, opts.proofResult],
    [SANDBOX_PROVER_RESULT, opts.proverResult],
    [SANDBOX_CEILING_HIT, opts.ceilingHit],
    [SANDBOX_TIGHTENER_PROPOSED, opts.tightenerProposed],
    [SANDBOX_SCHEMA_VERSION, opts.schemaVersion],
    [SANDBOX_TIP_HASH, opts.tipHash],
    [SANDBOX_LOADED_HASH, opts.loadedHash],
  ]);
}

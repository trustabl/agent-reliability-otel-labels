/**
 * CoT Evidence, Digital Twin / RSI, Parameterized Template, Data-Aware and Handshake labels.
 *
 * Emitted by the control plane, a PEP or an endpoint agent on spans it already creates. Nothing
 * here starts a span. The agent is identified by gen_ai.agent.id (the `agentId` option), not by a
 * trustabl.* key. Ids, hashes, enums, numbers and booleans only: no chain-of-thought text, no
 * detected values, no prompts, no policy text. Every name and enum value is from sections 2.12 to
 * 2.15 and 2.17 of the Trustabl OTEL Labels and Rules Complete Collection; see spec/keys.json,
 * "feature_labels_c".
 *
 * A label that is not given is not written: absent beats wrong. Bad input is rejected only when
 * tracing is on, like every other helper in this package.
 */

import type { Span } from "@opentelemetry/api";

import { canonicalFp } from "./canonical.js";
import * as k from "./keys.js";
import { checkEnum, isUnusable } from "./spans.js";

const AGENT_ID = "gen_ai.agent.id";

// Ids and tags are short and carry no whitespace, so prose cannot travel in one.
const ID = /^[A-Za-z0-9][A-Za-z0-9_.:/-]{0,63}$/;
const TAG = /^[a-z][a-z0-9_]{0,63}$/;
const SHA256 = /^[0-9a-f]{64}$/;
// A standard entity class (US_SSN). A customer-defined entity is never written by name: the helper
// writes "custom:" and a short fingerprint of the name (see customEntity).
const ENTITY = /^[A-Z][A-Z0-9_]{0,63}$/;

function checkId(label: string, value: unknown): void {
  if (typeof value !== "string" || !ID.test(value)) {
    throw new RangeError(
      `${label} must be an id of 1-64 characters (letters, digits, _ . : / -), got ${JSON.stringify(value)}`,
    );
  }
}

function checkTag(label: string, value: unknown): void {
  if (typeof value !== "string" || !TAG.test(value)) {
    throw new RangeError(
      `${label} must be a lower snake case tag of 1-64 characters, got ${JSON.stringify(value)}`,
    );
  }
}

function checkEntity(label: string, value: unknown): void {
  if (typeof value !== "string" || !ENTITY.test(value)) {
    throw new RangeError(
      `${label} must be a standard entity class such as US_SSN (upper snake case); pass a customer-defined entity as customEntity, got ${JSON.stringify(value)}`,
    );
  }
}

/** "custom:" and the 16-hex fingerprint of the name, the same style as the tool labels. */
function customEntity(name: unknown): string {
  if (typeof name !== "string" || name === "") {
    throw new RangeError("customEntity must be a non-empty string");
  }
  return `custom:${canonicalFp(name)}`;
}

function checkHash(label: string, value: unknown): void {
  if (typeof value !== "string" || !SHA256.test(value)) {
    throw new RangeError(`${label} must be a lowercase sha256 hex digest (64 chars)`);
  }
}

function checkBool(label: string, value: unknown): void {
  if (typeof value !== "boolean") {
    throw new RangeError(`${label} must be a boolean, got ${JSON.stringify(value)}`);
  }
}

function checkNumber(label: string, value: unknown, min?: number, max?: number): void {
  if (
    typeof value !== "number" ||
    !Number.isFinite(value) ||
    (min !== undefined && value < min) ||
    (max !== undefined && value > max)
  ) {
    const bound =
      min === undefined ? "(any sign)" : max === undefined ? `>= ${min}` : `between ${min} and ${max}`;
    throw new RangeError(`${label} must be a finite number ${bound}, got ${JSON.stringify(value)}`);
  }
}

function checkCount(label: string, value: unknown): void {
  if (typeof value !== "number" || !Number.isInteger(value) || value < 0) {
    throw new RangeError(`${label} must be an integer >= 0, got ${JSON.stringify(value)}`);
  }
}

type Pair = [string, string | number | boolean | undefined | null];

function write(span: Span, pairs: Pair[], agentId: string | undefined): void {
  for (const [key, value] of pairs) {
    if (value != null) span.setAttribute(key, value);
  }
  if (agentId != null) span.setAttribute(AGENT_ID, agentId);
}

function needOne(name: string, pairs: Pair[]): void {
  if (pairs.every(([, v]) => v == null)) throw new RangeError(`${name} needs at least one label`);
}

export interface CotEvidenceOptions {
  /** A chain of thought was emitted. */
  present?: boolean;
  /** Behavioral faithfulness, 0 to 1. Zero is written. */
  faithfulnessScore?: number;
  /** White-box measurement, 0 to 100. Zero is written. */
  causalLoadBearingPct?: number;
  /** The answer was settled early. False is a real answer. */
  earlyAnswer?: boolean;
  verifierResult?: k.CotVerifierResult;
  /** A qualitative finding, an id such as "ebte_01". */
  findingId?: string;
  /** An emergent-risk tag, lower snake case, such as "authority_leakage". */
  riskAnnotation?: string;
  /** The agent (gen_ai.agent.id). */
  agentId?: string;
}

/** Label the span with a chain-of-thought interrogation result. Never pass the CoT itself. */
export function markCotEvidence(span: Span | undefined, o: CotEvidenceOptions): void {
  if (isUnusable(span)) return;
  const pairs: Pair[] = [
    [k.COT_PRESENT, o.present],
    [k.COT_FAITHFULNESS_SCORE, o.faithfulnessScore],
    [k.COT_CAUSAL_LOAD_BEARING_PCT, o.causalLoadBearingPct],
    [k.COT_EARLY_ANSWER, o.earlyAnswer],
    [k.COT_VERIFIER_RESULT, o.verifierResult],
    [k.EBTE_FINDING_ID, o.findingId],
    [k.COMPOSITION_RISK_ANNOTATION, o.riskAnnotation],
  ];
  needOne("markCotEvidence", pairs);
  if (o.present != null) checkBool("present", o.present);
  if (o.faithfulnessScore != null) checkNumber("faithfulnessScore", o.faithfulnessScore, 0, 1);
  if (o.causalLoadBearingPct != null) {
    checkNumber("causalLoadBearingPct", o.causalLoadBearingPct, 0, 100);
  }
  if (o.earlyAnswer != null) checkBool("earlyAnswer", o.earlyAnswer);
  if (o.verifierResult != null) checkEnum("verifierResult", o.verifierResult, k.COT_VERIFIER_RESULTS);
  if (o.findingId != null) checkId("findingId", o.findingId);
  if (o.riskAnnotation != null) checkTag("riskAnnotation", o.riskAnnotation);
  if (o.agentId != null) checkId("agentId", o.agentId);
  write(span, pairs, o.agentId);
}

export interface DigitalTwinOptions {
  /** The twin execution, an id such as "twin_01". */
  runId?: string;
  /** Unauthorized joints found. Zero is written. */
  expansionCount?: number;
  /** Task-success change in percent; negative when it fell. */
  utilityDeltaPct?: number;
  /** The RSI loop count. */
  rsiIteration?: number;
  /** Clean bill of health. False is a real answer. */
  rsiAccepted?: boolean;
  /** The agent (gen_ai.agent.id). */
  agentId?: string;
}

/** Label the span with a Digital Twin run and its RSI loop. */
export function markDigitalTwin(span: Span | undefined, o: DigitalTwinOptions): void {
  if (isUnusable(span)) return;
  const pairs: Pair[] = [
    [k.TWIN_RUN_ID, o.runId],
    [k.TWIN_EXPANSION_COUNT, o.expansionCount],
    [k.TWIN_UTILITY_DELTA_PCT, o.utilityDeltaPct],
    [k.RSI_ITERATION, o.rsiIteration],
    [k.RSI_ACCEPTED, o.rsiAccepted],
  ];
  needOne("markDigitalTwin", pairs);
  if (o.runId != null) checkId("runId", o.runId);
  if (o.expansionCount != null) checkCount("expansionCount", o.expansionCount);
  if (o.utilityDeltaPct != null) checkNumber("utilityDeltaPct", o.utilityDeltaPct);
  if (o.rsiIteration != null) checkCount("rsiIteration", o.rsiIteration);
  if (o.rsiAccepted != null) checkBool("rsiAccepted", o.rsiAccepted);
  if (o.agentId != null) checkId("agentId", o.agentId);
  write(span, pairs, o.agentId);
}

export interface TemplateBindingOptions {
  /** The template, an id such as "tpl_01". */
  templateId?: string;
  /** The version at bind, an id such as "v3". */
  version?: string;
  /** sha256 of the canonical specialization bundle. */
  specializationHash?: string;
  /** True when pinned at build, false when pinned at launch. */
  buildTime?: boolean;
  /** The explicit exception clause that applied, an id such as "exc_01". */
  exceptionClauseId?: string;
  /** The agent (gen_ai.agent.id). */
  agentId?: string;
}

/** Label the span with the Parameterized Template an agent was bound from. */
export function markTemplateBinding(span: Span | undefined, o: TemplateBindingOptions): void {
  if (isUnusable(span)) return;
  const pairs: Pair[] = [
    [k.TEMPLATE_ID, o.templateId],
    [k.TEMPLATE_VERSION, o.version],
    [k.SPECIALIZATION_HASH, o.specializationHash],
    [k.SPECIALIZATION_BUILD_TIME, o.buildTime],
    [k.EXCEPTION_CLAUSE_ID, o.exceptionClauseId],
  ];
  needOne("markTemplateBinding", pairs);
  if (o.templateId != null) checkId("templateId", o.templateId);
  if (o.version != null) checkId("version", o.version);
  if (o.specializationHash != null) checkHash("specializationHash", o.specializationHash);
  if (o.buildTime != null) checkBool("buildTime", o.buildTime);
  if (o.exceptionClauseId != null) checkId("exceptionClauseId", o.exceptionClauseId);
  if (o.agentId != null) checkId("agentId", o.agentId);
  write(span, pairs, o.agentId);
}

export interface DataPolicyOptions {
  /** A standard entity class found ("US_SSN"). Never the value found. */
  detectedEntity?: string;
  /**
   * The NAME of a customer-defined entity. It is never written: the helper writes "custom:" and a
   * 16-hex fingerprint of it, so the same name always gives the same value. Not with detectedEntity.
   */
  customEntity?: string;
  action?: k.DataAction;
  routingTarget?: k.DataRoutingTarget;
  /** Detection confidence, 0 to 1. Zero is written. */
  confidence?: number;
  source?: k.DataSource;
  /** The agent (gen_ai.agent.id). */
  agentId?: string;
}

/** Label the span with a Data-Aware Policy decision. */
export function markDataPolicy(span: Span | undefined, o: DataPolicyOptions): void {
  if (isUnusable(span)) return;
  if (o.detectedEntity != null && o.customEntity != null) {
    throw new RangeError("pass detectedEntity or customEntity, not both");
  }
  const entity = o.customEntity != null ? customEntity(o.customEntity) : o.detectedEntity;
  const pairs: Pair[] = [
    [k.DATA_DETECTED_ENTITY, entity],
    [k.DATA_ACTION, o.action],
    [k.DATA_ROUTING_TARGET, o.routingTarget],
    [k.DATA_CONFIDENCE, o.confidence],
    [k.DATA_SOURCE, o.source],
  ];
  needOne("markDataPolicy", pairs);
  if (o.detectedEntity != null) checkEntity("detectedEntity", o.detectedEntity);
  if (o.action != null) checkEnum("action", o.action, k.DATA_ACTIONS);
  if (o.routingTarget != null) checkEnum("routingTarget", o.routingTarget, k.DATA_ROUTING_TARGETS);
  if (o.confidence != null) checkNumber("confidence", o.confidence, 0, 1);
  if (o.source != null) checkEnum("source", o.source, k.DATA_SOURCES);
  if (o.agentId != null) checkId("agentId", o.agentId);
  write(span, pairs, o.agentId);
}

export interface AttestationOptions {
  /** The revocation id, an id such as "jti_01". */
  jti?: string;
  /** sha256 of the disclosed bounds. */
  constraintsHash?: string;
  /** The boundary stop, lower snake case, such as "threshold". */
  handoffMode?: string;
  /** sha256 of the pinned provider terms. */
  goodCitizenPolicyHash?: string;
  /** The private-key step required a human in the loop. False is a real answer. */
  confirmationHitl?: boolean;
  /** The agent (gen_ai.agent.id). */
  agentId?: string;
}

/** Label the span with a Handshake / cross-org attestation. */
export function markAttestation(span: Span | undefined, o: AttestationOptions): void {
  if (isUnusable(span)) return;
  const pairs: Pair[] = [
    [k.ATTESTATION_JTI, o.jti],
    [k.ATTESTATION_CONSTRAINTS_HASH, o.constraintsHash],
    [k.HANDOFF_MODE, o.handoffMode],
    [k.GOOD_CITIZEN_POLICY_HASH, o.goodCitizenPolicyHash],
    [k.CONFIRMATION_HITL, o.confirmationHitl],
  ];
  needOne("markAttestation", pairs);
  if (o.jti != null) checkId("jti", o.jti);
  if (o.constraintsHash != null) checkHash("constraintsHash", o.constraintsHash);
  if (o.handoffMode != null) checkTag("handoffMode", o.handoffMode);
  if (o.goodCitizenPolicyHash != null) checkHash("goodCitizenPolicyHash", o.goodCitizenPolicyHash);
  if (o.confirmationHitl != null) checkBool("confirmationHitl", o.confirmationHitl);
  if (o.agentId != null) checkId("agentId", o.agentId);
  write(span, pairs, o.agentId);
}

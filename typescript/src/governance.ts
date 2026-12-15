/**
 * Company Policy, Budget, Spending Controls, Catalog and Obligations labels.
 *
 * Emitted by the control plane (or the Console) on spans it already creates.
 * Nothing here starts a span. The agent is identified by gen_ai.agent.id (the
 * `agentId` option), not by a trustabl.* key. Ids, hashes, enums, numbers and
 * booleans only: no policy text, no prompts, no error messages. Every name and
 * enum value is from sections 2.3, 2.9, 2.11 and 2.16 of the Trustabl OTEL
 * Labels and Rules Complete Collection; see spec/keys.json, "feature_labels_b".
 *
 * A label that is not given is not written: absent beats wrong. Bad input is
 * rejected only when tracing is on, like every other helper in this package.
 */

import type { Span } from "@opentelemetry/api";

import * as k from "./keys.js";
import { checkEnum, existing, isUnusable } from "./spans.js";

const AGENT_ID = "gen_ai.agent.id";

// Ids are short and carry no whitespace, so prose cannot travel in one.
const ID = /^[A-Za-z0-9][A-Za-z0-9_.:/-]{0,63}$/;
const SHA256 = /^[0-9a-f]{64}$/;

function checkId(label: string, value: unknown): void {
  if (typeof value !== "string" || !ID.test(value)) {
    throw new RangeError(
      `${label} must be an id of 1-64 characters (letters, digits, _ . : / -), got ${JSON.stringify(value)}`,
    );
  }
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

function checkNumber(label: string, value: unknown, min = 0, max?: number): void {
  if (
    typeof value !== "number" ||
    !Number.isFinite(value) ||
    value < min ||
    (max !== undefined && value > max)
  ) {
    const bound = max === undefined ? `>= ${min}` : `between ${min} and ${max}`;
    throw new RangeError(`${label} must be a finite number ${bound}, got ${JSON.stringify(value)}`);
  }
}

function checkDays(label: string, value: unknown): void {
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

export interface CompanyPolicyOptions {
  /** The exact live policy version, an id such as "v12". */
  version?: string;
  /** sha256 of the live policy, for drift detection. */
  hash?: string;
  /** Which policy rule fired, an id such as "data.copy_out_forbidden". */
  ruleId?: string;
  enforcement?: k.CompanyPolicyEnforcement;
  stage?: k.CompanyPolicyStage;
  /** Days of grace left. Zero is written. */
  graceRemainingDays?: number;
  waiverId?: string;
  /** False is a real answer. */
  securityRule?: boolean;
  /** The agent (gen_ai.agent.id). */
  agentId?: string;
}

/** Label the span with the Company Policy that applied. */
export function markCompanyPolicy(span: Span | undefined, o: CompanyPolicyOptions): void {
  if (isUnusable(span)) return;
  const pairs: Pair[] = [
    [k.COMPANY_POLICY_VERSION, o.version],
    [k.COMPANY_POLICY_HASH, o.hash],
    [k.COMPANY_POLICY_RULE_ID, o.ruleId],
    [k.COMPANY_POLICY_ENFORCEMENT, o.enforcement],
    [k.COMPANY_POLICY_STAGE, o.stage],
    [k.COMPANY_POLICY_GRACE_REMAINING_DAYS, o.graceRemainingDays],
    [k.COMPANY_POLICY_WAIVER_ID, o.waiverId],
    [k.COMPANY_POLICY_SECURITY_RULE, o.securityRule],
  ];
  needOne("markCompanyPolicy", pairs);
  if (o.version != null) checkId("version", o.version);
  if (o.hash != null) checkHash("hash", o.hash);
  if (o.ruleId != null) checkId("ruleId", o.ruleId);
  if (o.enforcement != null) checkEnum("enforcement", o.enforcement, k.COMPANY_POLICY_ENFORCEMENTS);
  if (o.stage != null) checkEnum("stage", o.stage, k.COMPANY_POLICY_STAGES);
  if (o.graceRemainingDays != null) checkDays("graceRemainingDays", o.graceRemainingDays);
  if (o.waiverId != null) checkId("waiverId", o.waiverId);
  if (o.securityRule != null) checkBool("securityRule", o.securityRule);
  if (o.agentId != null) checkId("agentId", o.agentId);
  write(span, pairs, o.agentId);
}

export interface BudgetOptions {
  packId?: string;
  /** The closest ceiling family. */
  meter?: k.BudgetMeter;
  /** How much of the closest cap is left, 0 to 100. Zero is written. */
  remainingPct?: number;
  /** The template's decision. */
  response?: k.BudgetResponse;
  agentId?: string;
}

/** Label the span with the Budget Policy state. */
export function markBudget(span: Span | undefined, o: BudgetOptions): void {
  if (isUnusable(span)) return;
  const pairs: Pair[] = [
    [k.BUDGET_PACK_ID, o.packId],
    [k.BUDGET_METER, o.meter],
    [k.BUDGET_REMAINING_PCT, o.remainingPct],
    [k.BUDGET_RESPONSE, o.response],
  ];
  needOne("markBudget", pairs);
  if (o.packId != null) checkId("packId", o.packId);
  if (o.meter != null) checkEnum("meter", o.meter, k.BUDGET_METERS);
  if (o.remainingPct != null) checkNumber("remainingPct", o.remainingPct, 0, 100);
  if (o.response != null) checkEnum("response", o.response, k.BUDGET_RESPONSES);
  if (o.agentId != null) checkId("agentId", o.agentId);
  write(span, pairs, o.agentId);
}

export interface SpendOptions {
  /** The ownership token. */
  reservationId?: string;
  /** The category, a short tag such as "airline". */
  functionTag?: string;
  /** A partial top-up. A plain number; the collection names no currency. */
  walletDelta?: number;
  /** False is a real answer. */
  hitlRequired?: boolean;
  /** The principal's daily authority. */
  slushAllocated?: number;
  /** The residual swept back. */
  residualReturned?: number;
  agentId?: string;
}

/** Label the span with a Spending Controls step. */
export function markSpend(span: Span | undefined, o: SpendOptions): void {
  if (isUnusable(span)) return;
  const pairs: Pair[] = [
    [k.SPEND_RESERVATION_ID, o.reservationId],
    [k.SPEND_FUNCTION_TAG, o.functionTag],
    [k.SPEND_WALLET_DELTA, o.walletDelta],
    [k.SPEND_HITL_REQUIRED, o.hitlRequired],
    [k.SPEND_SLUSH_ALLOCATED, o.slushAllocated],
    [k.SPEND_RESIDUAL_RETURNED, o.residualReturned],
  ];
  needOne("markSpend", pairs);
  if (o.reservationId != null) checkId("reservationId", o.reservationId);
  if (o.functionTag != null) checkId("functionTag", o.functionTag);
  if (o.walletDelta != null) checkNumber("walletDelta", o.walletDelta);
  if (o.hitlRequired != null) checkBool("hitlRequired", o.hitlRequired);
  if (o.slushAllocated != null) checkNumber("slushAllocated", o.slushAllocated);
  if (o.residualReturned != null) checkNumber("residualReturned", o.residualReturned);
  if (o.agentId != null) checkId("agentId", o.agentId);
  write(span, pairs, o.agentId);
}

export interface CatalogLaunchOptions {
  /** The approved binding launched. */
  entryId: string;
  /** The version actually run. */
  pinnedVersion?: string;
  grantType?: k.CatalogGrantType;
  launchResult?: k.CatalogLaunchResult;
  /** False is a real answer. */
  breakGlass?: boolean;
  /** False is a real answer. */
  chiefOfStaff?: boolean;
  agentId?: string;
}

/** Label the span for a one-click launch of an Agent Catalog entry. */
export function markCatalogLaunch(span: Span | undefined, o: CatalogLaunchOptions): void {
  if (isUnusable(span)) return;
  checkId("entryId", o.entryId);
  if (o.pinnedVersion != null) checkId("pinnedVersion", o.pinnedVersion);
  if (o.grantType != null) checkEnum("grantType", o.grantType, k.CATALOG_GRANT_TYPES);
  if (o.launchResult != null) checkEnum("launchResult", o.launchResult, k.CATALOG_LAUNCH_RESULTS);
  if (o.breakGlass != null) checkBool("breakGlass", o.breakGlass);
  if (o.chiefOfStaff != null) checkBool("chiefOfStaff", o.chiefOfStaff);
  if (o.agentId != null) checkId("agentId", o.agentId);
  write(
    span,
    [
      [k.CATALOG_ENTRY_ID, o.entryId],
      [k.CATALOG_PINNED_VERSION, o.pinnedVersion],
      [k.CATALOG_GRANT_TYPE, o.grantType],
      [k.CATALOG_LAUNCH_RESULT, o.launchResult],
      [k.CATALOG_BREAK_GLASS, o.breakGlass],
      [k.CATALOG_CHIEF_OF_STAFF, o.chiefOfStaff],
    ],
    o.agentId,
  );
}

export interface ObligationOptions {
  obligationId: string;
  status: k.ObligationStatus;
  trigger?: k.ObligationTrigger;
  /** False is a real answer. */
  blocking?: boolean;
  /** sha256 proof of discharge. Refused unless status is "fulfilled". */
  evidenceHash?: string;
  /** The safeguard the duty requires before its effect. */
  protection?: k.ObligationProtection;
  /** Was the effect reached on the planned route or a substitute one? */
  path?: k.ObligationPath;
  agentId?: string;
}

/** Riskiest last. A recorded path or status is never replaced by a lower one. */
const PATH_RISK: Readonly<Record<string, number>> = { planned: 0, unknown: 1, substitute: 2 };
const STATUS_RISK: Readonly<Record<string, number>> = { fulfilled: 0, pending: 1, timed_out: 2 };

/** The value already on the span if it is one of rank's strings, else undefined. */
function recorded(span: Span, key: string, rank: Readonly<Record<string, number>>): string | undefined {
  const value = existing(span, key);
  return typeof value === "string" && Object.hasOwn(rank, value) ? value : undefined;
}

function riskier(
  earlier: string | undefined,
  given: string | undefined,
  rank: Readonly<Record<string, number>>,
): string | undefined {
  if (earlier === undefined || (given != null && rank[given] >= rank[earlier])) return given;
  return earlier;
}

/**
 * Label the span with an Obligation's lifecycle state. Emit a new span when the
 * status changes; a rule reads the latest status per obligation id.
 *
 * `protection` names the safeguard the duty requires before its effect;
 * `path` says whether the effect was reached on the "planned" route or a
 * "substitute" one after a failure, or "unknown". Mark a duty fulfilled with
 * `evidenceHash` only when the evidence is bound to this resource; evidence
 * for another resource leaves it pending. Write `protection` and `path` only
 * on the span of the effect itself (or a child of it), with the status as it
 * stands then; use a new obligation id per protection and resource, and one
 * obligation per span.
 *
 * null or undefined means not given, and nothing is written for it. A value
 * of the wrong type throws RangeError and writes nothing.
 *
 * Repeat calls on one span: once the span records a path, that snapshot is
 * never weakened. `path` keeps the riskiest value (substitute > unknown >
 * planned) and `status` never goes to a less risky one (timed_out > pending >
 * fulfilled); `evidenceHash` is written only when the status written is
 * "fulfilled". The other keys are written as given. A span with no recorded
 * path (a lifecycle span) takes each call as given, the last call winning. A
 * recorded path or status that is not one of its strings counts as absent,
 * and a span whose attributes cannot be read takes each call as given.
 */
export function markObligation(span: Span | undefined, o: ObligationOptions): void {
  if (isUnusable(span)) return;
  checkId("obligationId", o.obligationId);
  checkEnum("status", o.status, k.OBLIGATION_STATUSES);
  if (o.trigger != null) checkEnum("trigger", o.trigger, k.OBLIGATION_TRIGGERS);
  if (o.blocking != null) checkBool("blocking", o.blocking);
  if (o.evidenceHash != null) {
    checkHash("evidenceHash", o.evidenceHash);
    if (o.status !== "fulfilled") {
      throw new RangeError("evidenceHash is the proof of discharge: only with status 'fulfilled'");
    }
  }
  if (o.protection != null) checkEnum("protection", o.protection, k.OBLIGATION_PROTECTIONS);
  if (o.path != null) checkEnum("path", o.path, k.OBLIGATION_PATHS);
  if (o.agentId != null) checkId("agentId", o.agentId);
  let status: string | undefined = o.status;
  let path: string | undefined = o.path ?? undefined;
  let evidenceHash = o.evidenceHash;
  const recordedPath = recorded(span, k.OBLIGATION_PATH, PATH_RISK);
  if (recordedPath !== undefined) {
    // The effect's snapshot: never weaken it.
    path = riskier(recordedPath, path, PATH_RISK);
    status = riskier(recorded(span, k.OBLIGATION_STATUS, STATUS_RISK), status, STATUS_RISK);
    if (status !== "fulfilled") evidenceHash = undefined;
  }
  write(
    span,
    [
      [k.OBLIGATION_ID, o.obligationId],
      [k.OBLIGATION_STATUS, status],
      [k.OBLIGATION_TRIGGER, o.trigger],
      [k.OBLIGATION_BLOCKING, o.blocking],
      [k.OBLIGATION_EVIDENCE_HASH, evidenceHash],
      [k.OBLIGATION_PROTECTION, o.protection],
      [k.OBLIGATION_PATH, path],
    ],
    o.agentId,
  );
}

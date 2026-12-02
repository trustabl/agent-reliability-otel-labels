/**
 * Agentic Identity, Admitter, Bound Estate, Collaboration and Intent labels.
 *
 * Emitted by the control plane (or a PEP) on spans it already creates. Nothing
 * here starts a span. The agent is gen_ai.agent.id (the `agentId` option). Ids,
 * hashes, enums, counts and booleans only: no prompts, no contract text. Names
 * and enum values are from sections 2.2, 2.8, 2.10, 2.18 and 2.19 of the
 * Trustabl OTEL Labels and Rules Complete Collection; see spec/keys.json,
 * "feature_labels_d" (two labels are renamed, one is skipped, and why).
 *
 * No helper writes a key the spec lists under "not_emitted_here" (trustabl.
 * contract_id, contract_hash, agent.id, bind.method, verdict, constraint.id).
 *
 * A label that is not given is not written: absent beats wrong. Bad input is
 * rejected only when tracing is on, like every other helper in this package.
 */

import type { Span } from "@opentelemetry/api";

import * as k from "./keys.js";
import { checkEnum, isUnusable } from "./spans.js";

const AGENT_ID = "gen_ai.agent.id";

const ID = /^[A-Za-z0-9][A-Za-z0-9_.:/-]{0,63}$/;
const SHA256 = /^[0-9a-f]{64}$/;
const PROFILE = /^[A-Za-z0-9][A-Za-z0-9_.:/@+-]{0,63}$/;
const EXTRACTOR = /^[A-Za-z0-9][A-Za-z0-9_.:/-]{0,40}( [A-Za-z0-9][A-Za-z0-9_.:/+-]{0,40})?$/;

type Value = string | number | boolean | undefined | null;

function bad(label: string, what: string, value: unknown): never {
  throw new RangeError(`${label} must be ${what}, got ${JSON.stringify(value)}`);
}

const id = (label: string, v: unknown): void => {
  if (typeof v !== "string" || !ID.test(v)) {
    bad(label, "an id of 1-64 characters (letters, digits, _ . : / -)", v);
  }
};
const hash = (label: string, v: unknown): void => {
  if (typeof v !== "string" || !SHA256.test(v)) bad(label, "a lowercase sha256 hex digest (64 chars)", v);
};
const bool = (label: string, v: unknown): void => {
  if (typeof v !== "boolean") bad(label, "a boolean", v);
};
const flag = (label: string, v: unknown): void => {
  if (v !== true) bad(label, "true (a flag: only true is accepted, absent means false)", v);
};
const count = (label: string, v: unknown): void => {
  if (typeof v !== "number" || !Number.isInteger(v) || v < 0) bad(label, "an integer >= 0", v);
};
const oneOf = (allowed: ReadonlySet<string>) => (label: string, v: unknown) =>
  checkEnum(label, v as string, allowed);
const profile = (label: string, v: unknown): void => {
  if (typeof v !== "string" || !PROFILE.test(v)) {
    bad(label, "a profile token of 1-64 characters (letters, digits, _ . : / @ + -)", v);
  }
};
const extractor = (label: string, v: unknown): void => {
  if (typeof v !== "string" || v.length > 64 || !EXTRACTOR.test(v)) {
    bad(label, "a name, optionally followed by one space and a version", v);
  }
};

function emit(
  fn: string,
  span: Span | undefined,
  fields: Array<[string, string, (label: string, v: unknown) => void, Value]>,
  agentId: string | undefined,
  required: string[] = [],
): void {
  if (isUnusable(span)) return;
  const given = fields.filter(([, , , v]) => v != null);
  for (const name of required) {
    if (!given.some(([n]) => n === name)) throw new RangeError(`${fn} needs ${name}`);
  }
  if (given.length === 0) throw new RangeError(`${fn} needs at least one label`);
  for (const [n, , check, v] of given) check(n, v);
  if (agentId != null) id("agentId", agentId);
  for (const [, key, , v] of given) span.setAttribute(key, v as string | number | boolean);
  if (agentId != null) span.setAttribute(AGENT_ID, agentId);
}

export interface IdentityOptions {
  /** Who the agent acts for. */
  delegatorId?: string;
  /** When the DelegationRecord was minted, integer Unix epoch seconds. */
  snapshotMintedAt?: number;
  /** sha256 of the signed snapshot. */
  snapshotHash?: string;
  bindingKind?: k.IdentityBindingKind;
  /** False is a real answer. */
  childWithinParent?: boolean;
  debtCode?: k.IdentityDebtCode;
  /** A flag: only true is accepted. */
  ansBinding?: true;
  /** A flag: only true is accepted. */
  mismatch?: true;
  /** The agent (gen_ai.agent.id). */
  agentId?: string;
}

/** Label the span with the Agentic Identity state. */
export function markIdentity(span: Span | undefined, o: IdentityOptions): void {
  emit(
    "markIdentity",
    span,
    [
      ["delegatorId", k.IDENTITY_DELEGATOR_ID, id, o.delegatorId],
      ["snapshotMintedAt", k.IDENTITY_SNAPSHOT_MINTED_AT, count, o.snapshotMintedAt],
      ["snapshotHash", k.IDENTITY_SNAPSHOT_HASH, hash, o.snapshotHash],
      ["bindingKind", k.IDENTITY_BINDING_KIND, oneOf(k.IDENTITY_BINDING_KINDS), o.bindingKind],
      ["childWithinParent", k.IDENTITY_CHILD_WITHIN_PARENT, bool, o.childWithinParent],
      ["debtCode", k.IDENTITY_DEBT_CODE, oneOf(k.IDENTITY_DEBT_CODES), o.debtCode],
      ["ansBinding", k.IDENTITY_ANS_BINDING, flag, o.ansBinding],
      ["mismatch", k.IDENTITY_MISMATCH, flag, o.mismatch],
    ],
    o.agentId,
  );
}

export interface AdmissionOptions {
  verdict?: k.AdmitVerdict;
  /** The refused emergent path, an id such as "joint_capability_crm_to_email". */
  expansionReason?: string;
  certId?: string;
  /** sha256 of the policy the certificate is bound to. */
  certPolicyHash?: string;
  sessionBand?: k.SessionBand;
  /** Unsatisfied duties. Zero is written. */
  obligationsPending?: number;
  /** The DSPM epoch, integer Unix epoch seconds. */
  dspmGraphEpoch?: number;
  dspmResidualVerdict?: k.DspmResidualVerdict;
  probePattern?: k.ProbePattern;
  payloadType?: k.PayloadType;
  agentId?: string;
}

/** Label the span with an Admitter outcome and session risk state. */
export function markAdmission(span: Span | undefined, o: AdmissionOptions): void {
  emit(
    "markAdmission",
    span,
    [
      ["verdict", k.ADMIT_VERDICT, oneOf(k.ADMIT_VERDICTS), o.verdict],
      ["expansionReason", k.ADMIT_EXPANSION_REASON, id, o.expansionReason],
      ["certId", k.CERT_ID, id, o.certId],
      ["certPolicyHash", k.CERT_POLICY_HASH, hash, o.certPolicyHash],
      ["sessionBand", k.SESSION_BAND, oneOf(k.SESSION_BANDS), o.sessionBand],
      ["obligationsPending", k.SESSION_OBLIGATIONS_PENDING, count, o.obligationsPending],
      ["dspmGraphEpoch", k.DSPM_GRAPH_EPOCH, count, o.dspmGraphEpoch],
      [
        "dspmResidualVerdict",
        k.DSPM_RESIDUAL_VERDICT,
        oneOf(k.DSPM_RESIDUAL_VERDICTS),
        o.dspmResidualVerdict,
      ],
      ["probePattern", k.PROBE_PATTERN, oneOf(k.PROBE_PATTERNS), o.probePattern],
      ["payloadType", k.PAYLOAD_TYPE, oneOf(k.PAYLOAD_TYPES), o.payloadType],
    ],
    o.agentId,
  );
}

export interface BoundEstateOptions {
  /** The estate primary key. Required. */
  bindId: string;
  /** sha256 of the accepted pack. */
  policyHash?: string;
  certStatus?: k.BindCertStatus;
  budgetBand?: k.BindBudgetBand;
  agentId?: string;
}

/** Label the span with a Bound Estate record. Never writes trustabl.bind.method. */
export function markBoundEstate(span: Span | undefined, o: BoundEstateOptions): void {
  emit(
    "markBoundEstate",
    span,
    [
      ["bindId", k.BIND_ID, id, o.bindId],
      ["policyHash", k.BIND_POLICY_HASH, hash, o.policyHash],
      ["certStatus", k.BIND_CERT_STATUS, oneOf(k.BIND_CERT_STATUSES), o.certStatus],
      ["budgetBand", k.BIND_BUDGET_BAND, oneOf(k.BIND_BUDGET_BANDS), o.budgetBand],
    ],
    o.agentId,
    ["bindId"],
  );
}

export interface EdgeOptions {
  /** The edge type. Required. */
  edgeType: k.EdgeType;
  /** Why a refused edge was refused, an id such as "joint_capability_crm_to_email". */
  expansionReason?: string;
  agentId?: string;
}

/** Label the span with a Composition Map edge. */
export function markEdge(span: Span | undefined, o: EdgeOptions): void {
  emit(
    "markEdge",
    span,
    [
      ["edgeType", k.EDGE_TYPE, oneOf(k.EDGE_TYPES), o.edgeType],
      ["expansionReason", k.EDGE_EXPANSION_REASON, id, o.expansionReason],
    ],
    o.agentId,
    ["edgeType"],
  );
}

export interface CollaborationOptions {
  /** The collaboration contract; written as trustabl.collab.contract_id. */
  collabContractId?: string;
  parentContractId?: string;
  /** A token such as "WorkPacket", "TaskAssign" or "Settle". */
  messageType?: string;
  dataClass?: string;
  visibilityScope?: string;
  taskId?: string;
  goalId?: string;
  /** A flag: only true is accepted. */
  subagent?: true;
  assessmentId?: string;
  agentId?: string;
}

/** Label the span with a Collaboration Contract protocol step. */
export function markCollaboration(span: Span | undefined, o: CollaborationOptions): void {
  emit(
    "markCollaboration",
    span,
    [
      ["collabContractId", k.COLLAB_CONTRACT_ID, id, o.collabContractId],
      ["parentContractId", k.PARENT_CONTRACT_ID, id, o.parentContractId],
      ["messageType", k.MESSAGE_TYPE, id, o.messageType],
      ["dataClass", k.DATA_CLASS, id, o.dataClass],
      ["visibilityScope", k.VISIBILITY_SCOPE, id, o.visibilityScope],
      ["taskId", k.TASK_ID, id, o.taskId],
      ["goalId", k.GOAL_ID, id, o.goalId],
      ["subagent", k.SUBAGENT, flag, o.subagent],
      ["assessmentId", k.ASSESSMENT_ID, id, o.assessmentId],
    ],
    o.agentId,
  );
}

export interface IntentOptions {
  /** The deciding rule; written as trustabl.intent.rule_id. */
  ruleId?: string;
  ruleSource?: k.RuleSource;
  /** The narrowing profile, such as "repo-work@2". */
  taskProfile?: string;
  /** Integer >= 0. Zero is written. */
  enforcementStrength?: number;
  /** The extractor and version, such as "config-parser 0.3.1". */
  extractorVersion?: string;
  agentId?: string;
}

/** Label the span with Intent Extractor provenance. The contract hash is the deployment's. */
export function markIntent(span: Span | undefined, o: IntentOptions): void {
  emit(
    "markIntent",
    span,
    [
      ["ruleId", k.INTENT_RULE_ID, id, o.ruleId],
      ["ruleSource", k.RULE_SOURCE, oneOf(k.RULE_SOURCES), o.ruleSource],
      ["taskProfile", k.TASK_PROFILE, profile, o.taskProfile],
      ["enforcementStrength", k.ENFORCEMENT_STRENGTH, count, o.enforcementStrength],
      ["extractorVersion", k.EXTRACTOR_VERSION, extractor, o.extractorVersion],
    ],
    o.agentId,
  );
}

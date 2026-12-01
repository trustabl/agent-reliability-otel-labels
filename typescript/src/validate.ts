/**
 * Input checks shared by the batch A label helpers (containment, sandbox, drift, fleet).
 *
 * Every check throws RangeError (Python raises ValueError). The helpers run them only after
 * confirming there is a usable span, and before writing anything, so a rejected call leaves the
 * span untouched.
 */

import type { Span } from "@opentelemetry/api";

const AGENT_ID_RE = /^\S{1,128}$/;
const TOKEN_RE = /^[A-Za-z0-9._:-]{1,64}$/;
const VERSION_RE = /^[A-Za-z0-9._-]{1,64}$/;
const SHA256_RE = /^[0-9a-f]{64}$/;
const REF_RE = /^[A-Za-z0-9_-]{1,64}$/;

export const AGENT_ID = "gen_ai.agent.id";

const show = (value: unknown): string => JSON.stringify(value) ?? String(value);

export function checkBool(label: string, value: unknown): void {
  if (typeof value !== "boolean") throw new RangeError(`${label} must be a boolean, got ${show(value)}`);
}

export function checkCount(label: string, value: unknown, minimum: number): void {
  if (typeof value !== "number" || !Number.isInteger(value) || value < minimum) {
    throw new RangeError(`${label} must be an integer >= ${minimum}, got ${show(value)}`);
  }
}

function checkStr(label: string, value: unknown, pattern: RegExp, what: string): void {
  if (typeof value !== "string" || !pattern.test(value)) {
    throw new RangeError(`${label} must be ${what}, got ${show(value)}`);
  }
}

export const checkAgentId = (value: unknown): void =>
  checkStr("agentId", value, AGENT_ID_RE, "a non-empty id without whitespace (128 chars max)");
export const checkToken = (label: string, value: unknown): void =>
  checkStr(label, value, TOKEN_RE, "an id token [A-Za-z0-9._:-], 1 to 64 characters");
export const checkVersion = (label: string, value: unknown): void =>
  checkStr(label, value, VERSION_RE, "a version token [A-Za-z0-9._-], 1 to 64 characters");
export const checkSha256 = (label: string, value: unknown): void =>
  checkStr(label, value, SHA256_RE, "64 lowercase hex characters (a sha256)");

/** 'class+multi-identity', or 'file:<ref>' / 'host:<ref>' with <ref> an id or hash token. */
export function checkCorrelation(label: string, value: unknown): void {
  if (value === "class+multi-identity") return;
  if (typeof value === "string") {
    const i = value.indexOf(":");
    const kind = i < 0 ? "" : value.slice(0, i);
    if ((kind === "file" || kind === "host") && REF_RE.test(value.slice(i + 1))) return;
  }
  throw new RangeError(
    `${label} must be 'class+multi-identity' or 'file:<ref>' / 'host:<ref>' with <ref> an id or ` +
      `hash token (never a path or host name), got ${show(value)}`,
  );
}

/** Write every entry whose value was given. Checks have already passed. */
export function writeGiven(span: Span, entries: ReadonlyArray<readonly [string, string | number | boolean | undefined | null]>): void {
  for (const [key, value] of entries) {
    if (value != null) span.setAttribute(key, value);
  }
}

/**
 * Stop Everywhere labels. Mirrors python/tests/test_stop_labels.py.
 */

import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { INVALID_SPAN_CONTEXT, trace } from "@opentelemetry/api";
import { expect, it } from "vitest";

import {
  keys,
  markStopCommand,
  markStopPep,
  markStopResidual,
  markStopResumed,
} from "../src/index.js";
import { finished, tracing, withSpan } from "./tracing.js";

const MANIFEST = fileURLToPath(new URL("../../spec/keys.json", import.meta.url));
const SECRET = "patient Jane Doe, SSN 123-45-6789";

it("test_stop_command_labels", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "stop_everywhere", (span) =>
    markStopCommand(span, {
      commandId: "stp_01",
      scope: "class",
      reversible: true,
      agentId: "agent-7",
      durationS: 4.25,
    }),
  );
  const a = finished(exporter).attributes;
  expect(a["trustabl.stop.command_id"]).toBe("stp_01");
  expect(a["trustabl.stop.scope"]).toBe("class");
  expect(a["trustabl.stop.reversible"]).toBe(true);
  expect(a["trustabl.stop.duration_s"]).toBe(4.25);
  expect(a["gen_ai.agent.id"]).toBe("agent-7");
  expect(a).not.toHaveProperty(["trustabl.pep"]);
});

it("test_stop_command_omits_what_was_not_given", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "stop_everywhere", (span) =>
    markStopCommand(span, { commandId: "stp_01", scope: "instance" }),
  );
  const a = finished(exporter).attributes;
  for (const k of ["trustabl.stop.reversible", "trustabl.stop.duration_s", "gen_ai.agent.id"]) {
    expect(a).not.toHaveProperty([k]);
  }
});

it("test_reversible_false_is_a_real_answer", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "stop_everywhere", (span) =>
    markStopCommand(span, { commandId: "stp_01", scope: "owner", reversible: false }),
  );
  expect(finished(exporter).attributes["trustabl.stop.reversible"]).toBe(false);
});

it("test_stop_pep_labels", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "stop_pep", (span) =>
    markStopPep(span, {
      commandId: "stp_01",
      pep: "hooks",
      status: "pending",
      reason: "offline",
      agentId: "agent-7",
      durationS: 0,
    }),
  );
  const a = finished(exporter).attributes;
  expect(a["trustabl.pep"]).toBe("hooks");
  expect(a["trustabl.stop.pep_status"]).toBe("pending");
  expect(a["trustabl.stop.pep_reason"]).toBe("offline");
  expect(a["trustabl.stop.duration_s"]).toBe(0);
});

it("test_acked_pep_has_no_reason", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "stop_pep", (span) => {
    expect(() =>
      markStopPep(span, { commandId: "stp_01", pep: "gateway", status: "acked", reason: "error" }),
    ).toThrow(RangeError);
  });
  expect(finished(exporter).attributes).not.toHaveProperty(["trustabl.stop.pep_reason"]);
});

it.each([
  [{ commandId: "" }],
  [{ commandId: null }],
  [{ pep: "firewall" }],
  [{ status: "stopped" }],
  [{ reason: "slow" }],
  [{ durationS: -1 }],
  [{ durationS: true }],
  [{ durationS: Number.NaN }],
  [{ durationS: "3" }],
  [{ agentId: "" }],
])("test_stop_pep_rejects_bad_input_and_writes_nothing %j", (kw) => {
  const { tracer, exporter } = tracing();
  const opts = { commandId: "stp_01", pep: "gateway", status: "failed", reason: "error", ...kw };
  withSpan(tracer, "stop_pep", (span) => {
    expect(() => markStopPep(span, opts as never)).toThrow(RangeError);
  });
  expect(finished(exporter).attributes).not.toHaveProperty(["trustabl.stop.command_id"]);
});

it.each([[{ scope: "fleet" }], [{ commandId: "" }], [{ reversible: "yes" }], [{ durationS: -0.1 }]])(
  "test_stop_command_rejects_bad_input %j",
  (kw) => {
    const { tracer } = tracing();
    withSpan(tracer, "stop_everywhere", (span) => {
      expect(() =>
        markStopCommand(span, { commandId: "stp_01", scope: "instance", ...kw } as never),
      ).toThrow(RangeError);
    });
  },
);

it("test_residual_and_resumed_flags", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "execute_tool", (span) =>
    markStopResidual(span, { commandId: "stp_01", agentId: "agent-7" }),
  );
  const a = finished(exporter).attributes;
  expect(a["trustabl.stop.residual_activity"]).toBe(true);
  expect(a["trustabl.stop.command_id"]).toBe("stp_01");
  exporter.reset();
  withSpan(tracer, "resume", (span) => markStopResumed(span, { commandId: "stp_01" }));
  expect(finished(exporter).attributes["trustabl.stop.resumed"]).toBe(true);
});

it("test_every_pep_status_and_scope_is_accepted", () => {
  const { tracer, exporter } = tracing();
  for (const scope of keys.STOP_SCOPES) {
    for (const status of keys.STOP_PEP_STATUSES) {
      withSpan(tracer, "s", (span) => {
        markStopCommand(span, { commandId: "c", scope: scope as never });
        markStopPep(span, { commandId: "c", pep: "openshell", status: status as never });
      });
    }
  }
  expect(exporter.getFinishedSpans()).toHaveLength(9);
});

it("test_no_op_on_a_non_recording_span_even_with_bad_input", () => {
  const span = trace.wrapSpanContext(INVALID_SPAN_CONTEXT);
  markStopCommand(span, { commandId: "", scope: "nope" as never });
  markStopPep(span, { commandId: "", pep: "nope" as never, status: "nope" as never, durationS: -1 });
  markStopResidual(span, { commandId: "" });
  markStopResumed(span, { commandId: "" });
  markStopPep(undefined, { commandId: "", pep: "nope" as never, status: "nope" as never });
});

it("test_ids_and_enums_only_no_content_and_bounded", () => {
  const { tracer, exporter } = tracing();
  withSpan(tracer, "stop_pep", (span) =>
    markStopPep(span, {
      commandId: "stp_01",
      pep: "okta",
      status: "failed",
      reason: "error",
      agentId: "agent-7",
      durationS: 1.5,
    }),
  );
  const a = finished(exporter).attributes;
  expect(JSON.stringify(a)).not.toContain(SECRET);
  for (const [k, v] of Object.entries(a)) {
    if (typeof v === "string") expect(v.length, `${k} is unbounded`).toBeLessThanOrEqual(64);
  }
});

it("test_stop_enums_match_the_manifest", () => {
  const e = JSON.parse(readFileSync(MANIFEST, "utf8")).enums;
  const sorted = (values: Iterable<string>) => [...values].sort();
  expect(sorted(keys.STOP_SCOPES)).toEqual(sorted(e.stop_scope));
  expect(sorted(keys.STOP_PEP_STATUSES)).toEqual(sorted(e.stop_pep_status));
  expect(sorted(keys.PEPS)).toEqual(sorted(e.pep));
  expect(sorted(keys.STOP_PEP_REASONS)).toEqual(sorted(e.stop_pep_reason));
});

it("test_collection_names_are_exact", () => {
  expect(keys.STOP_COMMAND_ID).toBe("trustabl.stop.command_id");
  expect(keys.STOP_SCOPE).toBe("trustabl.stop.scope");
  expect(keys.STOP_PEP_STATUS).toBe("trustabl.stop.pep_status");
  expect(keys.STOP_REVERSIBLE).toBe("trustabl.stop.reversible");
  expect(keys.PEP).toBe("trustabl.pep");
});

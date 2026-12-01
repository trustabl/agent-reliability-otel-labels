"""agent-reliability-otel-labels: process-metadata labels for OpenTelemetry agent spans.

This package never creates spans. It adds attributes to spans that some other
instrumentation library already created, so an agent must already be
instrumented for any of this to do anything.
"""

from agent_reliability_otel_labels import keys
from agent_reliability_otel_labels.fingerprint import canonical_fp, canonical_json, strip_volatile
from agent_reliability_otel_labels.authority import Binding, bind_authority
from agent_reliability_otel_labels.run import Run, mark_expected_tools, mark_handoff, mark_run_end
from agent_reliability_otel_labels.spans import mark_progress, mark_retrieval_span, mark_tool_span
from agent_reliability_otel_labels.containment import mark_containment
from agent_reliability_otel_labels.drift import mark_contract_drift
from agent_reliability_otel_labels.fleet import mark_fleet_watch
from agent_reliability_otel_labels.sandbox import mark_sandbox_assurance

__all__ = [
    "canonical_fp",
    "canonical_json",
    "strip_volatile",
    "mark_tool_span",
    "Binding",
    "bind_authority",
    "Run",
    "mark_run_end",
    "mark_handoff",
    "mark_expected_tools",
    "mark_retrieval_span",
    "mark_progress",
    "mark_containment",
    "mark_sandbox_assurance",
    "mark_contract_drift",
    "mark_fleet_watch",
    "keys",
]

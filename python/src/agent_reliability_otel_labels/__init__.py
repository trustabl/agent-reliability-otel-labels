"""agent-reliability-otel-labels: process-metadata labels for OpenTelemetry agent spans.

This package never creates spans. It adds attributes to spans that some other
instrumentation library already created, so an agent must already be
instrumented for any of this to do anything.
"""

from agent_reliability_otel_labels import keys
from agent_reliability_otel_labels.fingerprint import canonical_fp, canonical_json, strip_volatile
from agent_reliability_otel_labels.authority import Binding, bind_authority
from agent_reliability_otel_labels.evidence import (
    mark_attestation, mark_cot_evidence, mark_data_policy, mark_digital_twin,
    mark_template_binding,
)
from agent_reliability_otel_labels.run import Run, mark_expected_tools, mark_handoff, mark_run_end
from agent_reliability_otel_labels.spans import mark_progress, mark_retrieval_span, mark_tool_span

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
    "mark_cot_evidence",
    "mark_digital_twin",
    "mark_template_binding",
    "mark_data_policy",
    "mark_attestation",
    "keys",
]

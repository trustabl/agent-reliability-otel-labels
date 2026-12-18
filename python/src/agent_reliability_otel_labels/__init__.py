"""agent-reliability-otel-labels: process-metadata labels for OpenTelemetry agent spans.

This package never creates spans. It adds attributes to spans that some other
instrumentation library already created, so an agent must already be
instrumented for any of this to do anything.
"""

from agent_reliability_otel_labels import keys
from agent_reliability_otel_labels.fingerprint import canonical_fp, canonical_json, strip_volatile
from agent_reliability_otel_labels.authority import Binding, bind_authority
from agent_reliability_otel_labels.constraint import mark_constraint, mark_guardian_unreachable
from agent_reliability_otel_labels.estate import (
    mark_admission, mark_bound_estate, mark_collaboration, mark_edge, mark_identity, mark_intent,
)
from agent_reliability_otel_labels.evidence import (
    mark_attestation, mark_cot_evidence, mark_data_policy, mark_digital_twin,
    mark_template_binding,
)
from agent_reliability_otel_labels.governance import (
    mark_budget, mark_catalog_launch, mark_company_policy, mark_obligation, mark_spend,
)
from agent_reliability_otel_labels.reasoning import mark_reasoning
from agent_reliability_otel_labels.render import mark_render
from agent_reliability_otel_labels.run import Run, mark_expected_tools, mark_handoff, mark_run_end
from agent_reliability_otel_labels.spans import mark_progress, mark_retrieval_span, mark_tool_span
from agent_reliability_otel_labels.template_eval import mark_template_eval
from agent_reliability_otel_labels.containment import mark_containment
from agent_reliability_otel_labels.drift import mark_contract_drift
from agent_reliability_otel_labels.egress import mark_egress_tls
from agent_reliability_otel_labels.trace_context import mark_trace_context
from agent_reliability_otel_labels.agent_handoff import mark_agent_handoff
from agent_reliability_otel_labels.fleet import mark_fleet_watch
from agent_reliability_otel_labels.sandbox import mark_sandbox_assurance
from agent_reliability_otel_labels.stop import (
    mark_stop_command, mark_stop_pep, mark_stop_residual, mark_stop_resumed,
)

__all__ = [
    "canonical_fp",
    "canonical_json",
    "strip_volatile",
    "mark_tool_span",
    "mark_reasoning",
    "Binding",
    "bind_authority",
    "mark_constraint",
    "mark_guardian_unreachable",
    "Run",
    "mark_run_end",
    "mark_handoff",
    "mark_expected_tools",
    "mark_retrieval_span",
    "mark_progress",
    "mark_identity",
    "mark_admission",
    "mark_bound_estate",
    "mark_edge",
    "mark_collaboration",
    "mark_intent",
    "mark_cot_evidence",
    "mark_digital_twin",
    "mark_template_binding",
    "mark_data_policy",
    "mark_attestation",
    "mark_company_policy",
    "mark_budget",
    "mark_spend",
    "mark_catalog_launch",
    "mark_obligation",

    "mark_containment",
    "mark_sandbox_assurance",
    "mark_contract_drift",
    "mark_fleet_watch",
    "mark_stop_command",
    "mark_stop_pep",
    "mark_stop_residual",
    "mark_stop_resumed",
    "mark_render",
    "mark_template_eval",
    "mark_egress_tls",
    "mark_trace_context",
    "mark_agent_handoff",
    "keys",
]

"""Sandbox Policy Assurance labels: proof and prover results, ceiling hits, policy hashes.

Emitted by the control plane (CP) and the sandbox supervisor or enforcement point (PEP) on spans
they already create. Nothing here starts a span. The agent is identified by gen_ai.agent.id (the
`agent_id` argument). Enums, booleans, a version token and hashes only: no policy text, hosts or
paths. Names are from section 2.4 of the Complete Collection.

trustabl.sandbox.prover_counterexample is not emitted: its value is a host or path, which is
content. See spec/keys.json, "feature_labels_a", "skipped".

tip_hash is the compiled policy's Merkle-DAG tip; loaded_hash is the hash of what the PEP actually
loaded. A rule compares them, so both must be 64 lowercase hex characters or the call is rejected.
"""

from agent_reliability_otel_labels import keys
from agent_reliability_otel_labels._validate import (
    check_agent_id, check_bool, check_enum, check_sha256, check_version,
)
from agent_reliability_otel_labels.spans import _unusable

AGENT_ID = "gen_ai.agent.id"


def mark_sandbox_assurance(span, *, agent_id=None, proof_result=None, prover_result=None,
                           ceiling_hit=None, tightener_proposed=None, schema_version=None,
                           tip_hash=None, loaded_hash=None):
    """Label a span with a sandbox policy's assurance state.

    proof_result is "pass" or "fail"; prover_result is "unsat", "sat", "unknown" or "disabled".
    ceiling_hit and tightener_proposed are booleans. schema_version is a version token such as
    "openshell-1.2". tip_hash and loaded_hash are sha256 hex. Each is written only when given.
    """
    if _unusable(span):
        return
    if agent_id is not None:
        check_agent_id(agent_id)
    if proof_result is not None:
        check_enum("proof_result", proof_result, keys.PROOF_RESULTS)
    if prover_result is not None:
        check_enum("prover_result", prover_result, keys.PROVER_RESULTS)
    if ceiling_hit is not None:
        check_bool("ceiling_hit", ceiling_hit)
    if tightener_proposed is not None:
        check_bool("tightener_proposed", tightener_proposed)
    if schema_version is not None:
        check_version("schema_version", schema_version)
    if tip_hash is not None:
        check_sha256("tip_hash", tip_hash)
    if loaded_hash is not None:
        check_sha256("loaded_hash", loaded_hash)

    writes = (
        (AGENT_ID, agent_id),
        (keys.SANDBOX_PROOF_RESULT, proof_result),
        (keys.SANDBOX_PROVER_RESULT, prover_result),
        (keys.SANDBOX_CEILING_HIT, ceiling_hit),
        (keys.SANDBOX_TIGHTENER_PROPOSED, tightener_proposed),
        (keys.SANDBOX_SCHEMA_VERSION, schema_version),
        (keys.SANDBOX_TIP_HASH, tip_hash),
        (keys.SANDBOX_LOADED_HASH, loaded_hash),
    )
    for key, value in writes:
        if value is not None:
            span.set_attribute(key, value)

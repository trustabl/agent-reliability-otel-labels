"""Contract-Drift labels: the runtime diverged from its contract, and where it was seen.

Emitted by the control plane (CP) and enforcement points (PEP) on spans they already create.
Nothing here starts a span. The agent is identified by gen_ai.agent.id (the `agent_id` argument).
Booleans and an enum only. Names are from section 2.5 of the Complete Collection.

`pep` takes the six values of trustabl.pep in the collection's section 1 (openshell, strands_box,
mxc, hypershield, gateway, opa). trustabl.pep itself is defined by the Stop Everywhere labels.
"""

from agent_reliability_otel_labels import keys
from agent_reliability_otel_labels._validate import check_agent_id, check_bool, check_enum
from agent_reliability_otel_labels.spans import _unusable

AGENT_ID = "gen_ai.agent.id"


def mark_contract_drift(span, *, agent_id=None, detected=None, pep=None, goal=None,
                        ceiling_narrowed=None):
    """Label a span with contract-drift facts.

    detected: the runtime diverged from its contract. pep: where it was observed. goal: goal
    drift, which is a different thing from contract drift. ceiling_narrowed: an identity ceiling
    tightened the contract. Each is written only when given; False is a real answer.
    """
    if _unusable(span):
        return
    if agent_id is not None:
        check_agent_id(agent_id)
    if pep is not None:
        check_enum("pep", pep, keys.DRIFT_PEPS)
    for label, value in (("detected", detected), ("goal", goal),
                         ("ceiling_narrowed", ceiling_narrowed)):
        if value is not None:
            check_bool(label, value)

    writes = (
        (AGENT_ID, agent_id),
        (keys.DRIFT_DETECTED, detected),
        (keys.DRIFT_PEP, pep),
        (keys.DRIFT_GOAL, goal),
        (keys.DRIFT_CEILING_NARROWED, ceiling_narrowed),
    )
    for key, value in writes:
        if value is not None:
            span.set_attribute(key, value)

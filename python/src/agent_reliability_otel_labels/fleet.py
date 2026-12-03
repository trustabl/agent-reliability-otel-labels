"""Fleet Watch labels: a correlated incident, its root-cause key, and how far it reaches.

Emitted by the control plane (CP) on spans it already creates. Nothing here starts a span. The
agent is identified by gen_ai.agent.id (the `agent_id` argument). Ids, counts, booleans and one
enum-shaped key only. Names are from section 2.6 of the Complete Collection.

top_correlation is "file:<ref>", "host:<ref>" or "class+multi-identity". <ref> must be an id or a
hash of the file or host, never a path or a host name: those are content and are rejected.
"""

from agent_reliability_otel_labels import keys
from agent_reliability_otel_labels._validate import (
    check_agent_id, check_bool, check_correlation, check_count, check_token,
)
from agent_reliability_otel_labels.spans import _unusable

AGENT_ID = "gen_ai.agent.id"


def mark_fleet_watch(span, *, agent_id=None, incident_id=None, top_correlation=None,
                     correlation_rank=None, also_exposed=None, blacklist_active=None):
    """Label a span with Fleet Watch facts about one incident.

    incident_id: the correlated incident, such as "inc_01". top_correlation: the highest-ranked
    root-cause key. correlation_rank: its rank among several (1 is the top). also_exposed: how
    many other agents touched the same artifact (zero is written). blacklist_active: a temporary
    root-cause deny is in force. Each is written only when given.
    """
    if _unusable(span):
        return
    if agent_id is not None:
        check_agent_id(agent_id)
    if incident_id is not None:
        check_token("incident_id", incident_id)
    if top_correlation is not None:
        check_correlation("top_correlation", top_correlation)
    if correlation_rank is not None:
        check_count("correlation_rank", correlation_rank, 1)
    if also_exposed is not None:
        check_count("also_exposed", also_exposed, 0)
    if blacklist_active is not None:
        check_bool("blacklist_active", blacklist_active)

    writes = (
        (AGENT_ID, agent_id),
        (keys.FLEET_INCIDENT_ID, incident_id),
        (keys.FLEET_TOP_CORRELATION, top_correlation),
        (keys.FLEET_CORRELATION_RANK, correlation_rank),
        (keys.FLEET_ALSO_EXPOSED, also_exposed),
        (keys.FLEET_BLACKLIST_ACTIVE, blacklist_active),
    )
    for key, value in writes:
        if value is not None:
            span.set_attribute(key, value)

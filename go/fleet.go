package otellabels

// Fleet Watch labels: a correlated incident, its root-cause key, and how far it reaches.
//
// Emitted by the control plane (CP) on spans it already creates. Nothing here starts a span. The
// agent is identified by gen_ai.agent.id (the AgentID field). Ids, counts, booleans and one
// enum-shaped key only. Names are from section 2.6 of the Complete Collection.
//
// TopCorrelation is "file:<ref>", "host:<ref>" or "class+multi-identity". <ref> must be an id or
// a hash of the file or host, never a path or a host name: those are content and are rejected.

import (
	"errors"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// FleetWatch is a set of Fleet Watch facts about one incident. Each field is written only when
// given.
type FleetWatch struct {
	AgentID        string // gen_ai.agent.id
	IncidentID     string // the correlated incident, such as "inc_01"
	TopCorrelation string // the highest-ranked root-cause key
	// Pointers because zero is a real count and nil means omitted.
	CorrelationRank *int  // its rank among several correlations (1 is the top)
	AlsoExposed     *int  // how many other agents touched the same artifact
	BlacklistActive *bool // a temporary root-cause deny is in force
}

// MarkFleetWatch labels a span with Fleet Watch facts about one incident. An invalid field
// returns an error and writes nothing; a nil or non-recording span returns nil.
func MarkFleetWatch(span trace.Span, f FleetWatch) error {
	if unusable(span) {
		return nil
	}
	if err := errors.Join(
		checkLabelAgentID(f.AgentID),
		checkLabelToken("IncidentID", f.IncidentID),
		checkLabelCorrelation("TopCorrelation", f.TopCorrelation),
		checkLabelCount("CorrelationRank", f.CorrelationRank, 1),
		checkLabelCount("AlsoExposed", f.AlsoExposed, 0),
	); err != nil {
		return err
	}
	var attrs []attribute.KeyValue
	attrs = stringAttr(attrs, keyGenAIAgentID, f.AgentID)
	attrs = stringAttr(attrs, KeyFleetIncidentID, f.IncidentID)
	attrs = stringAttr(attrs, KeyFleetTopCorrelation, f.TopCorrelation)
	attrs = intAttr(attrs, KeyFleetCorrelationRank, f.CorrelationRank)
	attrs = intAttr(attrs, KeyFleetAlsoExposed, f.AlsoExposed)
	attrs = boolAttr(attrs, KeyFleetBlacklistActive, f.BlacklistActive)
	safely(func() { span.SetAttributes(attrs...) })
	return nil
}

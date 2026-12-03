package otellabels

// Contract-Drift labels: the runtime diverged from its contract, and where it was seen.
//
// Emitted by the control plane (CP) and enforcement points (PEP) on spans they already create.
// Nothing here starts a span. The agent is identified by gen_ai.agent.id (the AgentID field).
// Booleans and an enum only. Names are from section 2.5 of the Complete Collection.
//
// PEP takes the six values of trustabl.pep in the collection's section 1. trustabl.pep itself is
// defined by the Stop Everywhere labels.

import (
	"errors"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// ContractDrift is a set of contract-drift facts. Each field is written only when given.
type ContractDrift struct {
	AgentID string   // gen_ai.agent.id
	PEP     DriftPEP // where the drift was observed
	// The booleans are pointers because false is a real answer and nil means omitted.
	Detected        *bool // the runtime diverged from its contract
	Goal            *bool // goal drift, distinct from contract drift
	CeilingNarrowed *bool // an identity ceiling tightened the contract
}

// MarkContractDrift labels a span with contract-drift facts. An invalid field returns an error
// and writes nothing; a nil or non-recording span returns nil.
func MarkContractDrift(span trace.Span, d ContractDrift) error {
	if unusable(span) {
		return nil
	}
	if err := errors.Join(
		checkLabelAgentID(d.AgentID),
		checkLabelOptionalEnum("PEP", d.PEP, driftPeps),
	); err != nil {
		return err
	}
	var attrs []attribute.KeyValue
	attrs = stringAttr(attrs, keyGenAIAgentID, d.AgentID)
	attrs = boolAttr(attrs, KeyDriftDetected, d.Detected)
	attrs = stringAttr(attrs, KeyDriftPEP, string(d.PEP))
	attrs = boolAttr(attrs, KeyDriftGoal, d.Goal)
	attrs = boolAttr(attrs, KeyDriftCeilingNarrowed, d.CeilingNarrowed)
	safely(func() { span.SetAttributes(attrs...) })
	return nil
}

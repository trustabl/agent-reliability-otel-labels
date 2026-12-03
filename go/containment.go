package otellabels

// Graduated Containment labels: hook status, containment level, ceiling hits, goal blocked.
//
// Emitted by the endpoint hooks or local supervisor (Local) and the control plane (CP) on spans
// they already create. Nothing here starts a span. The agent is identified by gen_ai.agent.id
// (the AgentID field), not by a trustabl.* key. Booleans and enums only: no prompts, paths, tool
// arguments or policy text. Names are from section 2.1 of the Complete Collection.

import (
	"errors"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// Containment is the agent's containment state. Each field is written only when given.
type Containment struct {
	// AgentID is the agent (gen_ai.agent.id). "" means omitted.
	AgentID string
	// ContainmentLevel is written by the control plane. "" means omitted.
	ContainmentLevel ContainmentLevel
	// HookStatus is written by the endpoint. "" means omitted.
	HookStatus HookStatus
	// The booleans are pointers because false is a real answer and nil means omitted.
	PolicyCeilingHit *bool // the agent tried to exceed its ceiling
	UnsandboxedRun   *bool // the agent ran outside any sandbox
	BridgeAccess     *bool // the Level-3 local file bridge was used
	GoalBlocked      *bool // a constrained agent could not reach a goal it could when only discovered
}

// MarkContainment labels a span with the agent's containment state. An invalid field returns an
// error and writes nothing; a nil or non-recording span returns nil.
func MarkContainment(span trace.Span, c Containment) error {
	if unusable(span) {
		return nil
	}
	if err := errors.Join(
		checkLabelAgentID(c.AgentID),
		checkLabelOptionalEnum("ContainmentLevel", c.ContainmentLevel, containmentLevels),
		checkLabelOptionalEnum("HookStatus", c.HookStatus, hookStatuses),
	); err != nil {
		return err
	}
	var attrs []attribute.KeyValue
	attrs = stringAttr(attrs, keyGenAIAgentID, c.AgentID)
	attrs = stringAttr(attrs, KeyContainmentLevel, string(c.ContainmentLevel))
	attrs = stringAttr(attrs, KeyHookStatus, string(c.HookStatus))
	attrs = boolAttr(attrs, KeyPolicyCeilingHit, c.PolicyCeilingHit)
	attrs = boolAttr(attrs, KeyUnsandboxedRun, c.UnsandboxedRun)
	attrs = boolAttr(attrs, KeyBridgeAccess, c.BridgeAccess)
	attrs = boolAttr(attrs, KeyGoalBlocked, c.GoalBlocked)
	safely(func() { span.SetAttributes(attrs...) })
	return nil
}

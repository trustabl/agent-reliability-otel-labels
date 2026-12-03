package otellabels

// Stop Everywhere labels: a stop command, each PEP's result, residual
// activity, resume.
//
// Emitted by the Console, endpoint agent, hooks or launcher on spans they
// already create. Nothing here starts a span. The stopped agent is identified
// by gen_ai.agent.id (the AgentID field), not by a trustabl.* key. Ids and
// enums only: no tool arguments, prompts, policy text or error messages.
//
// trustabl.stop.command_id, .scope, .pep_status, .reversible and trustabl.pep
// come from the Complete Collection (section 2.7). trustabl.stop.pep_reason,
// .duration_s, .residual_activity and .resumed are PROPOSED and not yet in the
// attribute spec; see spec/keys.json, "stop_everywhere".

import (
	"errors"
	"fmt"
	"math"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

const keyAgentID = "gen_ai.agent.id"

func checkID(label, value string) error {
	if value == "" {
		return fmt.Errorf("otellabels: %s must be a non-empty string", label)
	}
	return nil
}

func checkDuration(d *float64) error {
	if d != nil && (math.IsNaN(*d) || math.IsInf(*d, 0) || *d < 0) {
		return fmt.Errorf("otellabels: DurationS must be a finite number of seconds >= 0, got %v", *d)
	}
	return nil
}

// StopCommand is one stop command to label.
type StopCommand struct {
	CommandID string
	Scope     StopScope
	// Reversible nil means omitted; it is a pointer because false is a real answer.
	Reversible *bool
	// AgentID is the stopped agent (gen_ai.agent.id). "" means omitted.
	AgentID string
	// DurationS is PROPOSED: the overall time to stop, in seconds. nil means
	// omitted; it is a pointer because zero is a real observation.
	DurationS *float64
}

// MarkStopCommand labels the span for one stop command. An invalid field
// returns an error and writes nothing; a nil or non-recording span returns nil.
func MarkStopCommand(span trace.Span, c StopCommand) error {
	if unusable(span) {
		return nil
	}
	if err := errors.Join(
		checkID("CommandID", c.CommandID),
		checkEnum("Scope", c.Scope, stopScopes),
		checkDuration(c.DurationS),
	); err != nil {
		return err
	}
	attrs := []attribute.KeyValue{
		attribute.String(KeyStopCommandID, c.CommandID),
		attribute.String(KeyStopScope, string(c.Scope)),
	}
	if c.Reversible != nil {
		attrs = append(attrs, attribute.Bool(KeyStopReversible, *c.Reversible))
	}
	if c.DurationS != nil {
		attrs = append(attrs, attribute.Float64(KeyStopDurationS, *c.DurationS))
	}
	if c.AgentID != "" {
		attrs = append(attrs, attribute.String(keyAgentID, c.AgentID))
	}
	safely(func() { span.SetAttributes(attrs...) })
	return nil
}

// StopPepResult is one enforcement point's result for a stop command.
type StopPepResult struct {
	CommandID string
	PEP       PEP
	Status    StopPepStatus
	// AgentID is the stopped agent (gen_ai.agent.id). "" means omitted.
	AgentID string
	// Reason is PROPOSED: why the PEP is pending or failed. "" means omitted.
	// It is refused with StopAcked, where there is nothing to explain.
	Reason StopPepReason
	// DurationS is PROPOSED: this PEP's time to stop, in seconds. nil means
	// omitted; it is a pointer because zero is a real observation.
	DurationS *float64
}

// MarkStopPEP labels one enforcement point's result for a stop command. Emit a
// new span or event when a pending PEP later acks; a rule reads the latest
// status per command and PEP. An invalid field returns an error and writes
// nothing; a nil or non-recording span returns nil.
func MarkStopPEP(span trace.Span, r StopPepResult) error {
	if unusable(span) {
		return nil
	}
	errs := []error{
		checkID("CommandID", r.CommandID),
		checkEnum("PEP", r.PEP, peps),
		checkEnum("Status", r.Status, stopPepStatuses),
		checkDuration(r.DurationS),
	}
	if r.Reason != "" {
		errs = append(errs, checkEnum("Reason", r.Reason, stopPepReasons))
		if r.Status == StopAcked {
			errs = append(errs, errors.New("otellabels: Reason is for a pending or failed PEP, not an acked one"))
		}
	}
	if err := errors.Join(errs...); err != nil {
		return err
	}
	attrs := []attribute.KeyValue{
		attribute.String(KeyStopCommandID, r.CommandID),
		attribute.String(KeyPep, string(r.PEP)),
		attribute.String(KeyStopPepStatus, string(r.Status)),
	}
	if r.Reason != "" {
		attrs = append(attrs, attribute.String(KeyStopPepReason, string(r.Reason)))
	}
	if r.DurationS != nil {
		attrs = append(attrs, attribute.Float64(KeyStopDurationS, *r.DurationS))
	}
	if r.AgentID != "" {
		attrs = append(attrs, attribute.String(keyAgentID, r.AgentID))
	}
	safely(func() { span.SetAttributes(attrs...) })
	return nil
}

func markStopFlag(span trace.Span, key, commandID, agentID string) error {
	if unusable(span) {
		return nil
	}
	if err := checkID("commandID", commandID); err != nil {
		return err
	}
	attrs := []attribute.KeyValue{
		attribute.String(KeyStopCommandID, commandID),
		attribute.Bool(key, true),
	}
	if agentID != "" {
		attrs = append(attrs, attribute.String(keyAgentID, agentID))
	}
	safely(func() { span.SetAttributes(attrs...) })
	return nil
}

// MarkStopResidual is PROPOSED. It flags a span as activity by an agent after
// its stop was confirmed. agentID "" means omitted.
func MarkStopResidual(span trace.Span, commandID, agentID string) error {
	return markStopFlag(span, KeyStopResidualActivity, commandID, agentID)
}

// MarkStopResumed is PROPOSED. It flags the span that resumes (reverses) a
// stop command. agentID "" means omitted.
func MarkStopResumed(span trace.Span, commandID, agentID string) error {
	return markStopFlag(span, KeyStopResumed, commandID, agentID)
}

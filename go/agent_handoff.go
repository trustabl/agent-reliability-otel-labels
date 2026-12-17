package otellabels

// Agent handoff, on the receiving agent's span. Records in what form an agent
// took in context handed over by another agent, and whether that context was
// checked on the receiving side before the receiver generated from it.
// Written by the receiving host on the receiving agent's span (its
// invoke_agent span, else the model call that consumed the handed-over
// context) when it takes the context in, never on the sender's span.
//
// Observe, don't infer: label what the host observed it took in (with AVP, the
// negotiated SessionInfo), never the call's arguments or settings; a host that
// cannot observe it does not call.
//
// A text handoff writes the medium only and rejects a mapper and target
// guard; any other medium requires both. Repeat calls on one span keep the
// riskiest: a text call after a non-text one writes nothing, differing
// non-text media become other, the mapper keeps unpinned > pinned > none, and
// a none target guard sticks. On a span whose attributes cannot be read, a
// text call writes nothing.
//
// Enums only: no cache bytes, state, model hash, map id or mapper identifier.

import (
	"fmt"
	"slices"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// mapperRisk orders the mappers, riskiest wins: a translation nobody checked
// over a checked one over none.
var mapperRisk = map[AgentHandoffMapper]int{MapperNone: 0, MapperPinned: 1, MapperUnpinned: 2}

// AgentHandoff is the form in which one handoff's context was taken in, as
// the receiving host observed it. An empty field is not given.
type AgentHandoff struct {
	// Medium is the form the handed-over context arrived in.
	Medium AgentHandoffMedium
	// Mapper, off text only: MapperNone (no translation: the same model on
	// both sides), MapperPinned (the host checked, before use, that the
	// translation was the one fixed ahead of time) or MapperUnpinned.
	Mapper AgentHandoffMapper
	// TargetGuard, off text only: TargetGuardApplied (a check ran on the
	// received state itself before the receiver generated from it) or
	// TargetGuardNone.
	TargetGuard AgentHandoffTargetGuard
}

// knownHandoff returns the recorded value when it is one of its strings.
func knownHandoff[T ~string](span trace.Span, key string, allowed []T) (T, bool) {
	v, found, _ := existing(span, attribute.Key(key))
	if found && v.Type() == attribute.STRING && slices.Contains(allowed, T(v.AsString())) {
		return T(v.AsString()), true
	}
	return "", false
}

// MarkAgentHandoff records how the receiving agent took in handed-over
// context.
//
// Call it on the span of the agent that received the work (its invoke_agent
// span, else the model call that consumed the context), when it takes the
// context in. Label what you observed you took in, never what you asked for:
// with AVP, read the negotiated SessionInfo after the handshake, not
// cross_model=. If you cannot observe it, do not call this.
//
// A MediumText handoff writes the medium only, and passing a Mapper or
// TargetGuard with it returns an error. Any other medium needs both. An
// invalid value returns an error and writes nothing.
//
// Repeat calls on one span keep the riskiest: a text call after a non-text
// one writes nothing, a non-text call after text writes its three values, two
// non-text calls keep a medium they agree on and turn differing media into
// MediumOther, the mapper keeps unpinned over pinned over none, and a none
// target guard sticks. A recorded value that is not one of its strings counts
// as absent. A span whose attributes cannot be read has nothing to merge
// with: each non-text call is written as given, and a text call writes
// nothing, since it might hide an earlier non-text one it cannot see.
func MarkAgentHandoff(span trace.Span, h AgentHandoff) error {
	if unusable(span) {
		return nil
	}
	if err := checkEnum("agent handoff medium", h.Medium, agentHandoffMediums); err != nil {
		return err
	}
	if h.Mapper != "" {
		if err := checkEnum("agent handoff mapper", h.Mapper, agentHandoffMappers); err != nil {
			return err
		}
	}
	if h.TargetGuard != "" {
		if err := checkEnum("agent handoff target_guard", h.TargetGuard, agentHandoffTargetGuards); err != nil {
			return err
		}
	}
	if h.Medium == MediumText {
		if h.Mapper != "" || h.TargetGuard != "" {
			return fmt.Errorf("otellabels: agent handoff medium %q takes no mapper or target_guard", h.Medium)
		}
	} else if h.Mapper == "" || h.TargetGuard == "" {
		return fmt.Errorf("otellabels: agent handoff medium %q needs both mapper and target_guard", h.Medium)
	}

	// Nothing to merge with on an unreadable span: a non-text call is written
	// as given.
	var earlier AgentHandoffMedium
	_, _, readable := existing(span, KeyAgentHandoffMedium)
	if readable {
		earlier, _ = knownHandoff(span, KeyAgentHandoffMedium, agentHandoffMediums)
	}
	if h.Medium == MediumText {
		// A text call never lowers a recorded medium, even one it cannot see.
		if earlier == "" && readable {
			safely(func() { span.SetAttributes(attribute.String(KeyAgentHandoffMedium, string(MediumText))) })
		}
		return nil
	}
	if earlier != "" && earlier != MediumText {
		if earlier != h.Medium {
			h.Medium = MediumOther
		}
		if recorded, ok := knownHandoff(span, KeyAgentHandoffMapper, agentHandoffMappers); ok && mapperRisk[recorded] > mapperRisk[h.Mapper] {
			h.Mapper = recorded
		}
		if recorded, ok := knownHandoff(span, KeyAgentHandoffTargetGuard, agentHandoffTargetGuards); ok && recorded == TargetGuardNone {
			h.TargetGuard = TargetGuardNone
		}
	}
	safely(func() {
		span.SetAttributes(
			attribute.String(KeyAgentHandoffMedium, string(h.Medium)),
			attribute.String(KeyAgentHandoffMapper, string(h.Mapper)),
			attribute.String(KeyAgentHandoffTargetGuard, string(h.TargetGuard)),
		)
	})
	return nil
}

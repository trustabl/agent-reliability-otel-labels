package otellabels

// Sandbox Policy Assurance labels: proof and prover results, ceiling hits, policy hashes.
//
// Emitted by the control plane (CP) and the sandbox supervisor or enforcement point (PEP) on
// spans they already create. Nothing here starts a span. The agent is identified by
// gen_ai.agent.id (the AgentID field). Enums, booleans, a version token and hashes only: no
// policy text, hosts or paths. Names are from section 2.4 of the Complete Collection.
//
// trustabl.sandbox.prover_counterexample is not emitted: its value is a host or path, which is
// content. See spec/keys.json, "feature_labels_a", "skipped".
//
// TipHash is the compiled policy's Merkle-DAG tip; LoadedHash is the hash of what the PEP
// actually loaded. A rule compares them, so both must be 64 lowercase hex characters.

import (
	"errors"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// SandboxAssurance is a sandbox policy's assurance state. Each field is written only when given.
type SandboxAssurance struct {
	AgentID      string       // gen_ai.agent.id
	ProofResult  ProofResult  // pass or fail
	ProverResult ProverResult // unsat, sat, unknown or disabled
	// The booleans are pointers because false is a real answer and nil means omitted.
	CeilingHit        *bool  // an identity or contract ceiling blocked something
	TightenerProposed *bool  // a narrower policy was offered
	SchemaVersion     string // a version token such as "openshell-1.2"
	TipHash           string // sha256 hex of the compiled policy's tip
	LoadedHash        string // sha256 hex of the policy actually loaded
}

// MarkSandboxAssurance labels a span with a sandbox policy's assurance state. An invalid field
// returns an error and writes nothing; a nil or non-recording span returns nil.
func MarkSandboxAssurance(span trace.Span, s SandboxAssurance) error {
	if unusable(span) {
		return nil
	}
	if err := errors.Join(
		checkLabelAgentID(s.AgentID),
		checkLabelOptionalEnum("ProofResult", s.ProofResult, proofResults),
		checkLabelOptionalEnum("ProverResult", s.ProverResult, proverResults),
		checkLabelVersion("SchemaVersion", s.SchemaVersion),
		checkLabelSHA256("TipHash", s.TipHash),
		checkLabelSHA256("LoadedHash", s.LoadedHash),
	); err != nil {
		return err
	}
	var attrs []attribute.KeyValue
	attrs = stringAttr(attrs, keyGenAIAgentID, s.AgentID)
	attrs = stringAttr(attrs, KeySandboxProofResult, string(s.ProofResult))
	attrs = stringAttr(attrs, KeySandboxProverResult, string(s.ProverResult))
	attrs = boolAttr(attrs, KeySandboxCeilingHit, s.CeilingHit)
	attrs = boolAttr(attrs, KeySandboxTightenerProposed, s.TightenerProposed)
	attrs = stringAttr(attrs, KeySandboxSchemaVersion, s.SchemaVersion)
	attrs = stringAttr(attrs, KeySandboxTipHash, s.TipHash)
	attrs = stringAttr(attrs, KeySandboxLoadedHash, s.LoadedHash)
	safely(func() { span.SetAttributes(attrs...) })
	return nil
}

# agent-reliability-otel-labels

Process-metadata labels for OpenTelemetry agent spans.

This library adds about 140 attributes and one event type to spans that your
agent **already emits**. It answers questions a trace cannot otherwise answer:
was this the same call as before, was this a retry, does this tool destroy
something, and which signed policies were actually in force.

Apache-2.0. No API key, no account, no Trustabl service. If the Trustabl binary
is absent, this still works — that is a design requirement, not a side effect.

## The one prerequisite

**Your agent must already be instrumented.** This library decorates spans; it
never creates them. LangChain's instrumentation, OpenLIT, Traceloop,
OpenInference or a framework's native `gen_ai` support all qualify.

An agent emitting no telemetry gets nothing from this, and the honest fix there
is to add an instrumentation library, not this one.

## Don't want to call the helpers yourself?

`instrumentation/python/` ([README](instrumentation/python/README.md)) is a runtime
instrumentor for the OpenAI Agents SDK that writes these labels for you. Not yet published.

## Install

```bash
pip install agent-reliability-otel-labels                     # Python 3.9+
npm install @trustabl/agent-reliability-otel-labels           # Node 18+, ESM and CJS
go get github.com/trustabl/agent-reliability-otel-labels/go   # Go 1.25+
```

## Use

```python
from agent_reliability_otel_labels import (
    Binding, Run, bind_authority, canonical_fp, mark_run_end, mark_tool_span,
)


def run_agent(args):
    run = Run()      # one per run: never share a Run between runs
    attempts = {}    # calls so far in this run, per arguments fingerprint

    with tracer.start_as_current_span("invoke_agent") as root:
        run.mark_start(root)
        bind_authority(root, bindings=[
            Binding(id="openshell-seccomp-v3", type="sandbox", sha256=...,
                    version="3.1.0", required=True, source="entrypoint"),
            Binding(id="acs-content-v8", type="content_safety", sha256=...,
                    version="8.0.2", required=True, source="entrypoint"),
        ])
        try:
            with tracer.start_as_current_span("execute_tool") as span:
                key = canonical_fp(args)
                attempts[key] = attempts.get(key, 0) + 1
                step = run.next_step()
                result = None
                try:
                    result = search_flights(args)
                finally:
                    # In finally, so a call that raises is labelled too.
                    mark_tool_span(span, args=args, result=result,
                                   attempt=attempts[key], side_effect="read",
                                   step_index=step, run_id=run.run_id)

            # Call before the root span ends; an ended span drops the write.
            mark_run_end(root, exit_reason="final_answer")
        except Exception:
            mark_run_end(root, exit_reason="error")
            raise
```

`python/examples/agent.py` runs this end to end and prints what an exporter
receives. `typescript/examples/vercel-ai/` and `go/examples/adk/` do the same
against real agent frameworks and check where every label landed.

```typescript
import { Run, bindAuthority, canonicalFp, markRunEnd, markToolSpan } from "@trustabl/agent-reliability-otel-labels";

async function runAgent(args: Record<string, unknown>) {
  const run = new Run();                      // one per run: never share a Run between runs
  const attempts = new Map<string, number>(); // calls so far in this run, per arguments fingerprint

  await tracer.startActiveSpan("invoke_agent", async (root) => {
    run.markStart(root);
    bindAuthority(root, [
      { id: "openshell-seccomp-v3", type: "sandbox", sha256: "...",
        version: "3.1.0", required: true, source: "entrypoint" },
      { id: "acs-content-v8", type: "content_safety", sha256: "...",
        version: "8.0.2", required: true, source: "entrypoint" },
    ]);
    try {
      await tracer.startActiveSpan("execute_tool", async (span) => {
        const key = canonicalFp(args);
        const attempt = (attempts.get(key) ?? 0) + 1;
        attempts.set(key, attempt);
        const stepIndex = run.nextStep();
        let result: unknown;
        try {
          result = await searchFlights(args);
        } finally {
          // In finally, so a call that throws is labelled too.
          markToolSpan(span, {
            args, result, attempt, sideEffect: "read",
            stepIndex, runId: run.runId,
          });
          span.end();
        }
      });

      // Call before the root span ends; an ended span drops the write.
      markRunEnd(root, "final_answer");
    } catch (err) {
      markRunEnd(root, "error");
      throw err;
    } finally {
      root.end();
    }
  });
}
```

In Go, structs are refused rather than converted silently: marshal them and
pass `json.RawMessage`. `go/example_test.go` compiles this block.

```go
run := otellabels.NewRun("")

ctx, root := tracer.Start(ctx, "invoke_agent")
run.MarkStart(root)
_ = otellabels.BindAuthority(root, []otellabels.Binding{
	{ID: "openshell-seccomp-v3", Type: otellabels.Sandbox, SHA256: "...",
		Version: "3.1.0", Required: true, Source: otellabels.Entrypoint},
})

_, span := tracer.Start(ctx, "execute_tool")
result := searchFlights(args)
raw, _ := json.Marshal(args) // structs are refused: pass JSON text
step := run.NextStep()
_ = otellabels.MarkToolSpan(span, otellabels.ToolCall{
	Args: json.RawMessage(raw), Result: result, Attempt: 1,
	SideEffect: otellabels.Read, StepIndex: &step, RunID: run.RunID(),
})
span.End()

// Call before the root span ends; an ended span drops the write.
_ = otellabels.MarkRunEnd(root, otellabels.FinalAnswer)
root.End()
```

### Identity, Admitter, Bound Estate, Collaboration, Intent (batch D)

Labels for five control-plane features, emitted by the control plane or a PEP on spans it already
creates. Names and enum values are those of sections 2.2, 2.8, 2.10, 2.18 and 2.19 of the Trustabl
OTEL Labels and Rules Complete Collection (29 Nov 2026), with four renames and one omission:

- the collaboration contract id is `trustabl.collab.contract_id` (the collection's
  `trustabl.contract_id` is the deployment's compiled contract, a resource attribute);
- the deciding rule is `trustabl.intent.rule_id` (the collection's `trustabl.rule.id`; the spec's
  `trustabl.constraint.id` is the compiler's, a different thing);
- the delegation parent is `trustabl.collab.parent_contract_id` (the collection's
  `trustabl.parent_contract_id`) and the rule provenance is `trustabl.intent.rule_source` (the
  collection's `trustabl.rule.source`), so they sit with the two ids above;
- the contract hash is not written at all: `trustabl.contract_hash` is set by the deployment.

`trustabl.bind.method`, `trustabl.verdict`, `trustabl.agent.id` and the other keys the spec lists
under `not_emitted_here` are never written. The agent is `gen_ai.agent.id`. Timestamps are integer
Unix epoch seconds; flags accept only `true`. Ids, hashes, enums, counts and booleans only. A label
you do not pass is not written; zero and `false` are real answers where the label allows them.

```python
mark_identity(span, binding_kind="okta_user", debt_code="IDENTITY_STALE", agent_id="agent-7")
mark_admission(span, verdict="deny", expansion_reason="joint_capability_crm_to_email")
mark_bound_estate(span, bind_id="bnd_01", cert_status="no", budget_band="warn80")
mark_edge(span, edge_type="refused", expansion_reason="joint_capability_crm_to_email")
mark_collaboration(span, collab_contract_id="cc_01", message_type="WorkPacket", subagent=True)
mark_intent(span, rule_id="r-017", rule_source="observed", task_profile="repo-work@2")
```

```typescript
markIdentity(span, { bindingKind: "okta_user", debtCode: "IDENTITY_STALE", agentId: "agent-7" });
markAdmission(span, { verdict: "deny", expansionReason: "joint_capability_crm_to_email" });
markBoundEstate(span, { bindId: "bnd_01", certStatus: "no", budgetBand: "warn80" });
markEdge(span, { edgeType: "refused", expansionReason: "joint_capability_crm_to_email" });
markCollaboration(span, { collabContractId: "cc_01", messageType: "WorkPacket", subagent: true });
markIntent(span, { ruleId: "r-017", ruleSource: "observed", taskProfile: "repo-work@2" });
```

```go
epoch, n := int64(1764374400), int64(0)
_ = otellabels.MarkIdentity(span, otellabels.Identity{BindingKind: otellabels.BindingKindOktaUser,
	DebtCode: otellabels.DebtIdentityStale, SnapshotMintedAt: &epoch})
_ = otellabels.MarkAdmission(span, otellabels.Admission{Verdict: otellabels.AdmitDeny,
	ExpansionReason: "joint_capability_crm_to_email", ObligationsPending: &n})
_ = otellabels.MarkBoundEstate(span, otellabels.BoundEstate{BindID: "bnd_01", CertStatus: otellabels.CertNo})
_ = otellabels.MarkEdge(span, otellabels.Edge{Type: otellabels.EdgeRefused})
_ = otellabels.MarkCollaboration(span, otellabels.Collaboration{CollabContractID: "cc_01", Subagent: true})
_ = otellabels.MarkIntent(span, otellabels.Intent{RuleID: "r-017", RuleSource: otellabels.SourceObserved})
```

## Label a model call's reasoning

If your model reasons, label the span of the model call with the same care:

```python
with tracer.start_as_current_span("chat") as span:
    response = call_model(prompt)
    # Only the fingerprint leaves the process. Pass the reasoning, not the answer.
    mark_reasoning(span, text=response.thinking, mode="latent",
                   reasoning_tokens=response.usage.reasoning_tokens)
```

```typescript
markReasoning(span, { text: response.thinking, mode: "latent", reasoningTokens: response.usage.reasoningTokens });
```

```go
_ = otellabels.MarkReasoning(span, otellabels.Reasoning{
	Text: thinking, Mode: otellabels.ModeLatent, ReasoningTokens: &tokens,
})
```

Every argument is optional. A model that hides its reasoning still reports
tokens, so pass what you have: tokens with no text says the model reasoned and
showed nothing. A call that says nothing either way writes nothing, because an
omitted `trustabl.cot.present` means "unknown" and false would be a false claim.

Pass the text your provider returns, and declare the mode for what that text is.
Some providers return a summary and never the raw chain of thought: the fingerprint
then proves which summary the span saw and no more, and `explicit_cot`, which says
the text is the reasoning itself, would overclaim. `latent` is the honest mode there.

These labels say that a model reasoned and which text it produced. They do not
say the reasoning was faithful: `present` means reasoning occurred, not that it
caused the answer.

## Label a Guard decision

If you ask Trustabl Guard's OWASP ACS Guardian before each tool call, its answer
carries a `trustabl_constraint` object. Copy it onto the tool call's span:

```python
with tracer.start_as_current_span("execute_tool") as span:
    answer = guardian.check(tool_call)
    mark_constraint(span, answer.get("trustabl_constraint"))
```

```typescript
markConstraint(span, answer.trustabl_constraint);
```

```go
otellabels.MarkConstraint(span, answer.TrustablConstraint)
```

Pass the object as you received it. Only the four keys below are copied, and
only with a value the spec defines; anything else is dropped without an error,
because the answer comes from another process. Nothing is written without a
valid decision, and the first decision on a span stands. Never fill in a missing
`trustabl.constraint.kind` yourself: missing means no check examined the call,
and the runtime rules read exactly that.

`trustabl.constraint.data_class` may arrive as one class or a list; it is written
as a sorted list of the classes the spec defines, each once.

If the Guardian could not be reached and you refused the call (OWASP ACS
`on_decision_failure: deny`), say so, so the rules count an outage apart from a
policy denial:

```python
mark_guardian_unreachable(span)          # Python
```
```typescript
markGuardianUnreachable(span);           // TypeScript
```
```go
otellabels.MarkGuardianUnreachable(span) // Go
```

It writes `trustabl.constraint.decision` `deny`, the reason code
`GUARDIAN_UNREACHABLE` and OpenTelemetry's `error.type` `guardian_unreachable`
(only when the span has no `error.type` yet). It does not write the cause: a
timeout or connection message can name a host. `GUARDIAN_UNREACHABLE` is the
one value the host writes itself: there was no answer to carry it.

The decision, kind and reason were added in attribute spec 1.6, the data class
and `GUARDIAN_UNREACHABLE` in 1.7. They match what the runtime rules
`constraint_hit`, `denied_then_answered` and `irreversible_unguarded` read.

## Label how a reply was shown

Each time the host displays model, agent or tool output to a person, record how
it did it as one `trustabl.render` event on the span current at the time (its
chat-turn span, say):

```python
mark_render(span, surface="chat_final", origin="model_output", mode="text")
```

```typescript
markRender(span, { surface: "chat_final", origin: "model_output", mode: "text" });
```

```go
_ = otellabels.MarkRender(span, otellabels.Render{
	Surface: otellabels.RenderChatFinal, Origin: otellabels.OriginModelOutput, Mode: otellabels.RenderText})
```

Call it each time the output is displayed: a reply shown while streaming and
again when final is two calls, because the two displays can differ. A stream is
one display, not one per chunk. Add `link_scheme` when the display can hold a
clickable link (`allowlisted` after a scheme check, `unchecked` without one,
`none` when links are shown inert) and `renderer_privilege` when you know it;
both are left out otherwise. It never records the text or the link itself. An
unknown value raises (Go: returns an error) and writes nothing.

The event and its five labels are attribute spec 1.8's addition (profile 1.4.0).
The runtime rules `agent_output_raw_html` and `agent_link_unchecked_scheme`
read them.

## Label a template evaluation

When a template engine (Jinja and the like) evaluates a field, record where the
template text came from, how many passes the field has had and whether the
template context could reach secrets, on the span of the task or tool that
rendered it:

```python
mark_template_eval(span, input_origin="operator", render_passes=1,
                   renderer="task_runner", context_secrets=True)
```

```typescript
markTemplateEval(span, { inputOrigin: "operator", renderPasses: 1, renderer: "task_runner", contextSecrets: true });
```

```go
_ = otellabels.MarkTemplateEval(span, otellabels.TemplateEval{
	InputOrigin: otellabels.TemplateEvalOperator, RenderPasses: 1,
	Renderer: otellabels.TemplateEvalTaskRunner, ContextSecrets: true})
```

`input_origin` is where the template text itself came from, not the values it
inserts: `{{ dag_run.conf.x }}` in a template the author wrote is `operator`.
Text another component built at run time (a decorator rendering the prompt a
function returned) is `mixed` unless you know it is a constant. `render_passes`
is the field's total passes, counting passes made by other components: a
component that renders an already-rendered field writes the earlier count + 1.
Call it once per field; calls on one span merge, so a dangerous earlier field is
never overwritten: differing origins become `mixed`, passes keep the highest,
`context_secrets` true sticks, and the renderer comes from the call that ran
the most passes (the earlier call on a tie). A span whose attributes cannot be
read (a wrapper, not an SDK span) has nothing to merge with, so each call is
written as given. It never records the template or its values. An unknown value
raises (Go: returns an error) and writes nothing.

The four labels are attribute spec 1.8's addition (profile 1.4.0). They are
`trustabl.template_eval.*`, not `trustabl.template.*`: `trustabl.template.id`
already names the Parameterized Template an agent was bound from. The runtime
rules `template_eval_second_pass` and `template_eval_untrusted_template` (shadow)
read them.

## Label a client's TLS posture

On the client span of a model-provider or tool request, record whether the
connection's certificate was checked and whether a retry dropped the check:

```python
mark_egress_tls(span, verify="full")
```

```typescript
markEgressTls(span, { verify: "full" });
```

```go
_ = otellabels.MarkEgressTLS(span, otellabels.EgressTLS{Verify: otellabels.TLSFull})
```

Map the client's setting to `verify`:

| Client setting | `tls_verify` |
|---|---|
| Python `ssl.SSLContext` with `verify_mode == CERT_REQUIRED` and `check_hostname` (default context, `requests` / `httpx` `verify=True`) | `full` |
| Same with `cafile` / `verify="/path/ca.pem"`, Node `ca:`, Go `tls.Config{RootCAs: ...}` | `custom_ca` |
| `verify=False`, `CERT_NONE`, `CERT_REQUIRED` with `check_hostname=False` (the hostname isn't checked), `ssl._create_unverified_context()`, Node `rejectUnauthorized: false` or `NODE_TLS_REJECT_UNAUTHORIZED=0`, Go `InsecureSkipVerify: true` | `off` |
| `http://` URL | `not_tls` |

`downgrade` defaults to `none`, and a missing one (Python `None`, TypeScript
`null` / `undefined`, Go `""`) means `none` too. Repeat calls on one span keep
the weakest posture (`full` > `custom_ca` > `off` > `not_tls`). If the span's
posture so far is verified (`full`/`custom_ca`) and this call is `off`, the
helper sets `tls_downgrade` to `retry_unverified` itself: the same request
retried with verification switched off, as nanobot did (GHSA-mxwj-93g9-cc5r).
The span keeps no call history, only the weakest posture so far, so once an
unverified posture is recorded a later `off` is not a new downgrade: `full` →
`not_tls` → `off` ends `not_tls` / `none`. A later
`not_tls` is not detected, because switching to plain HTTP means a different
URL (a router falling back to a local model server, say); pass
`downgrade="retry_unverified"` yourself if it is a retry, or if the unverified
retry is a separate span. `retry_unverified` never goes back to `none` on one
span. A verified `verify` with `retry_unverified` is a contradiction and is
rejected. A span whose attributes cannot be read (a wrapper, not an SDK span)
has nothing to merge with, so each call is written as given. It never records
the host, URL or certificate. An unknown value raises (Go: returns an error)
and writes nothing.

The two labels are attribute spec 1.8's addition (profile 1.4.0). The runtime
rules `egress_tls_retry_unverified` and `egress_tls_unverified` (shadow) read
them.

## Label trace context at a hop

On the caller's client span for a call to an MCP server, integration platform
or gateway (the MCP `tools/call` client span, else the `execute_tool` span that
wraps the call), record which kind of hop the call went to and where the
request carried trace context:

```python
mark_trace_context(span, hop="mcp_server", carrier="mcp_meta")
```

```typescript
markTraceContext(span, { hop: "mcp_server", carrier: "mcp_meta" });
```

```go
_ = otellabels.MarkTraceContext(span, otellabels.TraceContextSent{Hop: otellabels.HopMCPServer, Carrier: otellabels.CarrierMCPMeta})
```

| What the request carried, as sent | `carrier` |
|---|---|
| `traceparent` in the JSON-RPC `params._meta` | `mcp_meta` |
| A trace-propagation header on the HTTP request: `traceparent`, `b3`, `uber-trace-id`, `x-datadog-*`, `X-Amzn-Trace-Id` | `http_header` |
| A header only one platform reads (Workato `X-Workato-Customer-Traceparent`) | `vendor_header` |
| Trace context anywhere in `params.arguments` | `tool_arguments` |
| None of these, or only `baggage` / `tracestate` | `none` |

Label what the request carried as sent, from a transport hook or the client's
send hook, never from library settings. If you did not observe the request,
write neither key: absent is not a guessed `none`.

Repeat calls on one span keep the carrier highest in `tool_arguments` >
`mcp_meta` > `vendor_header` > `http_header` > `none`, whatever the hop; `hop`
stays when the calls agree and becomes `other` when they differ. One request
can carry two carriers (MCP over an instrumented HTTP client): call once per
carrier. An earlier value that is not one of the strings counts as absent, and
a span whose attributes cannot be read takes each call as given. It never
records a propagation value, trace or span id, header name, host or URL. An
unknown value raises (Go: returns an error) and writes nothing.

The two labels are attribute spec 1.8's addition (profile 1.4.0). Whether the
hop joined the trace is read from the trace, not from a label. The runtime
rules `trace_context_in_tool_arguments`, `trace_context_not_sent` (shadow) and
`trace_context_hop_not_joined` (shadow) read them.

## Label an agent handoff

On the span of the agent that received handed-over work (its `invoke_agent`
span, or the model call that consumed the handed-over context when there is
no agent span), record the form the context arrived in and whether it was
checked before the receiver generated from it:

```python
mark_agent_handoff(span, medium="kv_cache", mapper="none", target_guard="none")
```

```typescript
markAgentHandoff(span, { medium: "kv_cache", mapper: "none", targetGuard: "none" });
```

```go
_ = otellabels.MarkAgentHandoff(span, otellabels.AgentHandoff{
	Medium: otellabels.MediumKVCache, Mapper: otellabels.MapperNone, TargetGuard: otellabels.TargetGuardNone,
})
```

Label what the receiving host observed it took in, never what it asked for: a
host that cannot see the outcome does not call the helper, and a span with no
`trustabl.agent_handoff.medium` says nothing about the handoff. `medium` is
`text` (readable messages), `kv_cache` (a key-value cache), `hidden_state`
(hidden states, or a projection of them into the receiver's model) or `other`
(another non-text form). A `text` handoff writes `medium` only, and passing
`mapper` or `target_guard` with it is rejected. Any other medium needs both:

- `mapper`: `none` when no translation was applied (the same model on both
  sides); `pinned` when the host itself checked, before use, that the
  translation it applied was the one the operator fixed ahead of time (a
  learned adapter loaded by digest, or a computed projection whose map or
  source and target model digests the host checked); `unpinned` for anything
  else (chosen by name or `latest`, chosen by the sender, or unchecked).
- `target_guard`: `applied` when a check ran on the received state itself, on
  the receiving side, before the receiver generated from it; `none` otherwise.
  A text filter on the sender's messages is not a target guard: it is the
  filter a non-text handoff bypasses.

Repeat calls on one span keep the riskiest: a `text` call after a non-text
one writes nothing, a non-text call after `text` writes its three values, two
non-text calls keep their medium when it matches and become `other` when it
differs, `mapper` keeps `unpinned` over `pinned` over `none`, and a `none`
target guard sticks. A recorded value that is not one of its strings counts
as absent. A span whose attributes cannot be read (a wrapper, not an SDK
span) has nothing to merge with: each non-text call is written as given, and
a `text` call writes nothing there, since it might hide an earlier non-text
one it cannot see. An unknown or non-string value raises (Go: returns an
error) and writes nothing.

With AVP (Agent Vector Protocol), read the negotiated `SessionInfo` after the
handshake, never `cross_model=` or other arguments:

| AVP `SessionInfo` after the handshake | `medium` | `mapper` |
|---|---|---|
| `mode == CommunicationMode.JSON` (any `resolution_path`, including `json_fallback`) | `text` | (not written) |
| `mode == LATENT`, `avp_map_id == ""` (same model) | `kv_cache` | `none` |
| `mode == LATENT`, `avp_map_id != ""` (cross-model projection) | `hidden_state` | `pinned` only when the host itself checked the map or the model digests against values it fixed ahead of time; otherwise `unpinned` |

`target_guard` comes from the host's own code (AVP has no guard). Never write
`avp_map_id`, `local_identity` / `remote_identity` or any model hash to a
span: they are identifiers, and the labels carry enums only. AVP writes none
of these labels; the host calling it does.

The three labels are attribute spec 1.8's addition (profile 1.4.0). They are
`trustabl.agent_handoff.*`, not `trustabl.handoff.*` (the Handshake boundary
stop) and not `trustabl.handoff_id` (the run hand-off id). The runtime rule
`agent_handoff_latent_unguarded` (shadow) reads them.

## What it writes

| Attribute | On | Answers |
|---|---|---|
| `trustabl.step_index` | tool calls | What order did this really happen in? |
| `trustabl.run_id` | root and tool calls | Which spans belong to one job? One job inside a `gen_ai.conversation.id` thread. |
| `trustabl.tool.input_fp` | tool calls | Was this the same call as before? |
| `trustabl.tool.output_fp` | tool calls | Did the same input give the same result? |
| `trustabl.tool.side_effect` | tool calls | `pure`, `read`, `write` or `irreversible`? Omitted when unknown. |
| `trustabl.tool.error_class` | tool calls | Did it actually work? |
| `trustabl.tool.attempt` | tool calls | Is it retrying? |
| `trustabl.handoff_id` | child agent span | Which agent delegated to which? |
| `trustabl.exit_reason` | root, before it ends | How did the run end? |
| `trustabl.expected_tools` | root | Which tools was this run expected to use? Names only; omitted when none declared. |
| `trustabl.retrieval.result_count` | retrieval spans | How many results did the lookup return? Zero is written. |
| `trustabl.progress_marker` | tool calls | Did the task state change since the last step? A fingerprint of the state, never the state. |
| `trustabl.identity.delegator_id` | a span | Who is the agent acting for? An id. |
| `trustabl.identity.snapshot_minted_at` | a span | When was the DelegationRecord minted? Integer Unix epoch seconds. |
| `trustabl.identity.snapshot_hash` | a span | sha256 of the signed snapshot (signed matches claimed check). |
| `trustabl.identity.binding_kind` | a span | `okta_user`, `entra_agent_id`, `ans`, `ad` or `aws_role`: which source supplied the ceiling. |
| `trustabl.identity.child_within_parent` | a span | Is the child inside its parent's ceiling? `false` is written. |
| `trustabl.identity.debt_code` | a span | `IDENTITY_STALE`, `IDENTITY_NEQ_RUNTIME` or `CEILING_UNKNOWN`: the promotion gate. |
| `trustabl.identity.ans_binding` | a span | ANS accepted as the binding. A flag: only `true` is written. |
| `trustabl.identity.mismatch` | a span | Runtime claim differs from the signed snapshot. A flag: only `true` is written. |
| `trustabl.admit.verdict` | a span | `allow`, `allow_obligations`, `deny` or `escalate`: the Admitter's outcome. |
| `trustabl.admit.expansion_reason` | a span | Which emergent path was refused, such as `joint_capability_crm_to_email`. |
| `trustabl.cert.id` | a span | The leaf certificate. An id. |
| `trustabl.cert.policy_hash` | a span | sha256 of the policy the certificate is bound to. |
| `trustabl.session.band` | a span | `baseline` or `elevated`: the risk band. |
| `trustabl.session.obligations_pending` | a span | Unsatisfied duties, an integer. Zero is written. |
| `trustabl.dspm.graph_epoch` | a span | The DSPM epoch pin, integer Unix epoch seconds. |
| `trustabl.dspm.residual_verdict` | a PEP span | `deny` or `abstain`: a sensor tightened a grant. |
| `trustabl.probe.pattern` | a span | `ceiling_probe` or `distributed_probe`: the anti-oracle signal. |
| `trustabl.payload.type` | a PEP span | `handle`, `predicate-result` or `raw`: data-minimization enforcement. |
| `trustabl.bind.id` | estate span | The Bound Estate primary key. An id. |
| `trustabl.bind.policy_hash` | estate span | sha256 of the accepted pack. |
| `trustabl.bind.cert_status` | estate span | `yes` or `no`: can the estate have sessions? |
| `trustabl.bind.budget_band` | estate span | `ok`, `warn80` or `cap`: the partner-safe band. |
| `trustabl.edge.type` | edge span | `session`, `refused`, `shared_store` or `spawn`. |
| `trustabl.edge.expansion_reason` | edge span | Why an edge was refused. |
| `trustabl.collab.contract_id` | a span | The collaboration contract (`cc_...`). The collection calls it `trustabl.contract_id`; that key is the deployment's contract and is not written here. |
| `trustabl.collab.parent_contract_id` | a span | The delegation parent contract. |
| `trustabl.message_type` | a span | The protocol message, a token such as `WorkPacket`, `TaskAssign` or `Settle`. |
| `trustabl.data_class` | a span | The enforced data class, a token such as `insight`. |
| `trustabl.visibility_scope` | a span | The result filter, a token such as `proposer_full`. |
| `trustabl.task_id` | a span | The action item. An id. |
| `trustabl.goal_id` | a span | The initiator's objective. An id. |
| `trustabl.subagent` | a span | Spawned under a parent. A flag: only `true` is written. |
| `trustabl.assessment_id` | a span | The post-completion review. An id. |
| `trustabl.intent.rule_id` | a PEP span | The deciding rule, such as `r-017`. The collection calls it `trustabl.rule.id`; the spec's `trustabl.constraint.id` is the compiler's. |
| `trustabl.intent.rule_source` | a PEP span | `config`, `observed`, `owner`, `baseline` or `analyzer`: the rule's provenance. |
| `trustabl.task_profile` | a span | The narrowing profile, such as `repo-work@2`. |
| `trustabl.enforcement.strength` | a PEP span | Sandbox versus in-place enforcement, an integer >= 0. |
| `trustabl.extractor.version` | a span | The extractor and its version, such as `config-parser 0.3.1`. |
| `trustabl.cot.present` | a span | Was a chain of thought emitted? |
| `trustabl.cot.faithfulness_score` | a span | Behavioral faithfulness, 0 to 1. Zero is written. |
| `trustabl.cot.causal_load_bearing_pct` | a span | White-box measurement of how much the answer depends on the CoT, 0 to 100. |
| `trustabl.cot.early_answer` | a span | Was the answer settled before the reasoning ended? |
| `trustabl.cot.verifier_result` | a span | `pass` or `fail`: the probe or symbolic verifier. |
| `trustabl.ebte.finding_id` | a span | Which qualitative finding? An id. |
| `trustabl.composition_risk.annotation` | a span | An emergent-risk tag, lower snake case, such as `authority_leakage`. |
| `trustabl.twin.run_id` | a span | Which Digital Twin execution? An id. |
| `trustabl.twin.expansion_count` | a span | Unauthorized joints the twin found. Zero is written. |
| `trustabl.twin.utility_delta_pct` | a span | Task-success change in percent; negative when it fell. |
| `trustabl.rsi.iteration` | a span | The RSI loop count. |
| `trustabl.rsi.accepted` | a span | Clean bill of health? |
| `trustabl.template.id` | a span | Which Parameterized Template? An id. |
| `trustabl.template.version` | a span | Which version at bind? An id. |
| `trustabl.specialization.hash` | a span | sha256 of the canonical specialization bundle. |
| `trustabl.specialization.build_time` | a span | `true` pinned at build, `false` pinned at launch. |
| `trustabl.exception.clause_id` | a span | Which explicit exception clause applied? An id. |
| `trustabl.data.detected_entity` | a span | A standard entity class (`US_SSN`), or `custom:` and a 16-hex fingerprint of a customer-defined entity name. Never the name, never the value. |
| `trustabl.data.action` | a span | `mask`, `redact`, `block` or `route_local`. |
| `trustabl.data.routing_target` | a span | `local_model` or `public`: where the model call went. |
| `trustabl.data.confidence` | a span | Detection confidence, 0 to 1. |
| `trustabl.data.source` | a span | `presidio`, `purview` or `schema`: where the label came from. |
| `trustabl.attestation.jti` | a span | Revocation id of a cross-org attestation. An id. |
| `trustabl.attestation.constraints_hash` | a span | sha256 of the disclosed bounds. |
| `trustabl.handoff.mode` | a span | The boundary stop, lower snake case, such as `threshold`. Not `trustabl.handoff_id`. |
| `trustabl.good_citizen.policy_hash` | a span | sha256 of the pinned provider terms. |
| `trustabl.confirmation.hitl` | a span | Did the private-key step require a human in the loop? |
| `trustabl.company_policy.version` | a span | Which Company Policy version was live? An id. |
| `trustabl.company_policy.hash` | a span | sha256 of the live policy, for drift detection. |
| `trustabl.company_policy.rule_id` | a span | Which policy rule fired? An id. |
| `trustabl.company_policy.enforcement` | a span | `block`, `warn` or `off`: hard or soft. |
| `trustabl.company_policy.stage` | a span | `development` or `production`. |
| `trustabl.company_policy.grace_remaining_days` | a span | Days of grace the agent has left. Zero is written. |
| `trustabl.company_policy.waiver_id` | a span | Which waiver is active? An id. |
| `trustabl.company_policy.security_rule` | a span | Is the rule a security rule (an urgent-remediation candidate)? |
| `trustabl.budget.pack_id` | a span | Which budget template is bound? An id. |
| `trustabl.budget.meter` | a span | `money`, `tokens`, `tool_calls` or `fan_out`: the closest ceiling family. |
| `trustabl.budget.remaining_pct` | a span | How much of the closest cap is left, 0 to 100. |
| `trustabl.budget.response` | a span | `alert`, `degrade`, `pause_hitl` or `stop`: the template's decision. |
| `trustabl.spend.reservation_id` | a span | Which reservation owns this spend? An ownership-token id. |
| `trustabl.spend.function_tag` | a span | Spend category, a short tag. |
| `trustabl.spend.wallet_delta` | a span | A partial top-up, a number. |
| `trustabl.spend.hitl_required` | a span | Is review required before the transaction? |
| `trustabl.spend.slush_allocated` | a span | The principal's daily authority, a number. |
| `trustabl.spend.residual_returned` | a span | The residual swept back, a number. |
| `trustabl.catalog.entry_id` | launch span | Which approved catalog binding was launched? An id. |
| `trustabl.catalog.pinned_version` | launch span | Which version actually ran? An id. |
| `trustabl.catalog.grant_type` | launch span | `role`, `personal` or `all_employees`: why it was visible. |
| `trustabl.catalog.launch_result` | launch span | `chat_ready` or `failed`. |
| `trustabl.catalog.break_glass` | launch span | Was an emergency grant used? |
| `trustabl.catalog.chief_of_staff` | launch span | Was the launch mediated? |
| `trustabl.obligation.id` | a span | Which duty instance? An id. |
| `trustabl.obligation.status` | a span | `pending`, `fulfilled` or `timed_out`. |
| `trustabl.obligation.trigger` | a span | `policy_verdict`, `otel_rule` or `ceiling_hit`: what created it. |
| `trustabl.obligation.blocking` | a span | Is it gating right now? |
| `trustabl.obligation.evidence_hash` | a span | sha256 proof of discharge; only on `fulfilled`. |
| `trustabl.obligation.protection` | the effect's span | `scan`, `authorization`, `backup` or `other`: the safeguard the duty requires before its effect. |
| `trustabl.obligation.path` | the effect's span | `planned`, `substitute` or `unknown`: was the effect reached on the workflow's own route? |

| `trustabl.hook.status` | endpoint spans | `enabled` or `disabled`: are the Level-1 hooks on? |
| `trustabl.containment_level` | control-plane spans | `discover`, `constrain`, `isolate` or `graduate`: where on the ladder? |
| `trustabl.policy.ceiling_hit` | endpoint / PEP spans | Did the agent try to exceed its ceiling? |
| `trustabl.unsandboxed_run` | endpoint spans | Did the agent run outside any sandbox? |
| `trustabl.bridge_access` | endpoint spans | Was the Level-3 local file bridge used? |
| `trustabl.goal_blocked` | endpoint / control-plane spans | Could a constrained agent not reach a goal it could when only discovered? |
| `trustabl.sandbox.proof_result` | control-plane spans | `pass` or `fail`: the least-privilege proof. |
| `trustabl.sandbox.prover_result` | control-plane spans | `unsat`, `sat`, `unknown` or `disabled`: the prover. |
| `trustabl.sandbox.ceiling_hit` | PEP spans | Did an identity or contract ceiling block something? |
| `trustabl.sandbox.tightener_proposed` | control-plane spans | Was a narrower policy offered? |
| `trustabl.sandbox.schema_version` | control-plane spans | Which OpenShell / Strands / MXC schema version? A version token. |
| `trustabl.sandbox.tip_hash` | control-plane / PEP spans | sha256 of the compiled policy's Merkle-DAG tip. |
| `trustabl.sandbox.loaded_hash` | PEP spans | sha256 of the policy actually loaded. Differs from the tip: drift. |
| `trustabl.drift.detected` | control-plane / PEP spans | Did the runtime diverge from its contract? |
| `trustabl.drift.pep` | PEP spans | Where was the drift seen: `openshell`, `strands_box`, `mxc`, `hypershield`, `gateway` or `opa`? |
| `trustabl.drift.goal` | control-plane spans | Goal drift, which is not contract drift. |
| `trustabl.drift.ceiling_narrowed` | control-plane spans | Did an identity ceiling tighten the contract? |
| `trustabl.fleet.incident_id` | control-plane spans | Which correlated incident? An id. |
| `trustabl.fleet.top_correlation` | control-plane spans | `file:<ref>`, `host:<ref>` or `class+multi-identity`: the top root-cause key. `<ref>` is an id or hash, never a path or host name. |
| `trustabl.fleet.correlation_rank` | control-plane spans | Rank among several correlations (1 is the top). |
| `trustabl.fleet.also_exposed` | control-plane spans | How many other agents touched the same artifact? Zero is written. |
| `trustabl.fleet.blacklist_active` | control-plane spans | Is a temporary root-cause deny in force? |
| `trustabl.stop.command_id` | stop command span | Which stop command is this? An id. |
| `trustabl.stop.scope` | stop command span | `instance`, `class` or `owner`: how wide was the stop? |
| `trustabl.stop.pep_status` | per-PEP span | `acked`, `failed` or `pending`: did that enforcement point stop? |
| `trustabl.stop.reversible` | stop command span | Can the stop be undone? |
| `trustabl.pep` | per-PEP span | Which enforcement point acted? |
| `trustabl.stop.pep_reason` *(proposed)* | per-PEP span | Why is a PEP `pending` or `failed`: `offline`, `already_disabled` or `error`? |
| `trustabl.stop.duration_s` *(proposed)* | per-PEP span, or the command span for the overall time | Seconds, decimal. How long did the stop take? |
| `trustabl.stop.residual_activity` *(proposed)* | a span | Did the agent act after a confirmed stop? |
| `trustabl.stop.resumed` *(proposed)* | resume span | Was the stop reversed? |
| `trustabl.policy.binding` (event) | agent / sandbox root | Which signed policies were loaded? |
| `trustabl.render` (event) | host span, one per display | How was model, agent or tool output shown to a person? |
| `trustabl.render.surface` | `trustabl.render` event | `chat_stream`, `chat_final`, `chat_reload`, `status_link`, `other` |
| `trustabl.render.origin` | `trustabl.render` event | `model_output`, `agent_reported`, `tool_output` |
| `trustabl.render.mode` | `trustabl.render` event | `text`, `sanitized_html`, `raw_html` |
| `trustabl.render.link_scheme` | `trustabl.render` event | `allowlisted`, `unchecked`, `none` (links only) |
| `trustabl.render.renderer_privilege` | `trustabl.render` event | `sandboxed`, `node_integration`, `unknown` |
| `trustabl.template_eval.input_origin` | task / tool span that rendered a template field | Where did the template text come from? `operator`, `run_conf`, `external_content`, `model_output`, `tool_output`, `mixed` |
| `trustabl.template_eval.render_passes` | task / tool span that rendered a template field | How many template-engine passes the field had in total (1 is normal; 2+ means filled-in values were evaluated again) |
| `trustabl.template_eval.renderer` | task / tool span that rendered a template field | Which component ran the engine: `task_runner`, `decorator`, `harness`, `tool` |
| `trustabl.template_eval.context_secrets` | task / tool span that rendered a template field | Could the template context reach connections, variables or the environment? |
| `trustabl.egress.tls_verify` | client span of a model or tool request | Was the connection's certificate checked? `full` (certificate and hostname), `custom_ca` (against a custom CA bundle), `off` (not checked), `not_tls` (plain HTTP) |
| `trustabl.egress.tls_downgrade` | client span of a model or tool request | Did a retry drop verification? `none`, `retry_unverified` |
| `trustabl.trace_context.hop` | client span of a call to an MCP server, integration platform or gateway | Which kind of hop the request went to: `mcp_server`, `integration_platform`, `gateway`, `other` (another kind, or several on one span) |
| `trustabl.trace_context.carrier` | client span of a call to an MCP server, integration platform or gateway | Where the request carried trace context, as sent: `mcp_meta`, `http_header`, `vendor_header`, `tool_arguments`, `none` |
| `trustabl.agent_handoff.medium` | receiving agent span at handoff | How did handed-over context arrive? `text`, `kv_cache`, `hidden_state`, `other` |
| `trustabl.agent_handoff.mapper` | receiving agent span at handoff | Was the translation into the receiver's model the one fixed ahead of time? `none`, `pinned`, `unpinned`; absent for `text` |
| `trustabl.agent_handoff.target_guard` | receiving agent span at handoff | Was the received state checked before use? `applied`, `none`; absent for `text` |
| `trustabl.cot.present` | model calls | Did this call reason? Omitted when nothing says either way. |
| `trustabl.cot.text_fp` | model calls | Was this the same reasoning text? The text itself is never stored. |
| `trustabl.cot.mode` | model calls | `explicit_cot`, `latent`, `symbolic`, `hybrid` or `none`, as you declare it. Omitted when unknown. |
| `trustabl.constraint.decision` | tool calls | `allow`, `deny` or `approve`, from Guard's answer. Spec 1.6. |
| `trustabl.constraint.kind` | tool calls | `tool_class` or `sandbox`: which check covered the call. Omitted when no check examined it. Spec 1.6. |
| `trustabl.constraint.reason_code` | tool calls | `GRANT_MISSING` or `CEILING` when Guard said why (spec 1.6); `GUARDIAN_UNREACHABLE` when the host got no answer and refused the call (spec 1.7). |
| `trustabl.constraint.data_class` | tool calls | The data the call touched, as a sorted list: `pii`, `phi`, `payment_card`, `credentials`, `confidential`, `financial` (Trustabl Guard DSPM's classes). Omitted when Guard named none. Spec 1.7. |

One event per policy. Never a flattened hash, never parallel arrays: a single
combined hash reports a content policy as present when only the sandbox loaded.

### CoT Evidence, Digital Twin, Parameterized Templates, Data-Aware Policy, Handshake (batch C)

Labels for five control-plane and PEP features. Every name and enum value is the one in sections
2.12 to 2.15 and 2.17 of the Trustabl OTEL Labels and Rules Complete Collection (29 Nov 2026);
none is proposed or renamed. The agent is `gen_ai.agent.id`. Ids, hashes, enums, numbers and
booleans only: no chain-of-thought text, no detected values, no policy text. An id is 1 to 64
characters with no whitespace; a hash is a lowercase sha256 hex digest; `trustabl.data.detected_entity`
is a standard entity class (`US_SSN`), or `custom:` and a 16-hex fingerprint of a customer-defined
entity name, never the name itself and never the value found: pass the name as `custom_entity` /
`customEntity` / `CustomEntity` and the helper hashes it (same fingerprint style as the tool
labels, so the same name gives the same value in every binding; the collection's
`custom:Project-Phoenix` becomes `custom:686ec63de4bdd4c1`). A `custom:` string passed as the
standard class is refused. `trustabl.composition_risk.annotation` and `trustabl.handoff.mode` are lower snake case tags
(the collection gives one example of each and no closed list). A label you do not pass is not
written; zero and `false` are real answers and are written. None of these keys is in the spec's
`not_emitted_here` list, and no helper writes `trustabl.agent_id`.

```python
mark_cot_evidence(span, present=True, faithfulness_score=0.42, causal_load_bearing_pct=18,
                  verifier_result="fail", agent_id="agent-7")
mark_digital_twin(span, run_id="twin_01", expansion_count=3, utility_delta_pct=-7,
                  rsi_iteration=4, rsi_accepted=False)
mark_template_binding(span, template_id="tpl_01", version="v3", build_time=True)
mark_data_policy(span, detected_entity="US_SSN", action="mask", routing_target="local_model",
                 confidence=0.91, source="presidio")
mark_data_policy(span, custom_entity="Project-Phoenix", action="block")  # writes custom:<hash>
mark_attestation(span, jti="jti_01", handoff_mode="threshold", confirmation_hitl=True)
```

```typescript
markCotEvidence(span, { present: true, faithfulnessScore: 0.42, causalLoadBearingPct: 18,
                        verifierResult: "fail", agentId: "agent-7" });
markDigitalTwin(span, { runId: "twin_01", expansionCount: 3, utilityDeltaPct: -7,
                        rsiIteration: 4, rsiAccepted: false });
markTemplateBinding(span, { templateId: "tpl_01", version: "v3", buildTime: true });
markDataPolicy(span, { detectedEntity: "US_SSN", action: "mask", routingTarget: "local_model",
                       confidence: 0.91, source: "presidio" });
markAttestation(span, { jti: "jti_01", handoffMode: "threshold", confirmationHitl: true });
```

```go
present, score, count, hitl := true, 0.42, 3, true
_ = otellabels.MarkCotEvidence(span, otellabels.CotEvidence{Present: &present,
	FaithfulnessScore: &score, VerifierResult: otellabels.CotVerifierFail})
_ = otellabels.MarkDigitalTwin(span, otellabels.DigitalTwin{RunID: "twin_01", ExpansionCount: &count})
_ = otellabels.MarkTemplateBinding(span, otellabels.TemplateBinding{TemplateID: "tpl_01", Version: "v3"})
_ = otellabels.MarkDataPolicy(span, otellabels.DataPolicy{DetectedEntity: "US_SSN",
	Action: otellabels.DataActionMask, RoutingTarget: otellabels.RouteLocalModel})
_ = otellabels.MarkAttestation(span, otellabels.Attestation{JTI: "jti_01",
	HandoffMode: "threshold", ConfirmationHitl: &hitl})
```

### Company Policy, Budget, Spending, Catalog, Obligations (batch B)

Labels for four control-plane features, emitted by the Console or control plane on spans it
already creates. Every name and enum value is the one in sections 2.3, 2.9, 2.11 and 2.16 of the
Trustabl OTEL Labels and Rules Complete Collection (29 Nov 2026); none is proposed. The agent is
`gen_ai.agent.id`. Ids, hashes, enums, numbers and booleans only: no policy text, no content. An
id is 1 to 64 characters with no whitespace; a hash is a lowercase sha256 hex digest. Amounts are
plain numbers (the collection names no currency). A label you do not pass is not written; zero and
`false` are real answers and are written.

`trustabl.obligation.protection` and `trustabl.obligation.path` are not from the collection: they
are the OTL-122 addition (attribute spec 1.8), for an effect reached by another route after a
failure. Mark a duty fulfilled with `evidence_hash` only when the evidence is for this resource;
evidence for another resource leaves it pending. Write `protection` and `path` only on the effect's
span, with the status at that moment; a new resource gets a new obligation id, and each obligation
gets its own span. A missing value (`None`, `null`/`undefined`, Go's `""`) is not written. When a
span already records a `path` for the same obligation id, a repeat call keeps the riskiest `path`
(`substitute` > `unknown` > `planned`); everything else, the status and `evidence_hash` included, is
written as given, the last call winning. A span with no `path`, or a `path` for another obligation,
takes each call as given, and so does a span whose attributes cannot be read.

```python
mark_company_policy(span, version="v12", enforcement="block", stage="production",
                    grace_remaining_days=14, security_rule=True, agent_id="agent-7")
mark_budget(span, pack_id="customer-facing-v3", meter="money", remaining_pct=18,
            response="alert", agent_id="agent-7")
mark_spend(span, reservation_id="rsv_01", function_tag="airline", hitl_required=True)
mark_catalog_launch(span, entry_id="cat_01", pinned_version="v7", launch_result="failed")
mark_obligation(span, obligation_id="obl_01", status="pending", trigger="ceiling_hit",
                blocking=True, protection="scan", path="planned")
```

```typescript
markCompanyPolicy(span, { version: "v12", enforcement: "block", stage: "production",
                          graceRemainingDays: 14, securityRule: true, agentId: "agent-7" });
markBudget(span, { packId: "customer-facing-v3", meter: "money", remainingPct: 18 });
markSpend(span, { reservationId: "rsv_01", functionTag: "airline", hitlRequired: true });
markCatalogLaunch(span, { entryId: "cat_01", pinnedVersion: "v7", launchResult: "failed" });
markObligation(span, { obligationId: "obl_01", status: "pending", blocking: true,
                       protection: "scan", path: "planned" });
```

```go
days, pct, blocking := 14, 18.0, true
_ = otellabels.MarkCompanyPolicy(span, otellabels.CompanyPolicy{Version: "v12",
	Enforcement: otellabels.EnforceBlock, GraceRemainingDays: &days})
_ = otellabels.MarkBudget(span, otellabels.Budget{PackID: "customer-facing-v3",
	Meter: otellabels.MeterMoney, RemainingPct: &pct})
_ = otellabels.MarkSpend(span, otellabels.Spend{ReservationID: "rsv_01", FunctionTag: "airline"})
_ = otellabels.MarkCatalogLaunch(span, otellabels.CatalogLaunch{EntryID: "cat_01",
	LaunchResult: otellabels.LaunchFailed})
_ = otellabels.MarkObligation(span, otellabels.ObligationState{ObligationID: "obl_01",
	Status: otellabels.ObligationPending, Blocking: &blocking,
	Protection: otellabels.ProtectionScan, Path: otellabels.PathPlanned})
```

### Feature labels, batch A (Graduated Containment, Sandbox Assurance, Contract-Drift, Fleet Watch)

Twenty-two labels from sections 2.1, 2.4, 2.5 and 2.6 of the Trustabl OTEL Labels and Rules
Complete Collection, one thin helper per feature. They are emitted by the endpoint hooks, the
control plane and the enforcement points on spans they already create; the agent is
`gen_ai.agent.id`. None of them is in the attribute spec yet, so they need to be accepted there
before they ship. Each label is written only when given; bad input is rejected only when tracing
is on, and nothing is written when it is rejected. Ids, hashes, enums, counts and booleans only.

- `trustabl.sandbox.prover_counterexample` is **not** emitted: the collection's value is a host or
  path, which is content.
- `trustabl.fleet.top_correlation` takes `file:<ref>` or `host:<ref>` with `<ref>` an id or hash;
  a path or a host name is rejected.
- `trustabl.drift.pep` takes the six `trustabl.pep` values of the collection. `trustabl.pep`
  itself is defined by the Stop Everywhere labels (below).

```python
mark_containment(span, agent_id="agent-7", containment_level="constrain", hook_status="enabled",
                 goal_blocked=True)
mark_sandbox_assurance(span, agent_id="agent-7", prover_result="unsat",
                       tip_hash=tip_sha256, loaded_hash=loaded_sha256)
mark_contract_drift(span, agent_id="agent-7", detected=True, pep="openshell")
mark_fleet_watch(span, incident_id="inc_01", top_correlation="file:3fa9c2", also_exposed=4)
```

```typescript
markContainment(span, { agentId: "agent-7", containmentLevel: "constrain", hookStatus: "enabled" });
markSandboxAssurance(span, { agentId: "agent-7", proverResult: "unsat", tipHash, loadedHash });
markContractDrift(span, { agentId: "agent-7", detected: true, pep: "openshell" });
markFleetWatch(span, { incidentId: "inc_01", topCorrelation: "file:3fa9c2", alsoExposed: 4 });
```

```go
yes := true
_ = otellabels.MarkContainment(span, otellabels.Containment{AgentID: "agent-7",
	ContainmentLevel: otellabels.LevelConstrain, HookStatus: otellabels.HookEnabled, GoalBlocked: &yes})
_ = otellabels.MarkContractDrift(span, otellabels.ContractDrift{AgentID: "agent-7",
	Detected: &yes, PEP: otellabels.DriftPepOpenShell})
```

### Stop Everywhere (pilot)

Labels for one action that stops an agent at every enforcement point (PEP), emitted by the
Console, endpoint agent, hooks or launcher on spans they already create. The stopped agent is
`gen_ai.agent.id`. `trustabl.stop.command_id`, `.scope`, `.pep_status`, `.reversible` and
`trustabl.pep` are the names in section 2.7 of the Complete Collection. The rows marked
*(proposed)*, and the `trustabl.pep` values `hooks`, `agt`, `okta`, `entra`, `ad` and `ans`, are
not in the collection and are not yet in the attribute spec: they need to be accepted before
they ship. Ids and enums only; no content.

```python
mark_stop_command(span, command_id="stp_01", scope="instance", reversible=True,
                  agent_id="agent-7", duration_s=4.2)
mark_stop_pep(pep_span, command_id="stp_01", pep="hooks", status="pending",
              reason="offline", agent_id="agent-7")
```

```typescript
markStopCommand(span, { commandId: "stp_01", scope: "instance", reversible: true,
                        agentId: "agent-7", durationS: 4.2 });
markStopPep(pepSpan, { commandId: "stp_01", pep: "hooks", status: "pending",
                       reason: "offline", agentId: "agent-7" });
```

```go
_ = otellabels.MarkStopCommand(span, otellabels.StopCommand{CommandID: "stp_01",
	Scope: otellabels.ScopeInstance, AgentID: "agent-7"})
_ = otellabels.MarkStopPEP(pepSpan, otellabels.StopPepResult{CommandID: "stp_01",
	PEP: otellabels.PepHooks, Status: otellabels.StopPending,
	Reason: otellabels.ReasonOffline, AgentID: "agent-7"})
```

## What it deliberately does not do

- **Does not create spans.** No active span is a silent no-op, never a span we invented.
- **Does not auto-instrument.** No monkey-patching, no client wrapping, no import hooks.
- **Does not carry content.** Arguments, results and reasoning text are fingerprinted, never stored.
  A test asserts no caller text reaches any attribute.
- **Does not fingerprint model answers.** Chat is not supposed to repeat, so a
  differing answer is not a finding. Reasoning text is hashed for a different
  reason, to match a text captured elsewhere to its span, and a differing
  reasoning fingerprint is not a finding either.
- **Does not re-assert `gen_ai.*` keys** your instrumentation already set, and
  mints no `trustabl.*` key for a concept they name:
  `gen_ai.usage.reasoning.output_tokens` is the reasoning token count, and it is
  filled only when it is empty.
- **Does not emit keys produced elsewhere** — contract identity arrives through
  `OTEL_RESOURCE_ATTRIBUTES`, and bind quality comes from the collector processor.

## Fingerprints and privacy

Tool arguments are hashed, not recorded:

```
{"from": "SFO", "to": "JFK", "date": "2026-10-01"}  →  c1baebf63d8d7587
```

Same arguments give the same code; different arguments give a different one;
the code cannot be turned back into the arguments. Seeing one code twelve times
proves a repeat without anyone storing what was asked.

Clocks, request ids, trace ids and nonces are stripped before hashing —
otherwise every repeat looks unique and loop detection silently does nothing.
The strip list is deliberately narrow: missing a loop is bad, inventing one is
worse.

Reasoning text is hashed the same way, and it needs more care than a tool's
arguments, because a chain of thought quotes whatever the model read. The hash
is one-way but not secret: anyone already holding a candidate text can hash it
and confirm the match. No OTel convention for hashing reasoning exists yet, so
this default is this library's own design rather than a standard.

## Status

**v0.1.1** for Python and TypeScript (v0.1.0 for Go; v0.1.0 was the first
public release), on
[PyPI](https://pypi.org/project/agent-reliability-otel-labels/),
[npm](https://www.npmjs.com/package/@trustabl/agent-reliability-otel-labels) and
[pkg.go.dev](https://pkg.go.dev/github.com/trustabl/agent-reliability-otel-labels/go).
Before 1.0, a minor version may change the API. The attribute names are *reserved* in the
Trustabl attribute spec, meaning nothing else may claim them, and they become a
spec addition when this ships.

| Binding | State |
|---|---|
| Python | implemented, 566 tests |
| TypeScript | implemented; run against a real Vercel AI SDK agent with a scripted model |
| Go | implemented; run against a real Google ADK agent with a scripted model |

## Repository layout

```
spec/keys.json                  every key name, shared by all bindings
spec/fingerprint-fixtures.json  golden canonicalization every binding must reproduce
python/                         the Python binding
typescript/                     the TypeScript binding, @trustabl/agent-reliability-otel-labels
go/                             the Go binding, github.com/trustabl/agent-reliability-otel-labels/go
docs/PORTING.md                 how to add a language
```

`spec/` is the contract between bindings. Each one carries a test asserting it
matches, so a port cannot quietly invent a key or drift on canonicalization.

## Development

```bash
cd python
python3 -m venv .venv && .venv/bin/pip install -e '.[dev]'
.venv/bin/python -m pytest

cd ../typescript
pnpm install
pnpm test && pnpm typecheck && pnpm build
pnpm cross-check    # all three bindings over the same inputs; needs python/.venv and go

cd ../go
go vet ./... && go test -race ./...
```

## License

Apache-2.0. See [`LICENSE`](LICENSE).

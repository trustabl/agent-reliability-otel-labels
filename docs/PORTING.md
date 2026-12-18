# Porting to another language

Python, TypeScript and Go ship. This is what a port has to do and where it
will go wrong.

## The contract

Two files in `spec/` are the shared source of truth. A binding that passes both
is conformant; one that does not is a different profile wearing the same name.

| File | What it pins |
|---|---|
| `spec/keys.json` | every attribute and event name, and every enum value |
| `spec/fingerprint-fixtures.json` | the exact canonical string and fingerprint for 28 inputs, and 5 inputs every binding must refuse |

Both are derived from the Trustabl attribute spec, where these names are
**reserved**. Adding a key is three steps in order: amend that spec with a
named producer and bump its version, then this manifest, then code. Never code
first.

## Port order, and why

**TypeScript second.** The Vercel AI SDK is TypeScript-only, and the OpenAI
Agents SDK and MCP have TypeScript implementations people actually ship.

**Go third.** Few agents are written in Go today. It earns its place when a Go
service hosts an agent. Low urgency, not low value.

## What every binding implements

Twelve entry points, same names, same semantics:

| Entry point | Does |
|---|---|
| `canonicalJson(obj)` | the exact string that gets hashed — **export it**, ports are debugged through it |
| `canonicalFp(obj)` | sha256 of that string, hex, first 16 characters |
| `markToolSpan(span, {...})` | the tool attributes |
| `markReasoning(span, {...})` | the reasoning attributes |
| `markConstraint(span, labels)` | copies a Guard answer's `trustabl_constraint` onto a tool call: known keys and values only, never an error, first decision stands; the data class becomes a sorted, de-duplicated list |
| `markGuardianUnreachable(span)` | the host refused a call because the Guardian gave no answer: decision `deny`, reason `GUARDIAN_UNREACHABLE`, and `error.type` `guardian_unreachable` when the span has none; never the cause; an earlier decision stands |
| `bindAuthority(span, bindings)` | one `trustabl.policy.binding` event per policy |
| `markRender(span, {...})` | one `trustabl.render` event per display of agent output: surface, origin, mode, and optionally link scheme and renderer privilege; never the text or link |
| `markTemplateEval(span, {...})` | the four `trustabl.template_eval.*` attributes for one template-field evaluation; repeat calls on one span merge (origins that differ become `mixed`, passes keep the highest, `context_secrets` true sticks, the renderer with the most passes stays, the earlier one on a tie); never the template or its values |
| `markEgressTls(span, {...})` | `trustabl.egress.tls_verify` and `tls_downgrade` on a model or tool client span; repeat calls on one span keep the weakest posture (`full` > `custom_ca` > `off` > `not_tls`), if the span's posture so far is verified (`full`/`custom_ca`) and this call is `off`, `tls_downgrade` becomes `retry_unverified` (once an unverified posture is recorded a later `off` does not, so `full` → `not_tls` → `off` ends `not_tls` / `none`; a later `not_tls` never does), a missing downgrade (`None`, `null`/`undefined`, `""`) means `none`, `retry_unverified` never goes back to `none`, and a verified call passed `retry_unverified` is rejected; never the host, URL or certificate |
| `markTraceContext(span, {hop, carrier})` | `trustabl.trace_context.hop` and `.carrier` on the caller's client span for a call to an MCP server, integration platform or gateway, as the request was sent; repeat calls on one span keep the carrier highest in `tool_arguments` > `mcp_meta` > `vendor_header` > `http_header` > `none` and turn differing hops into `other`; an earlier value that is not one of the strings counts as absent; never a propagation value, id, header name, host or URL |
| `markAgentHandoff(span, {...})` | `trustabl.agent_handoff.medium`, `mapper` and `target_guard` on the receiving agent's span, as the host observed what it took in (never what it asked for); `text` writes `medium` only and rejects the other two, any other medium requires both; repeat calls keep the riskiest (a later `text` writes nothing, differing non-text media become `other`, `mapper` keeps `unpinned` > `pinned` > `none`, a `none` guard sticks); never cache bytes, state, a model hash, map id or mapper identifier |
| `Run` / `markRunEnd` / `markHandoff` | run id, step order, outcome, delegation |

And five behaviours that are not optional:

1. **Never create a span.** No usable span means return quietly. A span we
   invented is not evidence and it corrupts the trace shape the binder reads.
2. **Never overwrite `gen_ai.*`.** Fill one only if it is absent, and never when
   you cannot read the span's attributes to tell.
3. **Validate enums, but only after the no-op check.** A workload with tracing
   disabled must not be crashable by this library; a bad enum surfaces the first
   time anyone runs with tracing on.
4. **Strip volatile fields before hashing.** Forgetting this fails *silently*,
   which is why stripping is the default rather than a separate call.
5. **`markToolSpan` and `markReasoning` never let an exception from
   fingerprinting reach the caller.** Not only `CanonicalizationError` - a circular argument or a
   throwing getter must not escape either. It omits that one fingerprint
   instead.

**An empty string in `markRender`.** Python and TypeScript treat `""` like any
other value outside the enum: `mark_render(..., link_scheme="")` raises
`ValueError` and `markRender(span, { linkScheme: "" })` throws `RangeError`,
because an optional label is left out by not passing it (`None` / `undefined`).
A value that is not a string at all is rejected the same way, never with a
`TypeError`. Go has no "not passed" for a struct field, so an empty `LinkScheme`
or `RendererPrivilege` means "not given" and is left out, as an empty
`SideEffect` is in `MarkToolSpan`. An empty `Surface`, `Origin` or `Mode` is an
error in every binding, since those three are required.

## What `markReasoning` claims

Each key makes one claim, and a wrong value reads as evidence, so every binding
decides them the same way:

- `trustabl.cot.present` is **true** on non-empty text or a positive token count,
  **false** on a zero count or a declared `none`, and **absent** otherwise. Positive
  evidence wins over a zero count, including a true `present` an earlier call left
  on the span. A mode alone does not make it true: mode says how the agent reasons,
  not whether this call did.
- The token count is the caller's, or else the one the instrumentor already put on
  the span. A count that is not a non-negative integer is ignored rather than
  raised, because it can come from a provider's response at run time.
- `trustabl.cot.text_fp` is `canonicalFp(text)`, for non-empty string text only. No
  canonical form omits the fingerprint and keeps `present`.
- `trustabl.cot.mode` is what the caller declared, validated like any enum, except
  that a `none` the evidence refutes is omitted.
- `gen_ai.usage.reasoning.output_tokens` is filled only when it is absent and
  readable, like `gen_ai.tool.name`.

## The canonicalization contract

Every binding serializes with **RFC 8785, the JSON Canonicalization Scheme
(JCS)**, after volatile fields are stripped. This is where ports used to
diverge, and the divergence is invisible: fingerprints stop matching across
languages and cross-language loop detection quietly degrades. JCS is the IETF
standard that makes every language agree, floats included.

1. **Strip** volatile keys at any depth: the exact, case-insensitive list in
   `VOLATILE_KEYS`.
2. **Serialize** with RFC 8785:
   - object keys sorted by UTF-16 code units, not code points (`"😀"` sorts
     before `"ﬁ"`);
   - no whitespace;
   - strings and numbers exactly as ECMAScript `JSON.stringify` writes a
     primitive: `1.0` → `1`, `1e15` → `1000000000000000`, `1e-5` → `0.00001`,
     `1e-7` → `1e-7`, `-0` → `0`;
   - UTF-8 output, non-ASCII raw, HTML characters unescaped.
3. **Hash**: SHA-256 over the UTF-8 bytes, lowercase hex, first 16 characters.

**A value that cannot be canonicalized produces no fingerprint.** That means
integral numbers beyond ±(2^53−1), whether the language holds them as an
integer or a float, because JavaScript cannot tell `1e16` from
`10000000000000000`. It also covers NaN, ±Infinity, non-string object keys,
and any non-JSON type. `canonicalJson` and `canonicalFp` throw. `markToolSpan`
catches the error per value and omits only `input_fp` or `output_fp`. A hash
over a precision-lost integer could make two different calls look alike:
degrade to absent, never to wrong.

Check `canonical` from the fixtures before you check any hash: a character
diff says what went wrong, a hash diff does not.

| Language | How |
|---|---|
| Python | the `rfc8785` package, plus a pre-check refusing integral floats beyond 2^53−1 (the package accepts them because Python can tell a float from an int) |
| JavaScript | `JSON.stringify` on each primitive, your own key sort, never `toJSON`; refuse integral numbers that fail `Number.isSafeInteger` |
| Go | walk the value yourself; `jcs.NumberToJSON` for floats only; decode JSON text with `UseNumber()` and range-check integers on their text; refuse invalid UTF-8 before decoding, and check each string for unpaired surrogate escapes where it is used, since `encoding/json` silently turns them into U+FFFD |

## Conformance checklist for a new binding

- [ ] Reproduces every `canonical` string in the fixtures, character for character
- [ ] Reproduces every `fingerprint`
- [ ] Refuses every `rejected` input, and each non-JSON value of its own language, writing no fingerprint for it
- [ ] Defines every attribute in `keys.json`, and no `trustabl.*` key it does not name
- [ ] Enum values match the manifest exactly
- [ ] No usable span is a silent no-op, with no exception escaping
- [ ] An existing `gen_ai.tool.name` survives a call that passes a different name
- [ ] Attaches to spans from all three conventions without disturbing their attributes
- [ ] No caller text reaches any attribute, reasoning text included: assert over a value with a recognisable secret
- [ ] Every string attribute written is bounded in length
- [ ] Order survives reordering: shuffle exported spans, sort by `step_index`, recover the sequence

Python's `tests/` implements each of these; port the test names as well as the code.

## TypeScript specifics

```
typescript/
  package.json        @trustabl/agent-reliability-otel-labels, ESM + CJS
  src/                one module per Python module
  test/               one file per Python test module, same test names
  scripts/
    cross-check.ts    runs all three bindings over shared inputs, diffs the results
```

- SHA-256 and run ids come from `@noble/hashes`: synchronous on Node,
  browsers and edge runtimes. `node:crypto` is missing on the edge and Web
  Crypto's `digest` is asynchronous, but `markToolSpan` must stay synchronous.
- Never fill `gen_ai.tool.name` from an API `Span`: it exposes no attributes.
  Read the SDK span's `attributes` when present; when it is not, write nothing.
- Peer-depend on `@opentelemetry/api` only. The SDK is a dev dependency for tests.
- Write your own sorted serializer: `JSON.stringify` on each primitive is
  already the JCS form, but its `replacer` does not sort and it calls `toJSON`.
- Refuse integral numbers outside `Number.isSafeInteger`. You cannot tell
  whether the caller meant an integer, which is why every binding refuses both.
- Ship ESM and CJS. Agent code lives in both.

## Go specifics

```
go/
  go.mod              github.com/trustabl/agent-reliability-otel-labels/go
  *.go                one file per Python module; package otellabels
  cmd/crosscheck/     the Go leg of typescript/scripts/cross-check.ts
```

- Depend on `go.opentelemetry.io/otel/trace` and `/attribute` (the API), not
  the SDK. `thindeps_test.go` enforces it.
- Walk values yourself. Never use `jcs.Transform`: it rounds integers beyond
  2^53 without complaint (`9007199254740993` becomes `9007199254740992`).
  Never use `json.Marshal` for output: it escapes `<`, `>` and `&`. Use
  `jcs.NumberToJSON` for floats and nothing else from the library.
- Keep integers exact: decode JSON text with `UseNumber()` and range-check the
  number's text, never a `float64`.
- `encoding/json` replaces invalid UTF-8 and unpaired surrogate escapes with
  U+FFFD instead of failing. Refuse both before decoding, or the shared
  `rejected` fixture passes as a real fingerprint. Check each string where it
  is used, not the whole text up front: a bad escape inside a volatile field
  is stripped with the field, as in the other bindings.
- `strings.ToLower` uses simple case mapping: `İ` (U+0130) becomes `i`, where
  Python and JavaScript produce two code points. A key containing U+0130 is
  never volatile.
- A Go stack overflow is fatal, so bound the nesting depth; a cyclic map is
  otherwise a crashed process, not an error. The limit is 1000 levels of JSON
  nesting; Python's recursion limit and JavaScript's stack put theirs at
  roughly 1000 and 10,000, so the exact refusal depth differs by language.
- Structs are refused, `time.Time` included, as Python refuses `datetime` and
  TypeScript refuses `Date`. Callers marshal with `encoding/json` and pass
  `json.RawMessage`; that fingerprints identically to the equivalent map.

## A port is not done when its tests pass

It is done when it reproduces the fixtures **and** someone has run it against a
real agent in that language and looked at the spans.

## Open follow-up

- **TypeScript and Go have run against real agents, with a scripted model.**
  `typescript/examples/vercel-ai/` (Vercel AI SDK) and `go/examples/adk/`
  (Google ADK for Go) label the frameworks' own spans and check where every
  label landed. The fingerprints on those live spans match Python's.
- **Still open: a run with a real model**, which varies its tool arguments
  where a scripted one does not, and a run against OpenAI Agents TS, whose
  spans come through the OpenInference bridge.

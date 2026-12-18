"""OpenAI Agents SDK instrumentor. See design note v2 for the reasoning behind each piece.

Wrap point: AgentRunner.run (Runner.run and Runner.run_sync both reach it).
Everything else is public RunHooks plus one patched, unexported SDK function that is the
single choke point for tool exceptions.
"""

import contextvars
import dataclasses
import difflib
import inspect
import logging
import uuid
from typing import Any, Collection, Dict, List, Optional

import wrapt
from opentelemetry import context as otel_context
from opentelemetry import trace
from opentelemetry.instrumentation.instrumentor import BaseInstrumentor
from opentelemetry.instrumentation.utils import unwrap
from opentelemetry.trace import SpanKind, Status, StatusCode

from agent_reliability_otel_labels import (
    Run, bind_authority, canonical_fp, mark_handoff, mark_retrieval_span, mark_run_end,
    mark_tool_span,
)

from agent_reliability_otel_instrumentation import _bridge
from agent_reliability_otel_instrumentation._classify import error_class, exit_reason_for_exception
from agent_reliability_otel_instrumentation._config import Config

log = logging.getLogger("agent_reliability_otel_instrumentation")

_RUN: "contextvars.ContextVar[Optional[_RunState]]" = contextvars.ContextVar(
    "trustabl_openai_agents_run", default=None
)
_CHOKE_TARGETS = (
    ("agents.tool", "maybe_invoke_function_tool_failure_error_function"),
    ("agents.run_internal.tool_execution", "maybe_invoke_function_tool_failure_error_function"),
)


def default_result_count(output: Any) -> Optional[int]:
    """None -> 0; list/tuple/set -> len; anything else is unknown (no count written)."""
    if output is None:
        return 0
    if isinstance(output, (list, tuple, set, frozenset)):
        return len(output)
    return None


@dataclasses.dataclass
class _ToolRec:
    name: str
    call_id: str
    span: Any
    owned: bool
    step: int
    attempt: int
    args: Any
    rspan: Any = None
    counter: Any = None
    is_retrieval: bool = False
    done: bool = False


class _RunState:
    def __init__(self, inst: "OpenAIAgentsInstrumentor", run: Run, run_span, tracer):
        self.inst, self.cfg = inst, inst._cfg
        self.run, self.run_span, self.tracer = run, run_span, tracer
        self.own_ids = {run_span.get_span_context().span_id}
        self.attempts: Dict[Any, int] = {}
        self.tools: Dict[str, _ToolRec] = {}
        self.agent_spans: List[Any] = []   # (agent_name, span) we created
        self.chat_stack: List[Any] = []
        self.failed: set = set()
        self.error_classes: Dict[str, Optional[str]] = {}
        self.pending_handoff: Optional[str] = None
        self.handoff_bindings: Optional[list] = None
        self.agent_objs: Dict[str, int] = {}
        self.first_agent_seen = False
        self.bridge: Optional[str] = None
        self.max_turns_handled = False
        self.fallback_handled = False
        self.hooks = None

    # -- helpers ---------------------------------------------------------------------
    def new_span(self, name: str, attrs: dict, parent=None):
        cur = trace.get_current_span()
        base = parent or (cur if cur.is_recording() else self.run_span)
        span = self.tracer.start_span(
            name, context=trace.set_span_in_context(base), kind=SpanKind.INTERNAL, attributes=attrs
        )
        self.own_ids.add(span.get_span_context().span_id)
        return span

    def note_bridge(self, cur):
        b = _bridge.bridge_of(cur)
        if b and self.bridge != b:
            self.bridge = b
            if b == "openinference":
                self.inst._warn_once(
                    "openinference",
                    "OpenInference spans do not follow the GenAI conventions the rules read; "
                    "agent_reliability_otel_instrumentation creates its own spans beside them, "
                    "so tool spans are duplicated in the trace.",
                )

    def resolve_bindings(self, name: str) -> list:
        cfg = self.cfg
        if name in cfg.bindings:
            self.inst._matched_bindings.add(name)
            return cfg.bindings[name]
        if cfg.inherit_bindings and self.handoff_bindings:
            return [dataclasses.replace(b, source="inherited") for b in self.handoff_bindings]
        if "*" in cfg.bindings:
            self.inst._matched_bindings.add("*")
            return cfg.bindings["*"]
        return []

    # -- agents ----------------------------------------------------------------------
    def agent_start(self, agent):
        name = getattr(agent, "name", None) or "agent"
        prev = self.agent_objs.setdefault(name, id(agent))
        if prev != id(agent):
            self.inst._warn_once(
                "dupname:" + name,
                f"two different agents share the name {name!r}; bindings and side-effect "
                "lookups are keyed by name, so they cannot be told apart",
            )
        cur = trace.get_current_span()
        self.note_bridge(cur)
        if _bridge.labelable(cur, "invoke_agent", self.own_ids):
            span = cur
        else:
            span = self.new_span(
                f"invoke_agent {name}",
                {"gen_ai.operation.name": "invoke_agent", "gen_ai.agent.name": name},
            )
            self.agent_spans.append((name, span))
        if self.pending_handoff:
            mark_handoff(span, handoff_id=self.pending_handoff)
            self.pending_handoff = None
        blist = self.resolve_bindings(name)
        if blist:
            bind_authority(span, bindings=blist)
            if not self.first_agent_seen:
                bind_authority(self.run_span, bindings=blist)
        self.first_agent_seen = True
        self.handoff_bindings = None
        self.last_bindings = blist

    def end_agent_span(self, agent):
        name = getattr(agent, "name", None)
        for i in range(len(self.agent_spans) - 1, -1, -1):
            if self.agent_spans[i][0] == name:
                self.agent_spans.pop(i)[1].end()
                return

    def handoff(self, from_agent, to_agent):
        self.pending_handoff = uuid.uuid4().hex[:16]
        self.handoff_bindings = list(getattr(self, "last_bindings", []) or [])
        self.end_agent_span(from_agent)

    # -- tools -----------------------------------------------------------------------
    def tool_start(self, context, tool):
        import json
        name = getattr(tool, "name", None)
        if not isinstance(name, str) or not name:
            return
        call_id = getattr(context, "tool_call_id", None) or f"anon-{id(context)}"
        raw = getattr(context, "tool_arguments", None)
        try:
            args = json.loads(raw) if isinstance(raw, str) else raw
        except ValueError:
            args = raw
        try:
            fp = canonical_fp(args)
        except Exception:
            fp = None
        key = (name, fp)
        self.attempts[key] = self.attempts.get(key, 0) + 1
        step = self.run.next_step()

        cur = trace.get_current_span()
        self.note_bridge(cur)
        owned = not _bridge.labelable(cur, "execute_tool", self.own_ids)
        if owned:
            span = self.new_span(
                f"execute_tool {name}",
                {"gen_ai.operation.name": "execute_tool", "gen_ai.tool.name": name},
            )
        else:
            span = cur
        rec = _ToolRec(name, call_id, span, owned, step, self.attempts[key], args)
        if name in self.cfg.retrievals:
            rec.is_retrieval = True
            rec.counter = self.cfg.retrievals[name]
            rec.rspan = self.new_span(
                f"retrieval {name}",
                {"gen_ai.operation.name": "retrieval", "gen_ai.tool.name": name},
                parent=span,
            )
        self.tools[call_id] = rec

    def tool_end(self, context, tool, result):
        call_id = getattr(context, "tool_call_id", None) or f"anon-{id(context)}"
        rec = self.tools.get(call_id)
        if rec is None:
            return
        self.finish_tool(rec, result=result, failed=call_id in self.failed)

    def finish_tool(self, rec: _ToolRec, *, result, failed: bool):
        if rec.done:
            return
        rec.done = True
        mark_tool_span(
            rec.span, args=rec.args, result=result, attempt=rec.attempt,
            side_effect=self.cfg.side_effects.get(rec.name),
            error_class=self.error_classes.get(rec.call_id),
            step_index=rec.step, run_id=self.run.run_id, name=rec.name,
        )
        if rec.rspan is not None:
            if not failed:   # a failed retrieval is not an empty one
                count = self._count(rec, result)
                if count is not None:
                    mark_retrieval_span(rec.rspan, result_count=count,
                                        step_index=rec.step, run_id=self.run.run_id)
            rec.rspan.end()
        if rec.owned:
            if failed:
                rec.span.set_status(Status(StatusCode.ERROR))
            rec.span.end()

    def _count(self, rec, output) -> Optional[int]:
        try:
            n = rec.counter(output) if rec.counter else default_result_count(output)
        except Exception:
            self.inst._warn_once("counter:" + rec.name,
                                 f"retrievals counter for {rec.name!r} raised; no result_count written")
            return None
        if n is None:
            return None
        if isinstance(n, bool) or not isinstance(n, int) or n < 0:
            self.inst._warn_once("counter:" + rec.name,
                                 f"retrievals counter for {rec.name!r} returned {n!r}; "
                                 "expected an int >= 0; no result_count written")
            return None
        return n

    def tool_failed(self, function_tool, context, error, failure_function_is_none: bool):
        call_id = getattr(context, "tool_call_id", None) or f"anon-{id(context)}"
        self.failed.add(call_id)
        self.error_classes[call_id] = error_class(error)
        rec = self.tools.get(call_id)
        if failure_function_is_none and rec is not None:
            # The exception will propagate and on_tool_end will not fire: write here,
            # while the span is still recording.
            self.finish_tool(rec, result=None, failed=True)

    # -- chat ------------------------------------------------------------------------
    def chat_wanted(self) -> bool:
        mode = self.cfg.chat_spans
        if mode != "auto":
            return mode == "always"
        return self.bridge not in _bridge.NO_OWN_CHAT

    def llm_start(self, agent):
        if not self.chat_wanted():
            return
        attrs = {"gen_ai.operation.name": "chat"}
        model = getattr(agent, "model", None)
        if isinstance(model, str):
            attrs["gen_ai.request.model"] = model
        self.chat_stack.append(self.new_span("chat", attrs))

    def llm_end(self):
        if self.chat_stack:
            self.chat_stack.pop().end()

    # -- cleanup ---------------------------------------------------------------------
    def close_all(self):
        for rec in list(self.tools.values()):
            if not rec.done:
                rec.done = True
                if rec.rspan is not None:
                    rec.rspan.end()
                if rec.owned:
                    rec.span.end()
        while self.chat_stack:
            self.chat_stack.pop().end()
        while self.agent_spans:
            self.agent_spans.pop()[1].end()


def _safe(fn):
    """Hooks must never raise into the run."""
    def run(self, *a, **kw):
        try:
            fn(self, *a, **kw)
        except Exception:
            self_inst = getattr(self, "state", None) and self.state.inst
            (self_inst or _FALLBACK)._warn_once("hook:" + fn.__name__,
                                                f"{fn.__name__} failed; continuing", exc=True)
    return run


class _Fallback:
    def _warn_once(self, key, msg, exc=False):
        log.warning(msg, exc_info=exc)


_FALLBACK = _Fallback()


def _make_hooks_classes():
    from agents import RunHooks

    class OurHooks(RunHooks):
        def __init__(self, state):
            self.state = state

        async def on_agent_start(self, context, agent):
            _guard(self, "on_agent_start", lambda: self.state.agent_start(agent))

        async def on_agent_end(self, context, agent, output):
            _guard(self, "on_agent_end", lambda: self.state.end_agent_span(agent))

        async def on_handoff(self, context, from_agent, to_agent):
            _guard(self, "on_handoff", lambda: self.state.handoff(from_agent, to_agent))

        async def on_tool_start(self, context, agent, tool):
            _guard(self, "on_tool_start", lambda: self.state.tool_start(context, tool))

        async def on_tool_end(self, context, agent, tool, result):
            _guard(self, "on_tool_end", lambda: self.state.tool_end(context, tool, result))

        async def on_llm_start(self, context, agent, system_prompt, input_items):
            _guard(self, "on_llm_start", lambda: self.state.llm_start(agent))

        async def on_llm_end(self, context, agent, response):
            _guard(self, "on_llm_end", lambda: self.state.llm_end())

    class Composed(RunHooks):
        """User hooks first, ours second. Ours can never raise into the run."""

        def __init__(self, user, ours):
            self.user, self.ours = user, ours

        async def on_agent_start(self, context, agent):
            await _call(self.user, "on_agent_start", context, agent)
            await self.ours.on_agent_start(context, agent)

        async def on_agent_end(self, context, agent, output):
            await _call(self.user, "on_agent_end", context, agent, output)
            await self.ours.on_agent_end(context, agent, output)

        async def on_handoff(self, context, from_agent, to_agent):
            await _call(self.user, "on_handoff", context=context, from_agent=from_agent,
                        to_agent=to_agent)
            await self.ours.on_handoff(context=context, from_agent=from_agent, to_agent=to_agent)

        async def on_tool_start(self, context, agent, tool):
            await _call(self.user, "on_tool_start", context, agent, tool)
            await self.ours.on_tool_start(context, agent, tool)

        async def on_tool_end(self, context, agent, tool, result):
            await _call(self.user, "on_tool_end", context, agent, tool, result)
            await self.ours.on_tool_end(context, agent, tool, result)

        async def on_llm_start(self, context, agent, system_prompt, input_items):
            await _call(self.user, "on_llm_start", context, agent, system_prompt, input_items)
            await self.ours.on_llm_start(context, agent, system_prompt, input_items)

        async def on_llm_end(self, context, agent, response):
            await _call(self.user, "on_llm_end", context, agent, response)
            await self.ours.on_llm_end(context, agent, response)

    return OurHooks, Composed


def _guard(hooks, name, fn):
    try:
        fn()
    except Exception:
        hooks.state.inst._warn_once("hook:" + name, f"{name} failed; the run continues", exc=True)


async def _call(user, name, *args, **kwargs):
    if user is not None:
        await getattr(user, name)(*args, **kwargs)


def _flagging(handler, state, attr):
    def wrapper(data):
        result = handler(data)
        if inspect.isawaitable(result):
            async def finish():
                value = await result
                if value is not None:
                    setattr(state, attr, True)
                return value
            return finish()
        if result is not None:
            setattr(state, attr, True)
        return result
    return wrapper


class OpenAIAgentsInstrumentor(BaseInstrumentor):
    """Writes the agent-reliability labels for the OpenAI Agents SDK (non-streaming)."""

    def instrumentation_dependencies(self) -> Collection[str]:
        return ("openai-agents >= 0.21.0, < 0.28",)

    # BaseInstrumentor is a singleton; configuration lives on the one instance.
    _cfg: Config = Config()
    _tracer = None
    _warned: set = set()
    _matched_bindings: set = set()
    _first_run_done = False
    degraded = False

    def _warn_once(self, key, msg, exc=False):
        if key in self._warned:
            return
        self._warned.add(key)
        log.warning(msg, exc_info=exc)

    def _instrument(self, **kwargs):
        cfg = Config.build(
            side_effects=kwargs.get("side_effects"),
            retrievals=kwargs.get("retrievals"),
            bindings=kwargs.get("bindings"),
            inherit_bindings=kwargs.get("inherit_bindings", False),
            chat_spans=kwargs.get("chat_spans", "auto"),
            strict=kwargs.get("strict", False),
        )
        import agents.run  # noqa: F401  (fail early if the SDK is absent)

        self._cfg = cfg
        self._warned = set()
        self._matched_bindings = set()
        self._first_run_done = False
        self.degraded = False
        self._tracer = trace.get_tracer(
            _bridge.OWN_SCOPE, tracer_provider=kwargs.get("tracer_provider")
        )
        self._hooks_cls, self._composed_cls = _make_hooks_classes()
        self._wrapped_choke = []

        wrapt.wrap_function_wrapper("agents.run", "AgentRunner.run", self._wrap_run)
        for module, attr in _CHOKE_TARGETS:
            try:
                wrapt.wrap_function_wrapper(module, attr, self._wrap_choke)
                self._wrapped_choke.append((module, attr))
            except (ImportError, AttributeError):
                self.degraded = True
                self._warn_once(
                    "choke:" + module,
                    f"{module}.{attr} not found in this openai-agents version: tool "
                    "error_class will not be written",
                )

    def _uninstrument(self, **kwargs):
        import agents.run
        unwrap(agents.run.AgentRunner, "run")
        import importlib
        for module, attr in self._wrapped_choke:
            unwrap(importlib.import_module(module), attr)
        self._wrapped_choke = []

    # -- tool failure choke point ---------------------------------------------------------
    async def _wrap_choke(self, wrapped, instance, args, kwargs):
        state = _RUN.get()
        if state is not None:
            try:
                from agents.tool import resolve_function_tool_failure_error_function as resolve
                tool, ctx, err = kwargs["function_tool"], kwargs["context"], kwargs["error"]
                try:
                    is_none = resolve(tool, ctx) is None
                except TypeError:
                    is_none = resolve(tool) is None
                state.tool_failed(tool, ctx, err, is_none)
            except Exception:
                self._warn_once("choke-body", "tool failure hook failed; continuing", exc=True)
        return await wrapped(*args, **kwargs)

    # -- the run wrapper -------------------------------------------------------------------
    async def _wrap_run(self, wrapped, instance, args, kwargs):
        outer = _RUN.get()
        starting_agent = args[0] if args else kwargs.get("starting_agent")
        if outer is not None:
            # Nested Runner.run (Agent.as_tool): one Run, one trace. Our hooks still have
            # to be composed in, because as_tool passes hooks=None.
            kwargs["hooks"] = self._composed_cls(kwargs.get("hooks"), outer.hooks)
            return await wrapped(*args, **kwargs)

        self._first_run_checks(starting_agent)
        name = getattr(starting_agent, "name", None) or "agent"
        run_span = self._tracer.start_span(
            f"invoke_agent {name}", kind=SpanKind.INTERNAL,
            attributes={"gen_ai.operation.name": "invoke_agent", "gen_ai.agent.name": name},
        )
        # NEVER gen_ai.agent.invocation.root: nested_root_invocation fires on it.
        run = Run()
        run.mark_start(run_span)
        state = _RunState(self, run, run_span, self._tracer)
        state.hooks = self._hooks_cls(state)
        kwargs["hooks"] = self._composed_cls(kwargs.get("hooks"), state.hooks)
        handlers = kwargs.get("error_handlers")
        if handlers:
            handlers = dict(handlers)
            for key, attr in (("max_turns", "max_turns_handled"),
                              ("model_refusal", "fallback_handled"),
                              ("invalid_final_output", "fallback_handled")):
                if handlers.get(key) is not None:
                    handlers[key] = _flagging(handlers[key], state, attr)
            kwargs["error_handlers"] = handlers

        token = _RUN.set(state)
        ctx_token = otel_context.attach(trace.set_span_in_context(run_span))
        exit_reason: Optional[str] = "error"
        try:
            result = await wrapped(*args, **kwargs)
            if getattr(result, "interruptions", None):
                exit_reason = None          # paused on an approval, not finished (D8)
            elif state.max_turns_handled:
                exit_reason = "max_steps"
            elif state.fallback_handled:
                exit_reason = "error"
            else:
                exit_reason = "final_answer"
            return result
        except BaseException as exc:        # CancelledError is a BaseException
            exit_reason = exit_reason_for_exception(exc)
            raise
        finally:
            try:
                state.close_all()
                if exit_reason is not None:
                    mark_run_end(run_span, exit_reason=exit_reason)
                if exit_reason == "error":
                    run_span.set_status(Status(StatusCode.ERROR))
                self._warn_unused_bindings()
            except Exception:
                self._warn_once("run-end", "run end bookkeeping failed", exc=True)
            finally:
                otel_context.detach(ctx_token)
                _RUN.reset(token)
                run_span.end()

    # -- first-run checks ---------------------------------------------------------------
    def _first_run_checks(self, starting_agent):
        if self._first_run_done:
            return
        self._first_run_done = True
        cfg = self._cfg
        names, uncertain, seen, stack = set(), False, set(), [starting_agent]
        while stack:
            agent = stack.pop()
            if id(agent) in seen:
                continue
            seen.add(id(agent))
            for t in getattr(agent, "tools", None) or []:
                if isinstance(getattr(t, "name", None), str):
                    names.add(t.name)
            if getattr(agent, "mcp_servers", None):
                uncertain = True
            for h in getattr(agent, "handoffs", None) or []:
                if hasattr(h, "tools"):
                    stack.append(h)
                else:
                    uncertain = True        # Handoff objects do not expose their agent
        problems = []
        if not uncertain:
            for label, mapping in (("side_effects", cfg.side_effects),
                                   ("retrievals", cfg.retrievals)):
                for key in mapping:
                    if key not in names:
                        near = difflib.get_close_matches(key, sorted(names), n=1, cutoff=0.6)
                        hint = f" (did you mean {near[0]!r}?)" if near else ""
                        problems.append(f"{label} key {key!r} matches no tool reachable from "
                                        f"agent {getattr(starting_agent, 'name', '?')!r}{hint}")
        for msg in problems:
            if cfg.strict:
                raise ValueError(msg)
            log.warning(msg)
        for n in sorted(names - set(cfg.side_effects)):
            log.info("tool %r has no side_effects entry; trustabl.tool.side_effect left unset", n)

    def _warn_unused_bindings(self):
        unused = set(self._cfg.bindings) - self._matched_bindings - {"*"}
        if unused and not getattr(self, "_unused_reported", False):
            self._unused_reported = True
            log.warning("bindings entries never matched an activated agent: %s", sorted(unused))

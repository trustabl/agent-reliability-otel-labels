"""Shared scenario builders. Everything runs on agents.testing.ScriptedModel: no key, no network."""

import asyncio
import json
from typing import Any

from agents import Agent, Runner, function_tool
from agents.testing import ScriptedModel, assistant_message, function_call
from opentelemetry import context as otel_context
from opentelemetry import trace
from agents.tracing import TracingProcessor
from agents.tracing.span_data import AgentSpanData, FunctionSpanData, GenerationSpanData, ResponseSpanData

OP = "gen_ai.operation.name"


def call(tool, args=None, cid="c1"):
    return [function_call(tool, args if args is not None else {"q": "x"}, call_id=cid)]


def say(text="done"):
    return [assistant_message(text)]


def agent(steps, tools=(), name="agent", emit_traces=False, **kw):
    return Agent(name=name, model=ScriptedModel(list(steps), emit_traces=emit_traces),
                 tools=list(tools), **kw)


def run(agent_, text="hi", **kw):
    return asyncio.run(Runner.run(agent_, text, **kw))


def ops(exporter, op):
    return [s for s in exporter.get_finished_spans() if s.attributes.get(OP) == op]


def run_spans(exporter):
    return [s for s in exporter.get_finished_spans() if "trustabl.run_id" in s.attributes
            and s.attributes.get(OP) == "invoke_agent"]


def exit_reason(exporter):
    spans = run_spans(exporter)
    assert len(spans) == 1, [s.name for s in spans]
    return spans[0].attributes.get("trustabl.exit_reason")


def events(span, name="trustabl.policy.binding"):
    return [e for e in span.events if e.name == name]


@function_tool
def search(q: str) -> list:
    return ["a", "b"]


class FakeBridge(TracingProcessor):
    """A stand-in for a third-party bridge: turns SDK trace spans into OTel spans whose shape
    matches the probes in design note v2 appendix B, and makes them current for the hooks.

    style="openllmetry": `<n>.agent`, `<n>.tool`, `openai.response` (chat)
    style="openlit":     bare `invoke_agent`, `execute_tool <n>`, no chat spans
    """

    SCOPES = {"openllmetry": "opentelemetry.instrumentation.openai_agents",
              "openlit": "openlit.instrumentation.openai_agents"}

    def __init__(self, provider, style):
        self.style = style
        self.tracer = provider.get_tracer(self.SCOPES[style])
        self.live = {}

    def _shape(self, data):
        if isinstance(data, AgentSpanData):
            return (f"{data.name}.agent" if self.style == "openllmetry" else "invoke_agent",
                    "invoke_agent", {"gen_ai.agent.name": data.name})
        if isinstance(data, FunctionSpanData):
            return (f"{data.name}.tool" if self.style == "openllmetry" else f"execute_tool {data.name}",
                    "execute_tool", {"gen_ai.tool.name": data.name})
        if isinstance(data, (GenerationSpanData, ResponseSpanData)) and self.style == "openllmetry":
            return ("openai.response", "chat", {})
        return None

    def on_trace_start(self, trace_):
        pass

    def on_trace_end(self, trace_):
        pass

    def on_span_start(self, span):
        shape = self._shape(span.span_data)
        if shape is None:
            return
        name, op, extra = shape
        s = self.tracer.start_span(name, attributes={OP: op, **extra})
        token = otel_context.attach(trace.set_span_in_context(s))
        self.live[span.span_id] = (s, token)

    def on_span_end(self, span):
        entry = self.live.pop(span.span_id, None)
        if entry:
            s, token = entry
            try:
                otel_context.detach(token)
            except Exception:
                pass
            s.end()

    def shutdown(self):
        pass

    def force_flush(self):
        pass

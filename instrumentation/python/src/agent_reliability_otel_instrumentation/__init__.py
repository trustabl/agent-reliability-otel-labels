"""Runtime instrumentors that write the agent-reliability process labels.

    from agent_reliability_otel_instrumentation import instrument
    instrument("openai_agents", side_effects={"book_flight": "irreversible"})
"""

from agent_reliability_otel_instrumentation.openai_agents import OpenAIAgentsInstrumentor

__version__ = "0.1.0.dev0"
__all__ = ["OpenAIAgentsInstrumentor", "instrument", "uninstrument"]

_FRAMEWORKS = {"openai_agents": OpenAIAgentsInstrumentor}


def _cls(framework):
    try:
        return _FRAMEWORKS[framework]
    except KeyError:
        raise ValueError(
            f"unknown framework {framework!r}; supported: {sorted(_FRAMEWORKS)}"
        ) from None


def instrument(framework: str, **kwargs):
    """Convenience for OpenAIAgentsInstrumentor().instrument(**kwargs)."""
    return _cls(framework)().instrument(**kwargs)


def uninstrument(framework: str):
    return _cls(framework)().uninstrument()

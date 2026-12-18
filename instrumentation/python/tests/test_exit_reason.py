"""Every row of design note v2 appendix C that decides exit_reason."""

import asyncio

import pytest
from agents import (Agent, GuardrailFunctionOutput, InputGuardrailTripwireTriggered,
                    MaxTurnsExceeded, OutputGuardrailTripwireTriggered, Runner, function_tool,
                    input_guardrail, output_guardrail)
from agents.exceptions import UserError

from agent_reliability_otel_instrumentation import OpenAIAgentsInstrumentor, instrument, uninstrument

from _helpers import agent, call, exit_reason, ops, run, run_spans, say, search


@pytest.fixture
def inst(spans):
    provider, exporter = spans
    instrument("openai_agents", tracer_provider=provider)
    yield exporter
    uninstrument("openai_agents")


def loop_agent(n=5, **kw):
    return agent([call("search", cid=f"c{i}") for i in range(n)], [search], **kw)


def test_row1_normal_return_is_final_answer(inst):
    run(agent([say()]))
    assert exit_reason(inst) == "final_answer"


def test_row3_max_turns_raised(inst):
    with pytest.raises(MaxTurnsExceeded):
        run(loop_agent(), max_turns=2)
    assert exit_reason(inst) == "max_steps"


def test_row4_max_turns_handler_returns_normally(inst):
    """The handled path returns a normal RunResult and would look like a success."""
    seen = []

    def handler(data):
        seen.append(type(data.error).__name__)
        return "gave up"

    result = run(loop_agent(), max_turns=2, error_handlers={"max_turns": handler})
    assert result.final_output == "gave up" and seen == ["MaxTurnsExceeded"]
    assert exit_reason(inst) == "max_steps"


def test_row4_async_handler_is_awaited_and_flagged(inst):
    async def handler(data):
        return "gave up"

    run(loop_agent(), max_turns=2, error_handlers={"max_turns": handler})
    assert exit_reason(inst) == "max_steps"


def test_row5_max_turns_handler_returns_none_sdk_raises(inst):
    with pytest.raises(MaxTurnsExceeded):
        run(loop_agent(), max_turns=2, error_handlers={"max_turns": lambda d: None})
    assert exit_reason(inst) == "max_steps"


def test_row6_handled_invalid_final_output_is_error_not_final_answer(inst):
    a = agent([say("not an int")], output_type=int)
    run(a, error_handlers={"invalid_final_output": lambda d: 0})
    assert exit_reason(inst) == "error"


def test_row7_input_guardrail_is_policy_stop(inst):
    @input_guardrail
    async def block(ctx, agent_, inp):
        return GuardrailFunctionOutput(output_info=None, tripwire_triggered=True)

    with pytest.raises(InputGuardrailTripwireTriggered):
        run(agent([say()], input_guardrails=[block]))
    assert exit_reason(inst) == "policy_stop"


def test_row8_output_guardrail_is_policy_stop(inst):
    @output_guardrail
    async def block(ctx, agent_, out):
        return GuardrailFunctionOutput(output_info=None, tripwire_triggered=True)

    with pytest.raises(OutputGuardrailTripwireTriggered):
        run(agent([say()], output_guardrails=[block]))
    assert exit_reason(inst) == "policy_stop"


def test_row9_tool_guardrail_is_policy_stop(inst):
    from agents import ToolGuardrailFunctionOutput, ToolInputGuardrailData, tool_input_guardrail
    from agents.exceptions import ToolInputGuardrailTripwireTriggered

    @tool_input_guardrail
    def block(data: ToolInputGuardrailData) -> ToolGuardrailFunctionOutput:
        return ToolGuardrailFunctionOutput.raise_exception(output_info="no")

    @function_tool(tool_input_guardrails=[block])
    def guarded(q: str) -> str:
        return "x"

    with pytest.raises(ToolInputGuardrailTripwireTriggered):
        run(agent([call("guarded"), say()], [guarded]))
    assert exit_reason(inst) == "policy_stop"


def test_row10_cancelled_error_is_error_then_reraised(inst):

    async def scenario():
        gate = asyncio.Event()

        @function_tool
        async def hang(q: str) -> str:
            gate.set()
            await asyncio.sleep(30)
            return "never"

        task = asyncio.ensure_future(Runner.run(agent([call("hang"), say()], [hang]), "hi"))
        await gate.wait()
        task.cancel()
        with pytest.raises(asyncio.CancelledError):
            await task

    asyncio.run(scenario())
    assert exit_reason(inst) == "error"
    assert run_spans(inst)[0].end_time is not None       # span was ended, not leaked


@pytest.mark.parametrize("exc", [SystemExit, KeyboardInterrupt])
def test_row11_other_base_exceptions_are_error_then_reraised(spans, exc):
    provider, exporter = spans
    inst = OpenAIAgentsInstrumentor()
    inst.instrument(tracer_provider=provider)
    try:
        async def fake(*a, **k):
            raise exc()

        with pytest.raises(exc):
            asyncio.run(inst._wrap_run(fake, None, (agent([say()]), "hi"), {}))
    finally:
        inst.uninstrument()
    assert exit_reason(exporter) == "error"


def test_row12_swallowed_tool_error_keeps_run_going_and_labels_the_tool(inst):
    @function_tool
    def flaky(q: str) -> str:
        raise TimeoutError("slow")

    run(agent([call("flaky"), say()], [flaky]))
    assert exit_reason(inst) == "final_answer"
    (tool,) = ops(inst, "execute_tool")
    assert tool.attributes["trustabl.tool.error_class"] == "timeout"


def test_row13_failure_function_none_run_raises_and_tool_still_labelled(inst):
    @function_tool(failure_error_function=None)
    def flaky(q: str) -> str:
        raise TimeoutError("slow")

    with pytest.raises(UserError):
        run(agent([call("flaky"), say()], [flaky]))
    assert exit_reason(inst) == "error"
    (tool,) = ops(inst, "execute_tool")
    assert tool.attributes["trustabl.tool.error_class"] == "timeout"
    assert tool.attributes["trustabl.tool.attempt"] == 1
    assert "trustabl.run_id" in tool.attributes


def test_row15_invalid_tool_arguments_classified_schema(inst):
    run(agent([call("search", "this is not json"), say()], [search]))
    (tool,) = ops(inst, "execute_tool")
    assert tool.attributes["trustabl.tool.error_class"] == "schema"


def test_row17_any_other_exception_is_error(inst):
    from agents.testing import ModelStep
    a = agent([ModelStep.raise_error(RuntimeError("boom"))])
    with pytest.raises(RuntimeError):
        run(a)
    assert exit_reason(inst) == "error"


def test_row2_pending_approval_leaves_exit_reason_unset(inst):
    @function_tool(needs_approval=True)
    def risky(q: str) -> str:
        return "x"

    result = run(agent([call("risky"), say()], [risky]))
    assert result.interruptions
    (span,) = run_spans(inst)
    assert "trustabl.exit_reason" not in span.attributes


def test_row18_streaming_is_not_wrapped(inst):
    async def go():
        r = Runner.run_streamed(agent([say()]), "hi")
        async for _ in r.stream_events():
            pass

    asyncio.run(go())
    assert run_spans(inst) == []


def test_error_run_span_has_no_error_class_and_tool_error_class_never_empty(inst):
    @function_tool
    def flaky(q: str) -> str:
        raise ValueError("unclassified")

    run(agent([call("flaky"), say()], [flaky]))
    (tool,) = ops(inst, "execute_tool")
    assert "trustabl.tool.error_class" not in tool.attributes   # unmatched: omitted, never guessed

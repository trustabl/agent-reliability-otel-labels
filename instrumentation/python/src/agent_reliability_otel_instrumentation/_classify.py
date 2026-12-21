"""error_class and exit_reason classification. Anything unmatched is omitted, never guessed."""

import asyncio
from typing import Optional


def _status_code(exc: BaseException) -> Optional[int]:
    for obj in (exc, getattr(exc, "response", None)):
        code = getattr(obj, "status_code", None)
        if isinstance(code, int) and not isinstance(code, bool):
            return code
    return None


def error_class(exc: BaseException) -> Optional[str]:
    """Map a tool exception to the trustabl.tool.error_class enum, or None. Never 'empty'."""
    if isinstance(exc, asyncio.CancelledError):
        return None
    mro_names = [c.__name__ for c in type(exc).__mro__]
    if (isinstance(exc, TimeoutError) or "ToolTimeoutError" in mro_names
            or "ModelTimeoutError" in mro_names
            or any(n.endswith(("Timeout", "TimeoutException", "TimeoutError")) for n in mro_names)):
        return "timeout"
    if "ModelBehaviorError" in mro_names or "ValidationError" in mro_names:
        return "schema"
    status = _status_code(exc)
    if isinstance(exc, PermissionError) or status in (401, 403):
        return "auth"
    if status is not None and 400 <= status <= 499:
        return "4xx"
    if status is not None and 500 <= status <= 599:
        return "5xx"
    return None


_POLICY_STOP = {
    "InputGuardrailTripwireTriggered",
    "OutputGuardrailTripwireTriggered",
    "ToolInputGuardrailTripwireTriggered",
    "ToolOutputGuardrailTripwireTriggered",
}


def exit_reason_for_exception(exc: BaseException) -> str:
    """The exit_reason for a run that raised. CancelledError and everything else -> error."""
    names = {c.__name__ for c in type(exc).__mro__}
    if "MaxTurnsExceeded" in names:
        return "max_steps"
    if names & _POLICY_STOP:
        return "policy_stop"
    return "error"

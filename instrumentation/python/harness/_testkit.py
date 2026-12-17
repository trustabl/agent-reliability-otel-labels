"""Re-use the #2 test builders (ScriptedModel scenarios, FakeBridge) instead of copying them."""

import sys
from pathlib import Path

_TESTS = str(Path(__file__).resolve().parents[1] / "tests")
if _TESTS not in sys.path:
    sys.path.append(_TESTS)

from _helpers import FakeBridge, agent, call, run, say, search  # noqa: E402,F401

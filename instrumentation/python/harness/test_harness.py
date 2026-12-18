"""`pytest harness/`: one test per scenario. Needs chdb==4.5.1 and the rules repo (TRUSTABL_RULES_REPO)."""

import pytest

from . import scenarios as sc
from .runner import run_bridge, run_core


@pytest.mark.parametrize("s", sc.CORE, ids=lambda s: f"{s.rule}-{'fires' if s.fires else 'clean'}")
def test_core(s):
    r = run_core(s)
    assert r.ok, f"{r.rule} / {r.scenario}: expected {r.expected}, got {r.actual}"


@pytest.mark.parametrize("b", sc.BRIDGE, ids=lambda b: b[0])
def test_bridge(b):
    r = run_bridge(*b)
    assert r.ok, "\n".join(r.detail)

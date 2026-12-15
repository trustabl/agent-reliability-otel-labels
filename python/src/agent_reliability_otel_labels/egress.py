"""Egress TLS posture on the client span of a model or tool request.

Repeat calls on one span keep the weakest posture, and a verified call
followed by one with verification off on the same span is recorded as a
downgrade even when the caller didn't say so: that retry is the nanobot bug.
A switch to plain HTTP is a different URL and is not detected. Enums only: no
host, URL or certificate data.
"""

from agent_reliability_otel_labels import keys
from agent_reliability_otel_labels.spans import _existing, _unusable

#: Strongest first. not_tls is weakest: nothing was encrypted at all.
_STRENGTH = {"full": 3, "custom_ca": 2, "off": 1, "not_tls": 0}
_VERIFIED = frozenset({"full", "custom_ca"})


def _check(name, value, allowed):
    if not isinstance(value, str) or value not in allowed:
        raise ValueError(f"egress tls {name} must be one of {sorted(allowed)}, got {value!r}")


def mark_egress_tls(span, *, verify, downgrade="none") -> None:
    """Record the TLS posture of the connection that carried this request.

    Pass downgrade="retry_unverified" when the unverified retry is a separate
    span; within one span the helper detects it. downgrade=None means "none".
    An invalid value, or a verified verify ("full", "custom_ca") with
    downgrade="retry_unverified", raises ValueError and writes nothing.

    A second call on the same span keeps the weakest posture (full >
    custom_ca > off > not_tls). If the span's posture so far is verified
    ("full"/"custom_ca") and this call is "off", tls_downgrade becomes
    "retry_unverified". The span keeps no call history, so once an unverified
    posture is recorded a later "off" is not a new downgrade (full, not_tls,
    off ends "not_tls" / "none"). A later "not_tls" is a different URL and is
    not detected. "retry_unverified" never goes back to "none" on one span. A
    span whose attributes cannot be read has nothing to merge with, so each
    call is written as given.
    """
    if _unusable(span):
        return
    if downgrade is None:
        downgrade = "none"
    _check("verify", verify, keys.EGRESS_TLS_VERIFIES)
    _check("downgrade", downgrade, keys.EGRESS_TLS_DOWNGRADES)
    if verify in _VERIFIED and downgrade == "retry_unverified":
        raise ValueError(
            f"egress tls downgrade 'retry_unverified' needs an unverified connection, got verify {verify!r}"
        )

    earlier = _existing(span, keys.EGRESS_TLS_VERIFY)
    if isinstance(earlier, str) and earlier in _STRENGTH:
        if earlier in _VERIFIED and verify == "off":
            downgrade = "retry_unverified"
        if _STRENGTH[earlier] < _STRENGTH[verify]:
            verify = earlier
    if _existing(span, keys.EGRESS_TLS_DOWNGRADE) == "retry_unverified":
        downgrade = "retry_unverified"  # never goes back to none on one span
    span.set_attributes({keys.EGRESS_TLS_VERIFY: verify, keys.EGRESS_TLS_DOWNGRADE: downgrade})

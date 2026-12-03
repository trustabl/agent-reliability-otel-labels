"""Input checks shared by the batch A label helpers (containment, sandbox, drift, fleet).

Every check raises ValueError. The helpers run them only after confirming there is a usable
span, and before writing anything, so a rejected call leaves the span untouched.
"""

import re

_AGENT_ID = re.compile(r"^\S{1,128}$")
_TOKEN = re.compile(r"^[A-Za-z0-9._:-]{1,64}$")
_VERSION = re.compile(r"^[A-Za-z0-9._-]{1,64}$")
_SHA256 = re.compile(r"^[0-9a-f]{64}$")
_REF = re.compile(r"^[A-Za-z0-9_-]{1,64}$")


def check_enum(label, value, allowed):
    if value not in allowed:
        raise ValueError(f"{label} must be one of {sorted(allowed)}, got {value!r}")


def check_bool(label, value):
    if not isinstance(value, bool):
        raise ValueError(f"{label} must be a bool, got {value!r}")


def check_count(label, value, minimum):
    if isinstance(value, bool) or not isinstance(value, int) or value < minimum:
        raise ValueError(f"{label} must be an integer >= {minimum}, got {value!r}")


def _check_str(label, value, pattern, what):
    if not isinstance(value, str) or not pattern.fullmatch(value):
        raise ValueError(f"{label} must be {what}, got {value!r}")


def check_agent_id(value):
    _check_str("agent_id", value, _AGENT_ID, "a non-empty id without whitespace (128 chars max)")


def check_token(label, value):
    _check_str(label, value, _TOKEN, "an id token [A-Za-z0-9._:-], 1 to 64 characters")


def check_version(label, value):
    _check_str(label, value, _VERSION, "a version token [A-Za-z0-9._-], 1 to 64 characters")


def check_sha256(label, value):
    _check_str(label, value, _SHA256, "64 lowercase hex characters (a sha256)")


def check_correlation(label, value):
    """'class+multi-identity', or 'file:<ref>' / 'host:<ref>' with <ref> an id or hash token."""
    if value == "class+multi-identity":
        return
    kind, sep, ref = value.partition(":") if isinstance(value, str) else ("", "", "")
    if not sep or kind not in ("file", "host") or not _REF.fullmatch(ref):
        raise ValueError(
            f"{label} must be 'class+multi-identity' or 'file:<ref>' / 'host:<ref>' with <ref> an "
            f"id or hash token (never a path or host name), got {value!r}")

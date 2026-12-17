"""Validation of the developer-supplied inputs. Everything here fails at instrument()."""

import json
import os
from dataclasses import dataclass, field
from typing import Any, Callable, Dict, List, Optional

from agent_reliability_otel_labels import Binding, keys

CHAT_SPAN_MODES = ("auto", "always", "never")
SIDE_EFFECTS_FILE_VERSION = 1


def _name_key(key: Any, what: str) -> str:
    if not isinstance(key, str) or not key:
        raise ValueError(f"{what} keys must be non-empty strings, got {key!r}")
    return key


def load_side_effects(source: Any) -> Dict[str, str]:
    """A dict of tool name -> effect, or a path to the JSON file format of design note v2 section 5."""
    if source is None:
        return {}
    if isinstance(source, (str, os.PathLike)):
        try:
            with open(source, "r", encoding="utf-8") as fh:
                doc = json.load(fh)
        except (OSError, ValueError) as exc:
            raise ValueError(f"cannot read side_effects file {os.fspath(source)!r}: {exc}") from exc
        if not isinstance(doc, dict) or doc.get("version") != SIDE_EFFECTS_FILE_VERSION:
            raise ValueError(
                f"side_effects file {os.fspath(source)!r}: expected an object with "
                f"\"version\": {SIDE_EFFECTS_FILE_VERSION}"
            )
        tools = doc.get("tools")
        if not isinstance(tools, dict):
            raise ValueError(f"side_effects file {os.fspath(source)!r}: \"tools\" must be an object")
        source = tools
    if not isinstance(source, dict):
        raise ValueError("side_effects must be a dict of tool name to effect, or a path to a JSON file")
    out: Dict[str, str] = {}
    for tool, effect in source.items():
        _name_key(tool, "side_effects")
        if effect not in keys.SIDE_EFFECTS:
            raise ValueError(
                f"side_effects[{tool!r}] must be one of {sorted(keys.SIDE_EFFECTS)}, got {effect!r}"
            )
        out[tool] = effect
    return out


def load_retrievals(source: Any) -> Dict[str, Optional[Callable[[Any], Any]]]:
    if source is None:
        return {}
    if isinstance(source, (list, tuple, set, frozenset)):
        source = {name: None for name in source}
    if not isinstance(source, dict):
        raise ValueError("retrievals must be a list of tool names or a dict of tool name to counter")
    out = {}
    for tool, counter in source.items():
        _name_key(tool, "retrievals")
        if counter is not None and not callable(counter):
            raise ValueError(f"retrievals[{tool!r}] must be None or a callable, got {counter!r}")
        out[tool] = counter
    return out


def load_bindings(source: Any) -> Dict[str, List[Binding]]:
    """Key = agent name (an Agent instance is resolved to .name); '*' = default."""
    if source is None:
        return {}
    if not isinstance(source, dict):
        raise ValueError("bindings must be a dict of agent name to a list of Binding")
    out: Dict[str, List[Binding]] = {}
    for agent, items in source.items():
        name = agent if isinstance(agent, str) else getattr(agent, "name", None)
        name = _name_key(name, "bindings")
        if isinstance(items, Binding) or not isinstance(items, (list, tuple)):
            raise ValueError(f"bindings[{name!r}] must be a list of Binding")
        for b in items:
            if not isinstance(b, Binding):
                raise ValueError(f"bindings[{name!r}] contains {b!r}, which is not a Binding")
            b.validate()
        out[name] = list(items)
    return out


@dataclass
class Config:
    side_effects: Dict[str, str] = field(default_factory=dict)
    retrievals: Dict[str, Optional[Callable[[Any], Any]]] = field(default_factory=dict)
    bindings: Dict[str, List[Binding]] = field(default_factory=dict)
    inherit_bindings: bool = False
    chat_spans: str = "auto"
    strict: bool = False

    @classmethod
    def build(cls, *, side_effects=None, retrievals=None, bindings=None,
              inherit_bindings=False, chat_spans="auto", strict=False) -> "Config":
        if chat_spans not in CHAT_SPAN_MODES:
            raise ValueError(f"chat_spans must be one of {list(CHAT_SPAN_MODES)}, got {chat_spans!r}")
        return cls(
            side_effects=load_side_effects(side_effects),
            retrievals=load_retrievals(retrievals),
            bindings=load_bindings(bindings),
            inherit_bindings=bool(inherit_bindings),
            chat_spans=chat_spans,
            strict=bool(strict),
        )

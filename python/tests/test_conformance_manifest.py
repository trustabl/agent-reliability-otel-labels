"""Every language binding must emit the same key names.

The manifest at the repository root is the shared source of truth the Python,
TypeScript and Go implementations each check themselves against. Without it,
three ports drift and a consumer sees three vocabularies for one profile.
"""

import json
import pathlib

from agent_reliability_otel_labels import keys

MANIFEST = pathlib.Path(__file__).resolve().parents[2] / "spec" / "keys.json"


def _manifest():
    return json.loads(MANIFEST.read_text())


def test_manifest_exists():
    assert MANIFEST.is_file(), f"missing shared key manifest at {MANIFEST}"


def test_every_manifest_attribute_is_defined_in_python():
    defined = {v for k, v in vars(keys).items()
               if isinstance(v, str) and not k.startswith("_")}
    missing = set(_manifest()["attributes"]) - defined
    assert not missing, f"Python is missing manifest keys: {sorted(missing)}"


def test_python_defines_no_attribute_the_manifest_does_not_name():
    """Inventing a key in one binding is how the three ports diverge. A new key
    is a spec revision first, then a manifest entry, then code."""
    declared = set(_manifest()["attributes"]) | set(_manifest()["event_attributes"])
    declared |= set(_manifest()["events"].values())
    defined = {v for k, v in vars(keys).items()
               if isinstance(v, str) and v.startswith("trustabl.")}
    extra = defined - declared
    assert not extra, f"Python defines keys absent from the manifest: {sorted(extra)}"


def test_enums_match_the_manifest():
    m = _manifest()["enums"]
    assert set(m["side_effect"]) == set(keys.SIDE_EFFECTS)
    assert set(m["error_class"]) == set(keys.ERROR_CLASSES)
    assert set(m["exit_reason"]) == set(keys.EXIT_REASONS)
    assert set(m["binding_type"]) == set(keys.BINDING_TYPES)
    assert set(m["binding_source"]) == set(keys.BINDING_SOURCES)
    assert set(m["cot_mode"]) == set(keys.COT_MODES)
    assert set(m["constraint_decision"]) == set(keys.CONSTRAINT_DECISIONS)
    assert set(m["constraint_kind"]) == set(keys.CONSTRAINT_KINDS)
    assert set(m["constraint_reason_code"]) == set(keys.CONSTRAINT_REASON_CODES)
    assert set(m["constraint_data_class"]) == set(keys.CONSTRAINT_DATA_CLASSES)
    assert set(m["render_surface"]) == set(keys.RENDER_SURFACES)
    assert set(m["render_origin"]) == set(keys.RENDER_ORIGINS)
    assert set(m["render_mode"]) == set(keys.RENDER_MODES)
    assert set(m["render_link_scheme"]) == set(keys.RENDER_LINK_SCHEMES)
    assert set(m["render_renderer_privilege"]) == set(keys.RENDER_RENDERER_PRIVILEGES)
    assert set(m["template_eval_input_origin"]) == set(keys.TEMPLATE_EVAL_INPUT_ORIGINS)
    assert set(m["template_eval_renderer"]) == set(keys.TEMPLATE_EVAL_RENDERERS)
    assert set(m["egress_tls_verify"]) == set(keys.EGRESS_TLS_VERIFIES)
    assert set(m["egress_tls_downgrade"]) == set(keys.EGRESS_TLS_DOWNGRADES)
    assert set(m["trace_context_hop"]) == set(keys.TRACE_CONTEXT_HOPS)
    assert set(m["trace_context_carrier"]) == set(keys.TRACE_CONTEXT_CARRIERS)
    assert set(m["agent_handoff_medium"]) == set(keys.AGENT_HANDOFF_MEDIUMS)
    assert set(m["agent_handoff_mapper"]) == set(keys.AGENT_HANDOFF_MAPPERS)
    assert set(m["agent_handoff_target_guard"]) == set(keys.AGENT_HANDOFF_TARGET_GUARDS)


def test_the_token_key_we_may_fill_is_the_one_the_manifest_names():
    assert keys.GEN_AI_REASONING_TOKENS in _manifest()["gen_ai_filled_if_absent"]["keys"]


def test_the_profile_is_at_1_4():
    assert _manifest()["profile_version"] == "1.4.0"


def test_the_render_event_is_named_in_the_manifest():
    m = _manifest()
    assert m["events"]["render"] == keys.RENDER_EVENT
    assert {keys.RENDER_SURFACE, keys.RENDER_ORIGIN, keys.RENDER_MODE,
            keys.RENDER_LINK_SCHEME, keys.RENDER_RENDERER_PRIVILEGE} <= set(m["event_attributes"])

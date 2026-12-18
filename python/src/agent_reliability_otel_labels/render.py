"""Render events: how the host showed model, agent or tool output to a person.

One EVENT per display, never span attributes: a reply can be shown while
streaming, when final and again on reload, and those displays can differ. Only
labels are recorded, never the reply text or the link itself.
"""

from agent_reliability_otel_labels import keys
from agent_reliability_otel_labels.spans import _unusable

_RENDER_VALUES = (
    ("surface", keys.RENDER_SURFACE, keys.RENDER_SURFACES),
    ("origin", keys.RENDER_ORIGIN, keys.RENDER_ORIGINS),
    ("mode", keys.RENDER_MODE, keys.RENDER_MODES),
    ("link_scheme", keys.RENDER_LINK_SCHEME, keys.RENDER_LINK_SCHEMES),
    ("renderer_privilege", keys.RENDER_RENDERER_PRIVILEGE, keys.RENDER_RENDERER_PRIVILEGES),
)


def mark_render(span, *, surface, origin, mode, link_scheme=None,
                renderer_privilege=None) -> None:
    """Record one display of model, agent or tool output on the host's span.

    link_scheme says whether links in this display were made clickable after a
    scheme check ('allowlisted'), without one ('unchecked'), or shown inert
    ('none'), on any surface; leave it out when unknown. Write one event per
    display: a stream is one display, not one per chunk. renderer_privilege is
    left out when unknown to the caller. An invalid value, including "" or a
    non-string, raises ValueError and writes nothing.
    """
    if _unusable(span):
        return
    given = {"surface": surface, "origin": origin, "mode": mode,
             "link_scheme": link_scheme, "renderer_privilege": renderer_privilege}
    attrs = {}
    for name, key, allowed in _RENDER_VALUES:
        value = given[name]
        if value is None and name in ("link_scheme", "renderer_privilege"):
            continue
        if not isinstance(value, str) or value not in allowed:
            raise ValueError(
                f"render {name.replace('_', ' ')} must be one of {sorted(allowed)}, got {value!r}"
            )
        attrs[key] = value
    span.add_event(keys.RENDER_EVENT, attrs)

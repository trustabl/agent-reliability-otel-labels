/**
 * Render events: how the host showed model, agent or tool output to a person.
 *
 * One EVENT per display, never span attributes: a reply can be shown while
 * streaming, when final and again on reload, and those displays can differ.
 * Only labels are recorded, never the reply text or the link itself.
 */

import type { Attributes, Span } from "@opentelemetry/api";

import {
  RENDER_EVENT, RENDER_LINK_SCHEME, RENDER_LINK_SCHEMES, RENDER_MODE, RENDER_MODES,
  RENDER_ORIGIN, RENDER_ORIGINS, RENDER_RENDERER_PRIVILEGE, RENDER_RENDERER_PRIVILEGES,
  RENDER_SURFACE, RENDER_SURFACES,
  type RenderLinkScheme, type RenderMode, type RenderOrigin, type RendererPrivilege, type RenderSurface,
} from "./keys.js";
import { checkEnum, isUnusable } from "./spans.js";

/** One display. linkScheme is for a displayed link; leave it out when nothing shown is a link. */
export interface Render {
  readonly surface: RenderSurface;
  readonly origin: RenderOrigin;
  readonly mode: RenderMode;
  readonly linkScheme?: RenderLinkScheme;
  readonly rendererPrivilege?: RendererPrivilege;
}

/** Record one display on the host's span. An invalid value throws and writes nothing. */
export function markRender(span: Span | undefined, render: Render): void {
  if (isUnusable(span)) return;
  checkEnum("render surface", render.surface, RENDER_SURFACES);
  checkEnum("render origin", render.origin, RENDER_ORIGINS);
  checkEnum("render mode", render.mode, RENDER_MODES);
  const attrs: Attributes = {
    [RENDER_SURFACE]: render.surface,
    [RENDER_ORIGIN]: render.origin,
    [RENDER_MODE]: render.mode,
  };
  if (render.linkScheme != null) {
    checkEnum("render link scheme", render.linkScheme, RENDER_LINK_SCHEMES);
    attrs[RENDER_LINK_SCHEME] = render.linkScheme;
  }
  if (render.rendererPrivilege != null) {
    checkEnum("render renderer privilege", render.rendererPrivilege, RENDER_RENDERER_PRIVILEGES);
    attrs[RENDER_RENDERER_PRIVILEGE] = render.rendererPrivilege;
  }
  span.addEvent(RENDER_EVENT, attrs);
}

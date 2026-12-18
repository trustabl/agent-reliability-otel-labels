package otellabels

// Render events: how the host showed model, agent or tool output to a person.
//
// One EVENT per display, never span attributes: a reply can be shown while
// streaming, when final and again on reload, and those displays can differ.
// Only labels are recorded, never the reply text or the link itself.

import (
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// Render is one display. LinkScheme is for a displayed link; leave it empty
// when nothing shown is a link. An empty RendererPrivilege is left out.
type Render struct {
	Surface           RenderSurface
	Origin            RenderOrigin
	Mode              RenderMode
	LinkScheme        RenderLinkScheme
	RendererPrivilege RendererPrivilege
}

// MarkRender records one display on the host's span. An invalid value
// returns an error and writes nothing.
func MarkRender(span trace.Span, r Render) error {
	if unusable(span) {
		return nil
	}
	if err := checkEnum("render surface", r.Surface, renderSurfaces); err != nil {
		return err
	}
	if err := checkEnum("render origin", r.Origin, renderOrigins); err != nil {
		return err
	}
	if err := checkEnum("render mode", r.Mode, renderModes); err != nil {
		return err
	}
	kv := []attribute.KeyValue{
		attribute.String(KeyRenderSurface, string(r.Surface)),
		attribute.String(KeyRenderOrigin, string(r.Origin)),
		attribute.String(KeyRenderMode, string(r.Mode)),
	}
	if r.LinkScheme != "" {
		if err := checkEnum("render link scheme", r.LinkScheme, renderLinkSchemes); err != nil {
			return err
		}
		kv = append(kv, attribute.String(KeyRenderLinkScheme, string(r.LinkScheme)))
	}
	if r.RendererPrivilege != "" {
		if err := checkEnum("render renderer privilege", r.RendererPrivilege, rendererPrivileges); err != nil {
			return err
		}
		kv = append(kv, attribute.String(KeyRenderRendererPrivilege, string(r.RendererPrivilege)))
	}
	safely(func() { span.AddEvent(EventRender, trace.WithAttributes(kv...)) })
	return nil
}

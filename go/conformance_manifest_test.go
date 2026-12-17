package otellabels

// Every language binding must emit the same key names. spec/keys.json is the
// shared source of truth. Test names are the Python names converted to Go
// style, "Python" included, so one search finds both.

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const manifestPath = "../spec/keys.json"

type manifest struct {
	ProfileVersion  string              `json:"profile_version"`
	Attributes      []string            `json:"attributes"`
	EventAttributes []string            `json:"event_attributes"`
	Events          map[string]string   `json:"events"`
	Enums           map[string][]string `json:"enums"`
	GenAIFilled     struct {
		Keys []string `json:"keys"`
	} `json:"gen_ai_filled_if_absent"`
}

func loadManifest(t *testing.T) manifest {
	t.Helper()
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	var m manifest
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// definedStrings returns every string constant declared in keys.go - Go's
// analogue of Python's vars(keys), read from source because Go cannot list a
// package's constants at run time.
func definedStrings(t *testing.T) []string {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "keys.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	ast.Inspect(f, func(n ast.Node) bool {
		if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			if s, err := strconv.Unquote(lit.Value); err == nil {
				out = append(out, s)
			}
		}
		return true
	})
	return out
}

func TestManifestExists(t *testing.T) {
	if _, err := os.Stat(manifestPath); err != nil {
		t.Fatalf("missing shared key manifest at %s: %v", manifestPath, err)
	}
}

func TestEveryManifestAttributeIsDefinedInPython(t *testing.T) {
	defined := definedStrings(t)
	for _, key := range loadManifest(t).Attributes {
		if !slices.Contains(defined, key) {
			t.Errorf("Go is missing manifest key %s", key)
		}
	}
}

func TestPythonDefinesNoAttributeTheManifestDoesNotName(t *testing.T) {
	// Inventing a key in one binding is how the ports diverge. A new key is a
	// spec revision first, then a manifest entry, then code.
	m := loadManifest(t)
	declared := append(slices.Clone(m.Attributes), m.EventAttributes...)
	for _, name := range m.Events {
		declared = append(declared, name)
	}
	for _, s := range definedStrings(t) {
		if strings.HasPrefix(s, "trustabl.") && !slices.Contains(declared, s) {
			t.Errorf("Go defines %s, absent from the manifest", s)
		}
	}
}

func sortedStrings[T ~string](values []T) []string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = string(v)
	}
	slices.Sort(out)
	return out
}

func TestEnumsMatchTheManifest(t *testing.T) {
	enums := loadManifest(t).Enums
	for name, got := range map[string][]string{
		"side_effect":                sortedStrings(sideEffects),
		"error_class":                sortedStrings(errorClasses),
		"exit_reason":                sortedStrings(exitReasons),
		"binding_type":               sortedStrings(bindingTypes),
		"binding_source":             sortedStrings(bindingSources),
		"cot_mode":                   sortedStrings(cotModes),
		"constraint_decision":        sortedStrings(constraintDecisions),
		"constraint_kind":            sortedStrings(constraintKinds),
		"constraint_reason_code":     sortedStrings(constraintReasonCodes),
		"constraint_data_class":      sortedStrings(constraintDataClasses),
		"render_surface":             sortedStrings(renderSurfaces),
		"render_origin":              sortedStrings(renderOrigins),
		"render_mode":                sortedStrings(renderModes),
		"render_link_scheme":         sortedStrings(renderLinkSchemes),
		"render_renderer_privilege":  sortedStrings(rendererPrivileges),
		"template_eval_input_origin": sortedStrings(templateEvalInputOrigins),
		"template_eval_renderer":     sortedStrings(templateEvalRenderers),
		"egress_tls_verify":          sortedStrings(egressTLSVerifies),
		"egress_tls_downgrade":       sortedStrings(egressTLSDowngrades),
		"trace_context_hop":          sortedStrings(traceContextHops),
		"trace_context_carrier":      sortedStrings(traceContextCarriers),
		"agent_handoff_medium":       sortedStrings(agentHandoffMediums),
		"agent_handoff_mapper":       sortedStrings(agentHandoffMappers),
		"agent_handoff_target_guard": sortedStrings(agentHandoffTargetGuards),
	} {
		want := slices.Sorted(slices.Values(enums[name]))
		if !slices.Equal(got, want) {
			t.Errorf("%s = %v, manifest has %v", name, got, want)
		}
	}
}

func TestTheTokenKeyWeMayFillIsTheOneTheManifestNames(t *testing.T) {
	if !slices.Contains(loadManifest(t).GenAIFilled.Keys, KeyGenAIReasoningTokens) {
		t.Errorf("%s is not listed under gen_ai_filled_if_absent", KeyGenAIReasoningTokens)
	}
}

func TestTheProfileIsAt14(t *testing.T) {
	if v := loadManifest(t).ProfileVersion; v != "1.4.0" {
		t.Errorf("profile_version = %q, want 1.4.0", v)
	}
}

func TestTheRenderEventIsNamedInTheManifest(t *testing.T) {
	m := loadManifest(t)
	if m.Events["render"] != EventRender {
		t.Errorf("events.render = %q, want %q", m.Events["render"], EventRender)
	}
	for _, k := range []string{KeyRenderSurface, KeyRenderOrigin, KeyRenderMode, KeyRenderLinkScheme, KeyRenderRendererPrivilege} {
		if !slices.Contains(m.EventAttributes, k) {
			t.Errorf("%s missing from event_attributes", k)
		}
	}
}

package otellabels

// Input checks shared by the batch A label helpers (containment, sandbox, drift, fleet). Each
// returns an error; the helpers run them only after confirming there is a usable span, and before
// writing anything, so a rejected call leaves the span untouched.

import (
	"fmt"
	"regexp"
	"strings"

	"go.opentelemetry.io/otel/attribute"
)

// keyGenAIAgentID is the official GenAI attribute for the agent.
const keyGenAIAgentID = "gen_ai.agent.id"

var (
	reAgentID = regexp.MustCompile(`^[^\s\p{Z}]{1,128}$`)
	reToken   = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,64}$`)
	reVersion = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)
	reSHA256  = regexp.MustCompile(`^[0-9a-f]{64}$`)
	reRef     = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
)

func checkLabelAgentID(value string) error {
	if value != "" && !reAgentID.MatchString(value) {
		return fmt.Errorf("otellabels: AgentID must be a non-empty id without whitespace (128 chars max), got %q", value)
	}
	return nil
}

// checkLabelString checks an optional string ("" means omitted) against a pattern.
func checkLabelString(label, value string, pattern *regexp.Regexp, what string) error {
	if value != "" && !pattern.MatchString(value) {
		return fmt.Errorf("otellabels: %s must be %s, got %q", label, what, value)
	}
	return nil
}

func checkLabelToken(label, value string) error {
	return checkLabelString(label, value, reToken, "an id token [A-Za-z0-9._:-], 1 to 64 characters")
}

func checkLabelVersion(label, value string) error {
	return checkLabelString(label, value, reVersion, "a version token [A-Za-z0-9._-], 1 to 64 characters")
}

func checkLabelSHA256(label, value string) error {
	return checkLabelString(label, value, reSHA256, "64 lowercase hex characters (a sha256)")
}

// checkLabelCount checks an optional integer (nil means omitted).
func checkLabelCount(label string, value *int, minimum int) error {
	if value != nil && *value < minimum {
		return fmt.Errorf("otellabels: %s must be an integer >= %d, got %d", label, minimum, *value)
	}
	return nil
}

// checkLabelOptionalEnum checks an enum whose zero value "" means omitted.
func checkLabelOptionalEnum[T ~string](label string, value T, allowed []T) error {
	if value == "" {
		return nil
	}
	return checkEnum(label, value, allowed)
}

// checkLabelCorrelation: "class+multi-identity", or "file:<ref>" / "host:<ref>" with <ref> an id
// or hash token. "" means omitted.
func checkLabelCorrelation(label, value string) error {
	if value == "" || value == "class+multi-identity" {
		return nil
	}
	kind, ref, found := strings.Cut(value, ":")
	if found && (kind == "file" || kind == "host") && reRef.MatchString(ref) {
		return nil
	}
	return fmt.Errorf("otellabels: %s must be 'class+multi-identity' or 'file:<ref>' / 'host:<ref>' "+
		"with <ref> an id or hash token (never a path or host name), got %q", label, value)
}

func stringAttr(attrs []attribute.KeyValue, key, value string) []attribute.KeyValue {
	if value == "" {
		return attrs
	}
	return append(attrs, attribute.String(key, value))
}

func boolAttr(attrs []attribute.KeyValue, key string, value *bool) []attribute.KeyValue {
	if value == nil {
		return attrs
	}
	return append(attrs, attribute.Bool(key, *value))
}

func intAttr(attrs []attribute.KeyValue, key string, value *int) []attribute.KeyValue {
	if value == nil {
		return attrs
	}
	return append(attrs, attribute.Int(key, *value))
}

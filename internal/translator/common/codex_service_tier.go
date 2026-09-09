package common

import (
	"strings"

	"github.com/MoeForge/moego/ojson"
)

// NormalizeResponsesServiceTier returns the canonical service tier shared by
// the Codex and standard Responses request converters, or "" when the value
// is missing, not a string, or unsupported. Matching is case- and
// whitespace-insensitive: "fast" and "priority" both normalize to "priority".
// The Codex-only "ultrafast" tier is intentionally excluded; use
// NormalizeCodexServiceTier when the target accepts it.
func NormalizeResponsesServiceTier(result ojson.Result) string {
	if !result.Exists() || result.Type != ojson.String {
		return ""
	}
	switch strings.ToLower(strings.TrimSpace(result.String())) {
	case "fast", "priority":
		return "priority"
	default:
		return ""
	}
}

// NormalizeCodexServiceTier is NormalizeResponsesServiceTier plus the Codex-only
// "ultrafast" tier, which is preserved verbatim after trimming and lowercasing.
//
// The tier vocabulary is owned by the upstream model catalog, not by this proxy:
// clients populate their speed selector from the catalog the proxy serves, and
// that catalog grows new tiers without any change here. Other nonblank strings
// are therefore forwarded trimmed but otherwise unchanged, because dropping a
// tier the client explicitly selected downgrades the request to the default
// lane with no error and no signal to the caller.
func NormalizeCodexServiceTier(result ojson.Result) string {
	if tier := NormalizeResponsesServiceTier(result); tier != "" {
		return tier
	}
	if !result.Exists() || result.Type != ojson.String {
		return ""
	}
	trimmed := strings.TrimSpace(result.String())
	if strings.EqualFold(trimmed, "ultrafast") {
		return "ultrafast"
	}
	return trimmed
}

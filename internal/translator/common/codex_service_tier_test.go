package common

import (
	"testing"

	"github.com/MoeForge/moego/ojson"
)

func TestNormalizeCodexServiceTier(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "missing", raw: `{}`, want: ""},
		{name: "priority", raw: `{"service_tier":"priority"}`, want: "priority"},
		{name: "fast maps to priority", raw: `{"service_tier":"fast"}`, want: "priority"},
		{name: "fast trimmed and case insensitive", raw: `{"service_tier":"  Fast  "}`, want: "priority"},
		{name: "ultrafast preserved", raw: `{"service_tier":"ultrafast"}`, want: "ultrafast"},
		{name: "ultrafast trimmed and case insensitive", raw: `{"service_tier":"  ULTRAFAST  "}`, want: "ultrafast"},
		{name: "tier unknown to this build is forwarded to codex", raw: `{"service_tier":"default"}`, want: "default"},
		{name: "unknown tier keeps its original casing", raw: `{"service_tier":" Flex "}`, want: "Flex"},
		{name: "blank dropped", raw: `{"service_tier":"   "}`, want: ""},
		{name: "empty dropped", raw: `{"service_tier":""}`, want: ""},
		{name: "non string dropped", raw: `{"service_tier":1}`, want: ""},
		{name: "null dropped", raw: `{"service_tier":null}`, want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ojson.GetBytesNoCopy([]byte(tt.raw), "service_tier")
			// Standard Responses targets only accept the shared priority tier.
			wantResponses := ""
			if tt.want == "priority" {
				wantResponses = tt.want
			}
			if got := NormalizeResponsesServiceTier(result); got != wantResponses {
				t.Fatalf("NormalizeResponsesServiceTier(%s) = %q, want %q", tt.raw, got, wantResponses)
			}
			if got := NormalizeCodexServiceTier(result); got != tt.want {
				t.Fatalf("NormalizeCodexServiceTier(%s) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

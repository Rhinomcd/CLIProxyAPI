package registry

import (
	"slices"
	"testing"
)

func TestClaudeCodeOnlyHidesClaudeFromOtherClients(t *testing.T) {
	list := func(policy string) map[string][]string {
		t.Setenv("CPA_CLAUDE_CODE_ONLY", policy)
		r := newTestModelRegistry()
		r.RegisterClient("claude-login", "claude", []*ModelInfo{{ID: "claude-opus-5-6"}, {ID: "renamed"}})
		r.RegisterClient("google-login", "antigravity", []*ModelInfo{{ID: "team/Claude-Sonnet-5-5"}, {ID: "gemini-4-neon"}})
		r.RegisterClient("openai-login", "codex", []*ModelInfo{{ID: "gpt-6.3-astra"}})

		got := make(map[string][]string)
		for handler, key := range map[string]string{"openai": "id", "gemini": "name", "claude": "id"} {
			for _, model := range r.GetAvailableModels(handler) {
				got[handler] = append(got[handler], model[key].(string))
			}
		}
		for _, info := range r.GetAvailableModelInfos() {
			got["infos"] = append(got["infos"], info.ID)
		}
		for _, ids := range got {
			slices.Sort(ids)
		}
		return got
	}

	all := []string{"claude-opus-5-6", "gemini-4-neon", "gpt-6.3-astra", "renamed", "team/Claude-Sonnet-5-5"}
	other := []string{"gemini-4-neon", "gpt-6.3-astra"}
	for policy, want := range map[string]map[string][]string{
		"true": {"openai": other, "gemini": other, "infos": other, "claude": all},
		"":     {"openai": all, "gemini": all, "infos": all, "claude": all},
	} {
		got := list(policy)
		for handler, ids := range want {
			if !slices.Equal(got[handler], ids) {
				t.Errorf("policy %q, %s list = %v, want %v", policy, handler, got[handler], ids)
			}
		}
	}
}

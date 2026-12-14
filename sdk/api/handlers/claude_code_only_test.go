package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestClaudeCodeOnly(t *testing.T) {
	t.Setenv("CPA_CLAUDE_CODE_ONLY", "true")
	ctx := context.Background()
	for _, tc := range []struct {
		protocol, model string
		providers       []string
		deny            bool
	}{
		{"openai", "claude-opus-5-5", []string{"claude"}, true},
		{"claude", "claude-opus-5-5", []string{"claude"}, true},
		{"claude", "provider/Claude-Sonnet-5-5-high", []string{"antigravity"}, true},
		{"claude", "renamed", []string{"claude"}, true},
		{"claude", "claude-fable-5-2", nil, true},
		{"openai", "gpt-6.3-astra", []string{"codex"}, false},
		{"gemini", "gemini-4-neon", []string{"antigravity"}, false},
		{"openai", "grok-4.7", []string{"xai"}, false},
	} {
		got, err := restrictClaudeRoute(ctx, tc.protocol, tc.model, tc.model, tc.providers, nil, false)
		if tc.deny {
			if err == nil || err.StatusCode != http.StatusForbidden || len(got) != 0 {
				t.Fatalf("expected forbidden for %s via %s", tc.model, tc.protocol)
			}
			if !strings.Contains(string(BuildErrorResponseBody(err.StatusCode, err.Error.Error())), "unauthorized_client") {
				t.Fatal("client policy rejection was mislabeled as quota exhaustion")
			}
		} else if err != nil || !slices.Equal(got, tc.providers) {
			t.Errorf("changed route for %s", tc.model)
		}
	}
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages/count_tokens", nil)
	c.Request.Header.Set("User-Agent", "claude-cli/2.1.345 (external, cli)")
	c.Request.Header.Set("X-App", "cli")
	c.Request.Header.Set("Anthropic-Beta", "claude-code-20250219")
	ctx = context.WithValue(ctx, "gin", c)
	mixed := []string{"antigravity", "claude"}
	got, err := restrictClaudeRoute(ctx, "claude", "claude-test", "claude-test", mixed, nil, true)
	if err != nil || !slices.Equal(got, []string{"claude"}) {
		t.Fatalf("unexpected count route %v %v", got, err)
	}
	if _, err := restrictClaudeRoute(ctx, "claude", "claude-test", "claude-test", mixed[:1], nil, true); err == nil || err.StatusCode != http.StatusNotFound {
		t.Fatal("fell back to non-Claude provider")
	}
	if _, err := restrictClaudeRoute(ctx, "claude", "claude-test", "claude-test", mixed, nil, false); err == nil {
		t.Fatal("accepted incomplete message")
	}
	body := []byte(`{"metadata":{"user_id":"{\"device_id\":\"0000000000000000000000000000000000000000000000000000000000000000\",\"account_uuid\":\"\",\"session_id\":\"11111111-2222-4333-8444-555555555555\"}"}}`)
	for _, client := range []string{"cli", "t3-code, agent-sdk/0.3.321"} {
		c.Request.Header.Set("User-Agent", "claude-cli/2.1.345 (external, "+client+")")
		if got, err := restrictClaudeRoute(ctx, "claude", "claude-test", "claude-test", mixed, body, false); err != nil || !slices.Equal(got, []string{"claude"}) {
			t.Fatalf("unexpected %s route %v %v", client, got, err)
		}
		if _, err := restrictClaudeRoute(ctx, "openai", "claude-test", "claude-test", mixed, body, false); err == nil {
			t.Fatal("accepted a non-Messages protocol")
		}
	}
	t.Setenv("CPA_CLAUDE_CODE_ONLY", "")
	if got, err := restrictClaudeRoute(ctx, "openai", "claude-test", "claude-test", mixed, nil, false); err != nil || !slices.Equal(got, mixed) {
		t.Fatal("changed default policy")
	}
}

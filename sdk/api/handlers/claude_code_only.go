package handlers

import (
	"context"
	"errors"
	"net/http"
	"slices"

	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/constant"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/interfaces"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/registry"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/runtime/executor/helps"
)

var claudeCodeClients = &config.Config{
	ClaudeHeaderDefaults: config.ClaudeHeaderDefaults{NativeEntrypoints: []string{"t3-code"}},
}

// Enforce the policy before auth selection so a rejected client cannot cool down a credential.
func restrictClaudeRoute(ctx context.Context, protocol, requested, resolved string, providers []string, body []byte, count bool) ([]string, *interfaces.ErrorMessage) {
	if !registry.ClaudeCodeOnly() {
		return providers, nil
	}
	hasClaude := slices.Contains(providers, constant.Claude)
	if !registry.IsClaudeRoute(requested, providers) && !registry.IsClaudeRoute(resolved, nil) {
		return providers, nil
	}
	if protocol != constant.Claude || !helps.DetectClaudeCodeRequest(headersFromContext(ctx), body, count, claudeCodeClients).Confirmed {
		return nil, &interfaces.ErrorMessage{StatusCode: http.StatusForbidden, Error: errors.New(`{"error":{"message":"Anthropic models require Claude Code","type":"permission_error","code":"unauthorized_client","retryable":false}}`)}
	}
	if !hasClaude {
		return nil, &interfaces.ErrorMessage{StatusCode: http.StatusNotFound, Error: errors.New("No enabled Claude account serves this model. Check the Claude login and weekly reserve in CLIProxyAPI.")}
	}
	return []string{constant.Claude}, nil
}

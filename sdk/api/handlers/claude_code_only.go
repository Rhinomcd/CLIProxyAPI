package handlers

import (
	"context"
	"errors"
	"net/http"
	"os"
	"slices"
	"strings"

	"github.com/router-for-me/CLIProxyAPI/v8/internal/config"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/constant"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/interfaces"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/runtime/executor/helps"
)

var claudeCodeClients = &config.Config{
	ClaudeHeaderDefaults: config.ClaudeHeaderDefaults{NativeEntrypoints: []string{"t3-code"}},
}

// Enforce the policy before auth selection so a rejected client cannot cool down a credential.
func restrictClaudeRoute(ctx context.Context, protocol, requested, resolved string, providers []string, body []byte, count bool) ([]string, *interfaces.ErrorMessage) {
	if os.Getenv("CPA_CLAUDE_CODE_ONLY") != "true" {
		return providers, nil
	}
	hasClaude := slices.Contains(providers, constant.Claude)
	if !hasClaude && !claudeModel(requested) && !claudeModel(resolved) {
		return providers, nil
	}
	if protocol != constant.Claude || !helps.DetectClaudeCodeRequest(headersFromContext(ctx), body, count, claudeCodeClients).Confirmed {
		return nil, &interfaces.ErrorMessage{StatusCode: http.StatusForbidden, Error: errors.New("Anthropic models require Claude Code")}
	}
	if !hasClaude {
		return nil, &interfaces.ErrorMessage{StatusCode: http.StatusServiceUnavailable, Error: errors.New("no Claude credential available for this model")}
	}
	return []string{constant.Claude}, nil
}

func claudeModel(model string) bool {
	name := strings.ToLower(routeModelBaseName(model))
	return strings.HasPrefix(name, "claude") || strings.HasPrefix(name, "anthropic")
}

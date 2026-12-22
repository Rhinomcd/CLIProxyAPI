package registry

import (
	"os"
	"slices"
	"strings"

	"github.com/router-for-me/CLIProxyAPI/v8/internal/constant"
)

// ClaudeCodeOnly reports whether Claude models are restricted to Claude Code clients.
func ClaudeCodeOnly() bool {
	return os.Getenv("CPA_CLAUDE_CODE_ONLY") == "true"
}

// IsClaudeRoute reports whether a model is a Claude model by provider or by name.
func IsClaudeRoute(model string, providers []string) bool {
	if slices.Contains(providers, constant.Claude) {
		return true
	}
	name := strings.ToLower(strings.TrimSpace(model))
	name = strings.TrimSpace(name[strings.LastIndex(name, "/")+1:])
	return strings.HasPrefix(name, "claude") || strings.HasPrefix(name, "anthropic")
}

func hiddenFromOtherClients(registration *ModelRegistration) bool {
	return registration.Info != nil && ClaudeCodeOnly() &&
		(registration.Providers[constant.Claude] > 0 || IsClaudeRoute(registration.Info.ID, nil))
}

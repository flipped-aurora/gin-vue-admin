package mcpTool

import (
	"context"
	"net/http"
	"strings"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
)

type mcpContextKey string

const (
	authTokenContextKey          mcpContextKey = "mcp-auth-token"
	capabilitySnapshotContextKey mcpContextKey = "mcp-capability-snapshot"
)

func WithHTTPRequestContext(ctx context.Context, r *http.Request) context.Context {
	if authTokenFromContext(ctx) == "" {
		token := extractIncomingAuthToken(r.Header)
		ctx = context.WithValue(ctx, authTokenContextKey, token)
	}
	if snap := capabilitySnapshotFromContext(r.Context()); snap != nil && capabilitySnapshotFromContext(ctx) == nil {
		ctx = withCapabilitySnapshot(ctx, snap)
	}
	return ctx
}

func withAuthToken(ctx context.Context, token string) context.Context {
	return context.WithValue(ctx, authTokenContextKey, strings.TrimSpace(token))
}

func withCapabilitySnapshot(ctx context.Context, snap *callerCapabilitySnapshot) context.Context {
	return context.WithValue(ctx, capabilitySnapshotContextKey, snap)
}

func capabilitySnapshotFromContext(ctx context.Context) *callerCapabilitySnapshot {
	if ctx == nil {
		return nil
	}
	snap, _ := ctx.Value(capabilitySnapshotContextKey).(*callerCapabilitySnapshot)
	return snap
}

func configuredAuthHeader() string {
	if header := strings.TrimSpace(global.GVA_CONFIG.MCP.AuthHeader); header != "" {
		return header
	}
	return "x-token"
}

func ConfiguredAuthHeader() string {
	return configuredAuthHeader()
}

func authTokenFromContext(ctx context.Context) string {
	token, _ := ctx.Value(authTokenContextKey).(string)
	return strings.TrimSpace(token)
}

func extractIncomingAuthToken(headers http.Header) string {
	candidates := []string{
		configuredAuthHeader(),
		"x-token",
		"token",
		"authorization",
	}

	seen := make(map[string]struct{}, len(candidates))
	for _, name := range candidates {
		key := strings.ToLower(strings.TrimSpace(name))
		if key == "" {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}

		value := strings.TrimSpace(headers.Get(name))
		if value == "" {
			continue
		}
		if key == "authorization" {
			if len(value) >= 7 && strings.EqualFold(value[:7], "Bearer ") {
				return strings.TrimSpace(value[7:])
			}
			return value
		}
		return value
	}

	return ""
}

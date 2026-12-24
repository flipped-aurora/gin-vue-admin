package mcpTool

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"

	"github.com/flipped-aurora/gin-vue-admin/server/config"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	systemRes "github.com/flipped-aurora/gin-vue-admin/server/model/system/response"
	"github.com/mark3labs/mcp-go/mcp"
	mcpServer "github.com/mark3labs/mcp-go/server"
)

const (
	errCodeAuthRequired           = "AUTH_REQUIRED"
	errCodePermissionDenied       = "PERMISSION_DENIED"
	errCodePasswordChangeRequired = "PASSWORD_CHANGE_REQUIRED"
	errCodeInvalidParams          = "INVALID_PARAMS"
	errCodeUpstreamError          = "UPSTREAM_ERROR"
)

type structuredToolError struct {
	ErrorCode      string                 `json:"errorCode"`
	Message        string                 `json:"message"`
	UpstreamStatus int                    `json:"upstreamStatus,omitempty"`
	UpstreamCode   int                    `json:"upstreamCode,omitempty"`
	ReceivedParams map[string]any         `json:"receivedParams,omitempty"`
	UnknownParams  []string               `json:"unknownParams,omitempty"`
	Suggestions    map[string]string      `json:"suggestions,omitempty"`
	ExpectedFormat *commandExpectedFormat `json:"expectedFormat,omitempty"`
	CorrectionHint string                 `json:"correctionHint,omitempty"`
}

func newStructuredToolError(errorCode, message string, upstreamStatus, upstreamCode int, token string) *mcp.CallToolResult {
	return marshalStructuredToolError(structuredToolError{
		ErrorCode:      errorCode,
		Message:        sanitizeErrorText(message, token),
		UpstreamStatus: upstreamStatus,
		UpstreamCode:   upstreamCode,
	}, token)
}

func newStructuredToolErrorWithFormat(
	errorCode, message string,
	upstreamStatus, upstreamCode int,
	token string,
	cmd systemRes.CallerCapabilityCommand,
	receivedParams map[string]any,
	unknownParams []string,
	suggestions map[string]string,
	isPreFlight bool,
) *mcp.CallToolResult {
	cleanMsg := sanitizeErrorText(message, token)
	return marshalStructuredToolError(structuredToolError{
		ErrorCode:      errorCode,
		Message:        cleanMsg,
		UpstreamStatus: upstreamStatus,
		UpstreamCode:   upstreamCode,
		ReceivedParams: redactParamsForError(receivedParams, token),
		UnknownParams:  unknownParams,
		Suggestions:    suggestions,
		ExpectedFormat: buildCommandExpectedFormat(cmd),
		CorrectionHint: buildCorrectionHint(isPreFlight, upstreamStatus, cleanMsg, unknownParams, cmd),
	}, token)
}

func marshalStructuredToolError(payload structuredToolError, token string) *mcp.CallToolResult {
	raw, err := json.Marshal(payload)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf(`{"errorCode":%q,"message":%q}`, payload.ErrorCode, sanitizeErrorText(payload.Message, token)))
	}
	return mcp.NewToolResultError(string(raw))
}

func boolPtr(v bool) *bool {
	return &v
}

var staticReadOnlyTools = map[string]bool{
	"list_all_apis":        true,
	"list_all_menus":       true,
	"query_dictionaries":   true,
	"requirement_analyzer": true,
	"gva_review":           true,
}

var staticDestructiveTools = map[string]bool{
	"gva_analyze": true,
	"gva_execute": true,
}

func defaultStaticToolAnnotation(name string) mcp.ToolAnnotation {
	readOnly := staticReadOnlyTools[name]
	destructive := staticDestructiveTools[name]
	return mcp.ToolAnnotation{
		Title:           name,
		ReadOnlyHint:    boolPtr(readOnly),
		DestructiveHint: boolPtr(destructive),
		IdempotentHint:  boolPtr(readOnly),
		OpenWorldHint:   boolPtr(false),
	}
}

func isStaticTool(name string) bool {
	_, ok := toolRegister[name]
	return ok
}

func canUseStaticDevTools(snap *callerCapabilitySnapshot) bool {
	if snap == nil {
		return false
	}
	return global.GVA_CONFIG.MCP.AllowsStaticDevTools() && snap.Catalog.User.IsAdmin
}

func canUsePrompts(ctx context.Context) bool {
	snap := capabilitySnapshotFromContext(ctx)
	return canUseStaticDevTools(snap)
}

func ensureSnapshotFromContext(ctx context.Context, forceRefresh bool) (*callerCapabilitySnapshot, *mcp.CallToolResult) {
	token := authTokenFromContext(ctx)
	if token == "" {
		return nil, newStructuredToolError(
			errCodeAuthRequired,
			"未登录或缺少MCP鉴权请求头: "+configuredAuthHeader(),
			http.StatusUnauthorized,
			0,
			"",
		)
	}
	if !forceRefresh {
		if snap := capabilitySnapshotFromContext(ctx); snap != nil {
			return snap, nil
		}
	}
	snap, err := defaultCapabilityClient.Get(ctx, token, forceRefresh)
	if err != nil {
		var authErr *upstreamAuthError
		if errors.As(err, &authErr) {
			return nil, newStructuredToolError(authErr.ErrorCode, authErr.Message, authErr.HTTPStatus, authErr.UpstreamCode, token)
		}
		return nil, newStructuredToolError(errCodeUpstreamError, err.Error(), 0, 0, token)
	}
	return snap, nil
}

// mcpToolFilter 是纯函数式的 tools/list 过滤器：不修改入参切片，按调用者能力快照过滤并按 Name 排序。
func mcpToolFilter(ctx context.Context, tools []mcp.Tool) []mcp.Tool {
	snap := capabilitySnapshotFromContext(ctx)
	if snap == nil {
		return []mcp.Tool{}
	}
	mode := global.GVA_CONFIG.MCP.EffectiveExposeModeForEnv()
	allowDev := canUseStaticDevTools(snap)

	filtered := make([]mcp.Tool, 0, len(tools))
	for _, tool := range tools {
		switch {
		case isMetaTool(tool.Name):
			if mode == config.MCPExposeModeProgressive || mode == config.MCPExposeModeBoth {
				filtered = append(filtered, tool)
			}
		case isStaticTool(tool.Name):
			if allowDev {
				filtered = append(filtered, tool)
			}
		default:
			if (mode == config.MCPExposeModeFilteredNative || mode == config.MCPExposeModeBoth) && snap.HasCommand(tool.Name) {
				filtered = append(filtered, tool)
			}
		}
	}

	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].Name < filtered[j].Name
	})
	return filtered
}

// mcpToolAuthzMiddleware 在每次 tools/call 执行前校验身份与工具授权，防止绕过 tools/list 直调隐藏工具。
func mcpToolAuthzMiddleware(next mcpServer.ToolHandlerFunc) mcpServer.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		snap, errRes := ensureSnapshotFromContext(ctx, false)
		if errRes != nil {
			return errRes, nil
		}
		ctx = withCapabilitySnapshot(ctx, snap)

		name := request.Params.Name
		mode := global.GVA_CONFIG.MCP.EffectiveExposeModeForEnv()
		token := authTokenFromContext(ctx)

		switch {
		case isMetaTool(name):
			if mode != config.MCPExposeModeProgressive && mode != config.MCPExposeModeBoth {
				return newStructuredToolError(errCodePermissionDenied, "当前暴露模式未启用渐进式元工具: "+name, 0, 0, token), nil
			}
			return next(ctx, request)
		case isStaticTool(name):
			if !config.IsExplicitDevOrTestEnv() {
				return newStructuredToolError(errCodePermissionDenied, "当前为非 dev/test 运行环境，已强制禁用原生开发 MCP 工具，请通过服务发现模式调用业务能力: "+name, 0, 0, token), nil
			}
			if !canUseStaticDevTools(snap) {
				return newStructuredToolError(errCodePermissionDenied, "当前用户无权调用内置开发工具: "+name, 0, 0, token), nil
			}
			return next(ctx, request)
		default:
			if mode != config.MCPExposeModeFilteredNative && mode != config.MCPExposeModeBoth {
				return newStructuredToolError(errCodePermissionDenied, "当前模式不支持直接调用该工具，请通过渐进式元工具执行: "+name, 0, 0, token), nil
			}
			if !snap.HasCommand(name) {
				return newStructuredToolError(errCodePermissionDenied, "当前用户无权调用工具: "+name, 0, 0, token), nil
			}
			return next(ctx, request)
		}
	}
}

func newMCPAuthzHooks() *mcpServer.Hooks {
	hooks := &mcpServer.Hooks{}
	hooks.AddAfterListPrompts(func(ctx context.Context, _ any, _ *mcp.ListPromptsRequest, result *mcp.ListPromptsResult) {
		if result == nil {
			return
		}
		if !canUsePrompts(ctx) {
			result.Prompts = []mcp.Prompt{}
		}
	})
	hooks.AddOnRequestInitialization(func(ctx context.Context, _ any, message any) error {
		switch message.(type) {
		case *mcp.GetPromptRequest, mcp.GetPromptRequest:
			if !canUsePrompts(ctx) {
				return errors.New(errCodePermissionDenied + ": 当前用户无权读取编排 prompt")
			}
		}
		return nil
	})
	return hooks
}

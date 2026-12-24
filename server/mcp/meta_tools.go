package mcpTool

import (
	"context"
	"encoding/json"
	"strings"

	systemRes "github.com/flipped-aurora/gin-vue-admin/server/model/system/response"
	"github.com/mark3labs/mcp-go/mcp"
	mcpServer "github.com/mark3labs/mcp-go/server"
)

const (
	metaToolListBusinessModules = "list_business_modules"
	metaToolGetModuleAPIs       = "get_module_apis"
	metaToolExecuteGvaAPI       = "execute_gva_api"

	defaultModuleAPIsPageSize = 20
	maxModuleAPIsPageSize     = 100
)

func isMetaTool(name string) bool {
	switch name {
	case metaToolListBusinessModules, metaToolGetModuleAPIs, metaToolExecuteGvaAPI:
		return true
	default:
		return false
	}
}

func registerMetaTools(s *mcpServer.MCPServer) {
	listModulesTool := mcp.NewTool(
		metaToolListBusinessModules,
		mcp.WithDescription("列出当前登录用户有权限访问的业务模块及读写接口统计，用于渐进式发现能力目录。"),
		mcp.WithString("keyword", mcp.Description("可选，按模块名或接口关键字过滤")),
		mcp.WithToolAnnotation(mcp.ToolAnnotation{
			Title:           "发现业务模块",
			ReadOnlyHint:    boolPtr(true),
			DestructiveHint: boolPtr(false),
			IdempotentHint:  boolPtr(true),
			OpenWorldHint:   boolPtr(false),
		}),
	)

	getModuleAPIsTool := mcp.NewTool(
		metaToolGetModuleAPIs,
		mcp.WithDescription("查询指定业务模块或按路径/命令名关键字检索当前用户被授权调用的 API 清单、风险注解、真实参数 schema 与 exampleParams（module 与 keyword 至少传一个）。"),
		mcp.WithString("module", mcp.Description("可选，业务模块名（来自 list_business_modules）；若不传 module 则必须传 keyword 按路径/命令名直查")),
		mcp.WithString("keyword", mcp.Description("可选，按命令名、接口路径（如 /api/getApiList）或说明过滤；不传 module 时必填")),
		mcp.WithBoolean("includeSchemas", mcp.Description("可选，是否返回参数与响应 schema 及 exampleParams，默认 true")),
		mcp.WithNumber("page", mcp.Description("可选，页码，默认 1")),
		mcp.WithNumber("pageSize", mcp.Description("可选，每页条数，默认 20，最大 100")),
		mcp.WithToolAnnotation(mcp.ToolAnnotation{
			Title:           "查看模块接口",
			ReadOnlyHint:    boolPtr(true),
			DestructiveHint: boolPtr(false),
			IdempotentHint:  boolPtr(true),
			OpenWorldHint:   boolPtr(false),
		}),
	)

	executeSchema, _ := json.Marshal(map[string]any{
		"type": "object",
		"properties": map[string]any{
			"commandName": map[string]any{
				"type":        "string",
				"description": "必填，从 get_module_apis 获取的已授权命令名（绝不接受自由 URL 或路径）",
			},
			"params": map[string]any{
				"type":        "object",
				"description": "必填，接口调用参数对象（无参数时传空对象 {}）",
			},
		},
		"required": []string{"commandName", "params"},
	})
	executeTool := mcp.NewToolWithRawSchema(
		metaToolExecuteGvaAPI,
		"按 commandName 执行一个当前用户有权限调用的 GVA 业务 API；请先通过 get_module_apis 确认参数定义与风险标记。",
		executeSchema,
	)
	executeTool.Annotations = mcp.ToolAnnotation{
		Title:           "执行业务接口",
		ReadOnlyHint:    boolPtr(false),
		DestructiveHint: boolPtr(true),
		IdempotentHint:  boolPtr(false),
		OpenWorldHint:   boolPtr(false),
	}

	s.AddTool(listModulesTool, handleListBusinessModules)
	s.AddTool(getModuleAPIsTool, handleGetModuleAPIs)
	s.AddTool(executeTool, handleExecuteGvaAPI)
}

func handleListBusinessModules(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	snap, errRes := ensureSnapshotFromContext(ctx, false)
	if errRes != nil {
		return errRes, nil
	}

	args, _ := request.Params.Arguments.(map[string]any)
	keyword := strings.ToLower(strings.TrimSpace(stringArg(args, "keyword")))

	modules := make([]systemRes.CallerCapabilityModule, 0, len(snap.Catalog.Modules))
	if keyword == "" {
		modules = append(modules, snap.Catalog.Modules...)
	} else {
		matchedGroups := make(map[string]struct{})
		for _, cmd := range snap.Catalog.Commands {
			if commandMatchesKeyword(cmd, keyword) {
				matchedGroups[cmd.ApiGroup] = struct{}{}
			}
		}
		for _, mod := range snap.Catalog.Modules {
			if strings.Contains(strings.ToLower(mod.Name), keyword) ||
				strings.Contains(strings.ToLower(mod.Label), keyword) {
				modules = append(modules, mod)
				continue
			}
			if _, ok := matchedGroups[mod.Name]; ok {
				modules = append(modules, mod)
			}
		}
	}

	payload := map[string]any{
		"catalogVersion":    snap.Catalog.CatalogVersion,
		"permissionVersion": snap.Catalog.PermissionVersion,
		"totalModules":      len(modules),
		"modules":           modules,
		"nextStep":          "调用 get_module_apis 并传入 module 参数，查看具体可调用接口的 commandName、风险注解与参数定义。",
	}
	return marshalToolJSON(payload)
}

func handleGetModuleAPIs(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	snap, errRes := ensureSnapshotFromContext(ctx, false)
	if errRes != nil {
		return errRes, nil
	}
	token := authTokenFromContext(ctx)

	args, _ := request.Params.Arguments.(map[string]any)
	moduleName := strings.TrimSpace(stringArg(args, "module"))
	keyword := strings.ToLower(strings.TrimSpace(stringArg(args, "keyword")))
	if moduleName == "" && keyword == "" {
		return newStructuredToolError(errCodeInvalidParams, "缺少必填参数: 请至少传入 module 或 keyword（例如接口路径 /api/getApiList 或 commandName）", 0, 0, token), nil
	}
	includeSchemas := parseOptionalBool(args["includeSchemas"], true)
	page := intArg(args, "page", 1)
	if page <= 0 {
		page = 1
	}
	pageSize := intArg(args, "pageSize", defaultModuleAPIsPageSize)
	if pageSize <= 0 {
		pageSize = defaultModuleAPIsPageSize
	}
	if pageSize > maxModuleAPIsPageSize {
		pageSize = maxModuleAPIsPageSize
	}

	matched := make([]systemRes.CallerCapabilityCommand, 0)
	for _, cmd := range snap.Catalog.Commands {
		if moduleName != "" && !strings.EqualFold(cmd.ApiGroup, moduleName) {
			continue
		}
		if keyword != "" && !commandMatchesKeyword(cmd, keyword) {
			continue
		}
		item := cmd
		if !includeSchemas {
			item.Parameters = nil
			item.Response = nil
			item.ExampleParams = nil
		} else if len(item.Parameters) > 0 && len(item.ExampleParams) == 0 {
			item.ExampleParams = buildCommandExampleParams(item.Parameters)
		}
		matched = append(matched, item)
	}

	total := len(matched)
	start := (page - 1) * pageSize
	if start > total {
		start = total
	}
	end := start + pageSize
	if end > total {
		end = total
	}

	payload := map[string]any{
		"catalogVersion":    snap.Catalog.CatalogVersion,
		"permissionVersion": snap.Catalog.PermissionVersion,
		"module":            moduleName,
		"page":              page,
		"pageSize":          pageSize,
		"total":             total,
		"commands":          matched[start:end],
	}
	return marshalToolJSON(payload)
}

func handleExecuteGvaAPI(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	snap, errRes := ensureSnapshotFromContext(ctx, false)
	if errRes != nil {
		return errRes, nil
	}
	token := authTokenFromContext(ctx)

	args, _ := request.Params.Arguments.(map[string]any)
	commandName := strings.TrimSpace(stringArg(args, "commandName"))
	if commandName == "" {
		return newStructuredToolError(errCodeInvalidParams, "缺少必填参数: commandName", 0, 0, token), nil
	}

	rawParams, hasParams := args["params"]
	if !hasParams || rawParams == nil {
		return newStructuredToolError(errCodeInvalidParams, "缺少必填参数: params（无参数时请传空对象 {}）", 0, 0, token), nil
	}
	paramsMap, ok := rawParams.(map[string]any)
	if !ok {
		return newStructuredToolError(errCodeInvalidParams, "参数 params 必须为 JSON 对象", 0, 0, token), nil
	}

	cmd, exists := snap.GetCommand(commandName)
	if !exists && snap.FromCache {
		refreshed, refreshErrRes := ensureSnapshotFromContext(ctx, true)
		if refreshErrRes != nil {
			return refreshErrRes, nil
		}
		snap = refreshed
		cmd, exists = snap.GetCommand(commandName)
	}
	if !exists {
		return newStructuredToolError(
			errCodePermissionDenied,
			"命令不存在或当前用户无权调用: "+commandName,
			0,
			0,
			token,
		), nil
	}

	return executeBoundCommand(ctx, cmd, paramsMap)
}

func marshalToolJSON(v any) (*mcp.CallToolResult, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return mcp.NewToolResultError("序列化结果失败: " + err.Error()), nil
	}
	return mcp.NewToolResultText(string(raw)), nil
}

func stringArg(args map[string]any, key string) string {
	if args == nil {
		return ""
	}
	v, ok := args[key]
	if !ok || v == nil {
		return ""
	}
	s, _ := v.(string)
	return s
}

func intArg(args map[string]any, key string, def int) int {
	if args == nil {
		return def
	}
	v, ok := args[key]
	if !ok || v == nil {
		return def
	}
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case int64:
		return int(n)
	default:
		return def
	}
}

func commandMatchesKeyword(cmd systemRes.CallerCapabilityCommand, keywordLower string) bool {
	fields := []string{
		cmd.CommandName,
		cmd.ApiGroup,
		cmd.Method,
		cmd.Path,
		cmd.Summary,
		cmd.Description,
		cmd.Title,
	}
	for _, f := range fields {
		if strings.Contains(strings.ToLower(f), keywordLower) {
			return true
		}
	}
	return false
}

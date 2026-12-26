package mcpTool

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/flipped-aurora/gin-vue-admin/server/config"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// ToolCategory 定义静态 MCP 工具的分类，用于按环境与角色分级收敛。
type ToolCategory string

const (
	// ToolCategoryDev 开发向静态工具（如代码生成、API/菜单/角色脚手架等）。
	// 安全默认：未显式声明分类的静态工具一律归为 dev，受非 dev/test 环境锁 + expose_dev_tools + 角色白名单三重约束。
	ToolCategoryDev ToolCategory = "dev"
	// ToolCategoryBusiness 业务向静态工具，可在生产环境按 enabled_tools/disabled_tools、角色白名单与运行时开关暴露。
	ToolCategoryBusiness ToolCategory = "business"
)

// NormalizeToolCategory 归一化工具分类；未知或空值一律收敛到安全默认值 dev。
func NormalizeToolCategory(category ToolCategory) ToolCategory {
	switch ToolCategory(strings.ToLower(strings.TrimSpace(string(category)))) {
	case ToolCategoryBusiness:
		return ToolCategoryBusiness
	default:
		return ToolCategoryDev
	}
}

// ToolMeta 描述静态工具注册时声明的治理元数据。
type ToolMeta struct {
	Category     ToolCategory
	AuthorityIDs []uint
}

// ToolOption 用于在 RegisterTool 时声明静态工具分类或默认角色白名单。
type ToolOption func(*ToolMeta)

// WithToolCategory 声明静态工具的分类（dev 或 business）。
func WithToolCategory(category ToolCategory) ToolOption {
	return func(meta *ToolMeta) {
		meta.Category = NormalizeToolCategory(category)
	}
}

// WithToolAuthorityIDs 声明静态工具默认允许访问的角色 ID 白名单。
func WithToolAuthorityIDs(authorityIDs ...uint) ToolOption {
	return func(meta *ToolMeta) {
		meta.AuthorityIDs = config.NormalizeMCPAuthorityIDs(authorityIDs)
	}
}

// CategorizedMcpTool 可选扩展接口：静态工具可通过实现 Category() 声明自身分类。
type CategorizedMcpTool interface {
	Category() ToolCategory
}

// McpTool 定义了MCP工具必须实现的接口
type McpTool interface {
	// Handle 返回工具调用信息
	Handle(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error)
	// New 返回工具注册信息
	New() mcp.Tool
}

type registeredStaticTool struct {
	tool McpTool
	meta ToolMeta
}

// StaticToolMetaInfo 描述一个已注册静态工具的只读元数据视图。
type StaticToolMetaInfo struct {
	Name                string
	Description         string
	Category            ToolCategory
	ReadOnly            bool
	Destructive         bool
	DefaultAuthorityIDs []uint
}

// 工具注册表
var toolRegister = make(map[string]registeredStaticTool)

// RegisterTool 供工具在 init 时调用，将自己注册到静态工具注册表中。
// 未传任何选项且未实现 CategorizedMcpTool 时，默认按 ToolCategoryDev（安全收敛）处理。
func RegisterTool(tool McpTool, opts ...ToolOption) {
	def := tool.New()
	if _, exists := toolRegister[def.Name]; exists {
		panic(fmt.Sprintf("mcpTool: 工具名重复注册: %s", def.Name))
	}
	meta := ToolMeta{
		Category: ToolCategoryDev,
	}
	if categorized, ok := tool.(CategorizedMcpTool); ok {
		meta.Category = NormalizeToolCategory(categorized.Category())
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&meta)
		}
	}
	meta.Category = NormalizeToolCategory(meta.Category)
	toolRegister[def.Name] = registeredStaticTool{
		tool: tool,
		meta: meta,
	}
}

// getRegisteredStaticTool 返回指定名称的静态工具及其治理元数据。
func getRegisteredStaticTool(name string) (registeredStaticTool, bool) {
	entry, ok := toolRegister[name]
	return entry, ok
}

// ListRegisteredStaticTools 返回按工具名排序的已注册静态工具元数据快照。
func ListRegisteredStaticTools() []StaticToolMetaInfo {
	list := make([]StaticToolMetaInfo, 0, len(toolRegister))
	for name, entry := range toolRegister {
		def := entry.tool.New()
		ann := def.Annotations
		if ann.ReadOnlyHint == nil && ann.DestructiveHint == nil {
			ann = defaultStaticToolAnnotation(name)
		}
		readOnly := ann.ReadOnlyHint != nil && *ann.ReadOnlyHint
		destructive := ann.DestructiveHint != nil && *ann.DestructiveHint
		var defaultRoles []uint
		if len(entry.meta.AuthorityIDs) > 0 {
			defaultRoles = append([]uint(nil), entry.meta.AuthorityIDs...)
		}
		list = append(list, StaticToolMetaInfo{
			Name:                name,
			Description:         def.Description,
			Category:            entry.meta.Category,
			ReadOnly:            readOnly,
			Destructive:         destructive,
			DefaultAuthorityIDs: defaultRoles,
		})
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].Name < list[j].Name
	})
	return list
}

// RegisterAllTools 将所有注册的静态工具注册到 MCP 服务中，并补齐保守的工具注解。
func RegisterAllTools(mcpServer *server.MCPServer) {
	registerStaticTools(mcpServer, true)
}

// RegisterEligibleStaticTools 注册所有静态工具到 MCPServer；
// 实际可见性与可执行性由 mcpToolFilter + mcpToolAuthzMiddleware 按分类、角色与运行时策略实时判定，
// 确保管理员在任意环境下动态切换「开发向静态工具」或单工具开关时无需重启服务即可生效。
func RegisterEligibleStaticTools(mcpServer *server.MCPServer) {
	registerStaticTools(mcpServer, true)
}

func registerStaticTools(mcpServer *server.MCPServer, includeDevTools bool) {
	for _, entry := range toolRegister {
		if entry.meta.Category == ToolCategoryDev && !includeDevTools {
			continue
		}
		def := entry.tool.New()
		if def.Annotations.ReadOnlyHint == nil && def.Annotations.DestructiveHint == nil {
			def.Annotations = defaultStaticToolAnnotation(def.Name)
		}
		mcpServer.AddTool(def, entry.tool.Handle)
	}
}

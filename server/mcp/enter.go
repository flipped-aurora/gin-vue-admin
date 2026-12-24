package mcpTool

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// McpTool 定义了MCP工具必须实现的接口
type McpTool interface {
	// Handle 返回工具调用信息
	Handle(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error)
	// New 返回工具注册信息
	New() mcp.Tool
}

// 工具注册表
var toolRegister = make(map[string]McpTool)

// RegisterTool 供工具在init时调用，将自己注册到工具注册表中
func RegisterTool(tool McpTool) {
	mcpTool := tool.New()
	if _, exists := toolRegister[mcpTool.Name]; exists {
		panic(fmt.Sprintf("mcpTool: 工具名重复注册: %s", mcpTool.Name))
	}
	toolRegister[mcpTool.Name] = tool
}

// RegisterAllTools 将所有注册的静态工具注册到 MCP 服务中，并补齐保守的工具注解。
func RegisterAllTools(mcpServer *server.MCPServer) {
	for _, tool := range toolRegister {
		def := tool.New()
		if def.Annotations.ReadOnlyHint == nil && def.Annotations.DestructiveHint == nil {
			def.Annotations = defaultStaticToolAnnotation(def.Name)
		}
		mcpServer.AddTool(def, tool.Handle)
	}
}

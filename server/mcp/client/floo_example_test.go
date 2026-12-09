package client

import (
	"context"
	"os"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

// TestFlooRemoteMCPClient 演示如何用本包的 NewClient 连接一个远程 MCP 服务。
//
// 示例目标是 Floo 的远程 MCP 服务（Streamable HTTP）：
//   - 地址：https://api.getfloo.com/mcp
//   - 鉴权：Authorization: Bearer <FLOO_KEY>，也可以走 OAuth
//
// Floo 用来把 agent 构建的 Web 应用跑在生产环境（托管、Postgres、
// 人与 agent 的登录、定时任务、文件存储、密钥与日志），其 MCP 服务
// 提供 list_orgs、list_apps、create_app、plan_deploy、get_logs、
// set_env_var 等工具。文档：https://getfloo.com/docs/guides/mcp
//
// 未设置 FLOO_KEY 时跳过本测试，因此不会影响常规 CI。
// 注意 NewClient 会校验 initialize 返回的 serverInfo.name 与传入的
// serverName 一致，Floo 当前返回的服务名为 floo。
func TestFlooRemoteMCPClient(t *testing.T) {
	apiKey := os.Getenv("FLOO_KEY")
	if apiKey == "" {
		t.Skip("未设置 FLOO_KEY，跳过 Floo 远程 MCP 示例")
	}

	headers := map[string]string{
		"Authorization": "Bearer " + apiKey,
	}

	c, err := NewClient("https://api.getfloo.com/mcp", "gin-vue-admin", "v1.0.0", "floo", headers)
	if err != nil {
		t.Fatalf("连接 Floo MCP 服务失败: %v", err)
	}
	defer c.Close()

	ctx := context.Background()
	toolListResult, err := c.ListTools(ctx, mcp.ListToolsRequest{})
	if err != nil {
		t.Fatalf("获取 Floo 工具列表失败: %v", err)
	}
	for i := range toolListResult.Tools {
		t.Logf("工具名称: %s", toolListResult.Tools[i].Name)
	}
}

package mcpTool

import (
	"context"
	"strings"
	"testing"

	"github.com/flipped-aurora/gin-vue-admin/server/config"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	systemRes "github.com/flipped-aurora/gin-vue-admin/server/model/system/response"
	"github.com/gin-gonic/gin"
	"github.com/mark3labs/mcp-go/mcp"
)

type stubStaticTool struct {
	name string
}

func (s *stubStaticTool) New() mcp.Tool {
	return mcp.NewTool(s.name, mcp.WithDescription("stub tool "+s.name))
}

func (s *stubStaticTool) Handle(_ context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return mcp.NewToolResultText("ok:" + s.name), nil
}

func registerTempStaticToolForTest(t *testing.T, tool McpTool, opts ...ToolOption) string {
	t.Helper()
	name := tool.New().Name
	RegisterTool(tool, opts...)
	t.Cleanup(func() {
		delete(toolRegister, name)
	})
	return name
}

func TestStaticToolCategoriesEnvRoleAndRuntimeSwitches(t *testing.T) {
	oldMCP := global.GVA_CONFIG.MCP
	oldGinMode := gin.Mode()
	t.Cleanup(func() {
		global.GVA_CONFIG.MCP = oldMCP
		gin.SetMode(oldGinMode)
		ResetRuntimeStaticToolPolicy()
	})
	gin.SetMode(gin.DebugMode)
	t.Setenv("GIN_MODE", "")
	ResetRuntimeStaticToolPolicy()

	// 注册临时业务静态工具、角色受限业务静态工具和未声明分类工具（默认 dev）
	bizTool := registerTempStaticToolForTest(t, &stubStaticTool{name: "test_biz_order_summary"}, WithToolCategory(ToolCategoryBusiness))
	bizRoleTool := registerTempStaticToolForTest(t, &stubStaticTool{name: "test_biz_finance_audit"}, WithToolCategory(ToolCategoryBusiness), WithToolAuthorityIDs(9528))
	defaultDevTool := registerTempStaticToolForTest(t, &stubStaticTool{name: "test_default_uncategorized_dev"})

	if entry, ok := getRegisteredStaticTool(defaultDevTool); !ok || entry.meta.Category != ToolCategoryDev {
		t.Fatalf("expected uncategorized tool to default to dev category, got %+v", entry.meta.Category)
	}

	adminSnap := &callerCapabilitySnapshot{
		Catalog: systemRes.CallerCapabilityCatalog{
			User: systemRes.CallerCapabilityUser{
				ID:           1,
				Username:     "admin",
				AuthorityIDs: []uint{888},
				IsAdmin:      true,
			},
		},
	}
	qaSnap := &callerCapabilitySnapshot{
		Catalog: systemRes.CallerCapabilityCatalog{
			User: systemRes.CallerCapabilityUser{
				ID:           2,
				Username:     "qa",
				AuthorityIDs: []uint{9528},
				IsAdmin:      false,
			},
		},
	}
	normalSnap := &callerCapabilitySnapshot{
		Catalog: systemRes.CallerCapabilityCatalog{
			User: systemRes.CallerCapabilityUser{
				ID:           3,
				Username:     "normal",
				AuthorityIDs: []uint{100},
				IsAdmin:      false,
			},
		},
	}

	adminCtx := withCapabilitySnapshot(withAuthToken(context.Background(), "tok-admin"), adminSnap)
	qaCtx := withCapabilitySnapshot(withAuthToken(context.Background(), "tok-qa"), qaSnap)

	allTools := []mcp.Tool{
		mcp.NewTool("gva_execute"),
		mcp.NewTool("list_all_apis"),
		mcp.NewTool(bizTool),
		mcp.NewTool(bizRoleTool),
		mcp.NewTool(defaultDevTool),
		mcp.NewTool(metaToolListBusinessModules),
	}

	t.Run("未声明dev环境时：默认关闭dev工具但可由用户显式开启，business工具按角色正常暴露", func(t *testing.T) {
		t.Setenv("GVA_ENV", "")
		global.GVA_CONFIG.MCP = config.MCP{
			ExposeDevTools: false,
			EnabledTools:   []string{"gva_execute", bizTool, bizRoleTool, defaultDevTool},
		}
		ResetRuntimeStaticToolPolicy()

		// 默认关闭时，管理员也看不到 dev 类工具，只能看到无角色限制的 business 工具与元工具
		adminFiltered := mcpToolFilter(adminCtx, allTools)
		names := make([]string, 0, len(adminFiltered))
		for _, item := range adminFiltered {
			names = append(names, item.Name)
		}
		if strings.Contains(strings.Join(names, ","), "gva_execute") || strings.Contains(strings.Join(names, ","), defaultDevTool) {
			t.Fatalf("dev tools must default off when expose_dev_tools=false, got %v", names)
		}
		if !containsToolName(names, bizTool) {
			t.Fatalf("expected business tool %s to be visible, got %v", bizTool, names)
		}
		if containsToolName(names, bizRoleTool) {
			t.Fatalf("expected role-restricted business tool %s hidden from role 888, got %v", bizRoleTool, names)
		}

		// 命中角色 9528 的用户可见 bizRoleTool
		qaFiltered := mcpToolFilter(qaCtx, allTools)
		qaNames := make([]string, 0, len(qaFiltered))
		for _, item := range qaFiltered {
			qaNames = append(qaNames, item.Name)
		}
		if !containsToolName(qaNames, bizRoleTool) {
			t.Fatalf("expected role 9528 to see %s, got %v", bizRoleTool, qaNames)
		}

		// 默认关闭时直调 dev 工具被中间件拒绝
		wrapped := mcpToolAuthzMiddleware(func(_ context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return mcp.NewToolResultText("should-not-run"), nil
		})
		var callReq mcp.CallToolRequest
		callReq.Params.Name = "gva_execute"
		res, err := wrapped(adminCtx, callReq)
		if err != nil || !res.IsError {
			t.Fatalf("expected default dev tool call to be denied, err=%v res=%+v", err, res)
		}

		// 未设置 GVA_ENV 时，用户通过运行时开关主动开启后可即时生效（仅对授权角色开放）
		tr := true
		SetRuntimeStaticToolPolicy(config.MCPStaticToolPolicy{
			ExposeDevTools: &tr,
		})
		t.Cleanup(ResetRuntimeStaticToolPolicy)

		if d := EvaluateStaticToolForCaller(adminSnap, "gva_execute"); !d.Allowed {
			t.Fatalf("expected admin allowed when runtime exposeDevTools=true even without GVA_ENV, reason=%s", d.Reason)
		}
		if d := EvaluateStaticToolForCaller(normalSnap, "gva_execute"); d.Allowed {
			t.Fatalf("expected normal role still denied for dev tool")
		}
	})

	t.Run("运行时单工具开关优先于配置默认禁用且支持单工具角色白名单", func(t *testing.T) {
		t.Setenv("GVA_ENV", "dev")
		global.GVA_CONFIG.MCP = config.MCP{
			ExposeDevTools: false,
			DisabledTools:  []string{"gva_execute"},
			ToolAuthorityIDs: map[string][]uint{
				"list_all_apis": {888, 9528},
			},
		}
		ResetRuntimeStaticToolPolicy()

		// 初始 expose_dev_tools=false：dev 工具不可见
		if d := EvaluateStaticToolForCaller(adminSnap, "list_all_apis"); d.Allowed {
			t.Fatalf("expected list_all_apis denied when expose_dev_tools=false")
		}

		// 运行时打开 exposeDevTools（无需重启 MCPServer）
		tr := true
		SetRuntimeStaticToolPolicy(config.MCPStaticToolPolicy{
			ExposeDevTools: &tr,
		})
		t.Cleanup(ResetRuntimeStaticToolPolicy)

		// 无单工具覆盖时，配置 disabled_tools 默认禁用 gva_execute
		if d := EvaluateStaticToolForCaller(adminSnap, "gva_execute"); d.Allowed {
			t.Fatalf("expected config disabled_tools to disable gva_execute by default")
		}
		// 用户在运行时显式打开 gva_execute 后可放行（不再锁死）
		SetRuntimeStaticToolPolicy(config.MCPStaticToolPolicy{
			ExposeDevTools: &tr,
			ToolOverrides:  map[string]bool{"gva_execute": true},
		})
		if d := EvaluateStaticToolForCaller(adminSnap, "gva_execute"); !d.Allowed {
			t.Fatalf("expected runtime override=true to unlock gva_execute, reason=%s", d.Reason)
		}

		// 角色 9528 命中 tool_authority_ids 可调用 list_all_apis，普通角色 100 不可调用
		if d := EvaluateStaticToolForCaller(qaSnap, "list_all_apis"); !d.Allowed {
			t.Fatalf("expected role 9528 allowed for list_all_apis, reason=%s", d.Reason)
		}
		if d := EvaluateStaticToolForCaller(normalSnap, "list_all_apis"); d.Allowed {
			t.Fatalf("expected role 100 denied for list_all_apis")
		}

		// 通过能力目录携带的 StaticToolPolicy（独立 MCP 进程同步路径）运行时关闭 list_all_apis
		standaloneSnap := *qaSnap
		standaloneSnap.Catalog.StaticToolPolicy = &config.MCPStaticToolPolicy{
			ExposeDevTools: &tr,
			ToolOverrides:  map[string]bool{"list_all_apis": false},
		}
		if d := EvaluateStaticToolForCaller(&standaloneSnap, "list_all_apis"); d.Allowed {
			t.Fatalf("expected catalog StaticToolPolicy override=false to disable list_all_apis immediately")
		}

		// Overview 汇总结果正确
		overview := BuildStaticToolsOverview(GetRuntimeStaticToolPolicy())
		if overview.ProductionLocked || !overview.ExposeDevToolsEffective {
			t.Fatalf("unexpected overview state: locked=%v expose=%v", overview.ProductionLocked, overview.ExposeDevToolsEffective)
		}
		if len(overview.Tools) == 0 {
			t.Fatalf("expected non-empty static tools overview")
		}
	})
}

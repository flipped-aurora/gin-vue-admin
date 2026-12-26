package config

import (
	"reflect"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestMCPProductionSafetyLockAndToolFilters(t *testing.T) {
	oldGinMode := gin.Mode()
	t.Cleanup(func() { gin.SetMode(oldGinMode) })
	gin.SetMode(gin.DebugMode)
	t.Setenv("GIN_MODE", "")

	mcpCfg := MCP{
		ExposeMode:     MCPExposeModeBoth,
		ExposeDevTools: true,
		EnabledTools:   []string{" list_all_apis ", "gva_execute", "list_all_apis", ""},
		DisabledTools:  []string{"gva_execute", " "},
		ToolAuthorityIDs: map[string][]uint{
			"list_all_apis": {888, 0, 9528, 888},
		},
	}

	// 非显式 dev/test 环境：IsExplicitDevOrTestEnv 返回 false（供风险提示与渐进模式锁定），
	// 但 AllowsStaticDevTools 不再因未声明环境而硬锁死，由 ExposeDevTools 开关决定。
	for _, env := range []string{"", "prod", "production", "staging"} {
		t.Setenv("GVA_ENV", env)
		if IsExplicitDevOrTestEnv() {
			t.Fatalf("expected IsExplicitDevOrTestEnv=false for GVA_ENV=%q", env)
		}
		if !mcpCfg.AllowsStaticDevTools() {
			t.Fatalf("expected AllowsStaticDevTools=true when ExposeDevTools=true for GVA_ENV=%q", env)
		}
		if (MCP{ExposeDevTools: false}).AllowsStaticDevTools() {
			t.Fatalf("expected AllowsStaticDevTools=false by default when ExposeDevTools=false")
		}
		if got := mcpCfg.EffectiveExposeModeForEnv(); got != MCPExposeModeProgressive {
			t.Fatalf("expected progressive for GVA_ENV=%q, got %q", env, got)
		}
	}

	// 显式 dev 环境生效
	t.Setenv("GVA_ENV", "dev")
	if !mcpCfg.AllowsStaticDevTools() {
		t.Fatalf("expected AllowsStaticDevTools=true for GVA_ENV=dev")
	}

	// 黑名单优先于白名单
	if mcpCfg.IsStaticToolEnabledByConfig("gva_execute") {
		t.Fatalf("expected disabled_tools to override enabled_tools for gva_execute")
	}
	if !mcpCfg.IsStaticToolEnabledByConfig("list_all_apis") {
		t.Fatalf("expected list_all_apis to be allowed by enabled_tools")
	}
	if mcpCfg.IsStaticToolEnabledByConfig("create_api") {
		t.Fatalf("expected create_api not in enabled_tools to be rejected")
	}

	// 角色白名单去重与 0 值过滤
	if got := mcpCfg.EffectiveToolAuthorityIDs("list_all_apis"); !reflect.DeepEqual(got, []uint{888, 9528}) {
		t.Fatalf("unexpected EffectiveToolAuthorityIDs: %+v", got)
	}

	// 运行时策略归一化
	tr := true
	policy := MCPStaticToolPolicy{
		ExposeDevTools: &tr,
		EnabledTools:   []string{" a ", "a", ""},
		DisabledTools:  []string{" b ", ""},
		ToolOverrides:  map[string]bool{" c ": false, " ": true},
		ToolRoles:      map[string][]uint{" c ": {0, 100, 100, 888}, "empty": {0}},
	}.Normalize()
	if !reflect.DeepEqual(policy.EnabledTools, []string{"a"}) {
		t.Fatalf("unexpected EnabledTools: %+v", policy.EnabledTools)
	}
	if !reflect.DeepEqual(policy.DisabledTools, []string{"b"}) {
		t.Fatalf("unexpected DisabledTools: %+v", policy.DisabledTools)
	}
	if v, ok := policy.ToolOverrides["c"]; !ok || v {
		t.Fatalf("unexpected ToolOverrides: %+v", policy.ToolOverrides)
	}
	if !reflect.DeepEqual(policy.ToolRoles["c"], []uint{100, 888}) {
		t.Fatalf("unexpected ToolRoles: %+v", policy.ToolRoles)
	}
	if _, exists := policy.ToolRoles["empty"]; exists {
		t.Fatalf("expected empty role slice to be dropped")
	}
}

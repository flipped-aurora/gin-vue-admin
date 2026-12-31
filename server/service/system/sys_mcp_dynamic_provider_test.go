package system

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	sysModel "github.com/flipped-aurora/gin-vue-admin/server/model/system"
	pluginv2 "github.com/flipped-aurora/gin-vue-admin/server/utils/plugin/v2"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestMcpCatalogServiceDynamicCapabilityProviders(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open memory sqlite: %v", err)
	}
	if err := db.AutoMigrate(&sysModel.SysApi{}); err != nil {
		t.Fatalf("automigrate sys_apis: %v", err)
	}

	oldDB := global.GVA_DB
	oldEnforce := mcpCasbinEnforceFunc
	oldDigest := mcpCasbinPolicyDigestFunc
	global.GVA_DB = db
	t.Cleanup(func() {
		global.GVA_DB = oldDB
		mcpCasbinEnforceFunc = oldEnforce
		mcpCasbinPolicyDigestFunc = oldDigest
	})

	mcpCasbinEnforceFunc = func(authorityID uint, path, method string) (bool, error) {
		if authorityID == 100 {
			return (path == "/dynData/contract/list" && method == http.MethodGet) ||
				(path == "/dynData/contract/create" && method == http.MethodPost) ||
				(path == "/dynData/contract/dup" && method == http.MethodGet), nil
		}
		return false, nil
	}
	mcpCasbinPolicyDigestFunc = func(authorityID uint) string {
		return "digest-100"
	}

	const (
		mainProvider  = "open-test-main"
		errProvider   = "open-test-err"
		panicProvider = "open-test-panic"
		invOK         = "open-test-inv-ok"
		invPanic      = "open-test-inv-panic"
	)
	t.Cleanup(func() {
		pluginv2.UnregisterDynamicCapabilityProvider(mainProvider)
		pluginv2.UnregisterDynamicCapabilityProvider(errProvider)
		pluginv2.UnregisterDynamicCapabilityProvider(panicProvider)
		pluginv2.UnregisterDynamicCapabilityInvalidator(invOK)
		pluginv2.UnregisterDynamicCapabilityInvalidator(invPanic)
	})

	var invCalls atomic.Int32
	pluginv2.RegisterDynamicCapabilityInvalidator(invPanic, func() { panic("inv boom") })
	pluginv2.RegisterDynamicCapabilityInvalidator(invOK, func() { invCalls.Add(1) })

	pluginv2.RegisterDynamicCapabilityProvider(errProvider, func(context.Context, pluginv2.DynamicCapabilityCaller) (pluginv2.DynamicCapabilityResult, error) {
		return pluginv2.DynamicCapabilityResult{}, errors.New("broken provider")
	})
	pluginv2.RegisterDynamicCapabilityProvider(panicProvider, func(context.Context, pluginv2.DynamicCapabilityCaller) (pluginv2.DynamicCapabilityResult, error) {
		panic("provider panic")
	})
	pluginv2.RegisterDynamicCapabilityProvider(mainProvider, func(context.Context, pluginv2.DynamicCapabilityCaller) (pluginv2.DynamicCapabilityResult, error) {
		return pluginv2.DynamicCapabilityResult{
			Digest: "v1",
			Modules: []pluginv2.DynamicCapabilityModule{
				{Name: "dyn.contract", Label: "合同台账"},
			},
			Commands: []pluginv2.DynamicCapabilityCommand{
				// 非法：系统保留名
				{CommandName: "execute_gva_api", ApiGroup: "dyn.contract", Method: http.MethodGet, Path: "/dynData/contract/list"},
				// 非法：路径穿越与外部 URL
				{CommandName: "bad.traversal", ApiGroup: "dyn.contract", Method: http.MethodGet, Path: "/dynData/../secret"},
				{CommandName: "bad.ssrf", ApiGroup: "dyn.contract", Method: http.MethodGet, Path: "https://evil.invalid/x"},
				// 未授权路径（Casbin 拒绝）
				{CommandName: "dyn.contract.secret", ApiGroup: "dyn.contract", Method: http.MethodGet, Path: "/dynData/contract/secret"},
				// 合法读命令
				{
					CommandName: "dyn.contract.list",
					ApiGroup:    "dyn.contract",
					Method:      http.MethodGet,
					Path:        "/dynData/contract/list",
					Summary:     "查询合同台账",
					Parameters: []pluginv2.DynamicCapabilityParameter{
						{Name: "page", Field: "page", Location: "query", Type: "integer", Description: "页码"},
					},
				},
				// 合法同名命令（自动去重为 -2）
				{
					CommandName: "dyn.contract.list",
					ApiGroup:    "dyn.contract",
					Method:      http.MethodGet,
					Path:        "/dynData/contract/dup",
					Summary:     "合同台账导出列表",
				},
				// 合法写命令（留空 RiskLevel，验证保守默认需审批）
				{
					CommandName: "dyn.contract.create",
					ApiGroup:    "dyn.contract",
					Method:      http.MethodPost,
					Path:        "/dynData/contract/create",
					Summary:     "新建合同",
				},
			},
		}, nil
	})

	svc := &McpCatalogService{}
	cat1, err := svc.GetCallerCapabilities(context.Background(), McpCallerIdentity{
		UserID:      1,
		Username:    "ops",
		AuthorityID: 100,
	}, true)
	if err != nil {
		t.Fatalf("GetCallerCapabilities failed: %v", err)
	}
	if len(cat1.Modules) != 1 || cat1.Modules[0].Label != "合同台账" || cat1.Modules[0].ApiCount != 3 || cat1.Modules[0].ReadOnlyCount != 2 || cat1.Modules[0].WriteCount != 1 {
		t.Fatalf("unexpected modules: %+v", cat1.Modules)
	}
	if len(cat1.Commands) != 3 {
		t.Fatalf("expected 3 allowed commands, got %d (%+v)", len(cat1.Commands), cat1.Commands)
	}

	byName := make(map[string]int, len(cat1.Commands))
	for i, c := range cat1.Commands {
		byName[c.CommandName] = i
	}
	if _, ok := byName["dyn.contract.list"]; !ok {
		t.Fatalf("missing dyn.contract.list")
	}
	if _, ok := byName["dyn.contract.list-2"]; !ok {
		t.Fatalf("missing deduplicated dyn.contract.list-2")
	}
	createIdx, ok := byName["dyn.contract.create"]
	if !ok {
		t.Fatalf("missing dyn.contract.create")
	}
	createCmd := cat1.Commands[createIdx]
	if createCmd.ReadOnly || !createCmd.RequiresApproval || createCmd.RiskLevel != "medium" {
		t.Fatalf("expected conservative write defaults, got %+v", createCmd)
	}
	if len(cat1.Commands[byName["dyn.contract.list"]].Parameters) != 1 {
		t.Fatalf("expected parameters when includeSchemas=true")
	}

	// includeSchemas=false 裁剪参数
	catNoSchema, err := svc.GetCallerCapabilities(context.Background(), McpCallerIdentity{
		UserID:      1,
		Username:    "ops",
		AuthorityID: 100,
	}, false)
	if err != nil {
		t.Fatalf("GetCallerCapabilities includeSchemas=false failed: %v", err)
	}
	for _, c := range catNoSchema.Commands {
		if len(c.Parameters) != 0 {
			t.Fatalf("expected empty parameters when includeSchemas=false, got %+v", c.Parameters)
		}
	}

	// NotifyDynamicCapabilitiesChanged 触发失效回调并改变 CatalogVersion
	before := invCalls.Load()
	pluginv2.NotifyDynamicCapabilitiesChanged()
	if invCalls.Load() != before+1 {
		t.Fatalf("expected invalidator to be invoked once")
	}
	cat2, err := svc.GetCallerCapabilities(context.Background(), McpCallerIdentity{
		UserID:      1,
		Username:    "ops",
		AuthorityID: 100,
	}, true)
	if err != nil {
		t.Fatalf("GetCallerCapabilities second call failed: %v", err)
	}
	if cat1.CatalogVersion == cat2.CatalogVersion {
		t.Fatalf("expected CatalogVersion to change after NotifyDynamicCapabilitiesChanged")
	}
}

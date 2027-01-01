package system

import (
	"context"
	"testing"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	sysModel "github.com/flipped-aurora/gin-vue-admin/server/model/system"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestMcpCatalogServiceGetCallerCapabilities(t *testing.T) {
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

	apis := []sysModel.SysApi{
		{Path: "/api/getApiList", Description: "分页获取API列表", ApiGroup: "api", Method: "POST"},
		{Path: "/api/deleteApi", Description: "删除API", ApiGroup: "api", Method: "POST"},
		{Path: "/user/getUserInfo", Description: "获取用户信息", ApiGroup: "系统用户", Method: "GET"},
	}
	if err := db.Create(&apis).Error; err != nil {
		t.Fatalf("seed apis: %v", err)
	}

	// 模拟普通角色 999 仅允许 getApiList 与 getUserInfo；角色 998 仅允许 /autoCode/mcpStart
	mcpCasbinEnforceFunc = func(authorityID uint, path, method string) (bool, error) {
		if authorityID == 999 {
			return (path == "/api/getApiList" && method == "POST") || (path == "/user/getUserInfo" && method == "GET"), nil
		}
		if authorityID == 998 {
			return path == "/autoCode/mcpStart" && method == "POST", nil
		}
		return false, nil
	}
	mcpCasbinPolicyDigestFunc = func(authorityID uint) string {
		return "digest-999"
	}

	svc := &McpCatalogService{}
	catalog, err := svc.GetCallerCapabilities(context.Background(), McpCallerIdentity{
		UserID:      2,
		Username:    "operator",
		AuthorityID: 999,
	}, true)
	if err != nil {
		t.Fatalf("GetCallerCapabilities failed: %v", err)
	}

	if catalog.Edition != "community" {
		t.Fatalf("expected edition community, got %q", catalog.Edition)
	}
	if catalog.ServerVersion != global.Version {
		t.Fatalf("expected serverVersion %q, got %q", global.Version, catalog.ServerVersion)
	}
	if catalog.Features == nil || catalog.Features.ManagedConfig || catalog.Features.SsoTicket || catalog.Features.MultiRole || catalog.Features.DataScope {
		t.Fatalf("expected community features all false, got %+v", catalog.Features)
	}
	if len(catalog.Commands) != 2 {
		t.Fatalf("expected 2 allowed commands, got %d (%+v)", len(catalog.Commands), catalog.Commands)
	}
	if catalog.User.IsAdmin || catalog.User.CanStartMcp || catalog.User.CanRestartMcp {
		t.Fatalf("expected non-admin operator without start/restart permission")
	}

	starterCatalog, err := svc.GetCallerCapabilities(context.Background(), McpCallerIdentity{
		UserID:      3,
		Username:    "mcp-starter",
		AuthorityID: 998,
	}, false)
	if err != nil {
		t.Fatalf("GetCallerCapabilities starter failed: %v", err)
	}
	if !starterCatalog.User.CanStartMcp || starterCatalog.User.CanRestartMcp {
		t.Fatalf("expected role 998 to have CanStartMcp=true and CanRestartMcp=false, got %+v", starterCatalog.User)
	}

	// 验证读接口自动放行、写接口需确认
	for _, cmd := range catalog.Commands {
		if cmd.Path == "/user/getUserInfo" {
			if !cmd.ReadOnly || cmd.RequiresApproval {
				t.Fatalf("expected GET /user/getUserInfo to be readOnly without approval, got %+v", cmd)
			}
		}
		if cmd.Path == "/api/getApiList" {
			if cmd.ReadOnly || !cmd.RequiresApproval {
				t.Fatalf("expected POST /api/getApiList to require approval by conservative default, got %+v", cmd)
			}
		}
	}
}

package mcpTool

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/flipped-aurora/gin-vue-admin/server/config"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	systemRes "github.com/flipped-aurora/gin-vue-admin/server/model/system/response"
	"github.com/mark3labs/mcp-go/mcp"
)

func TestProgressiveMetaToolsAndAuthz(t *testing.T) {
	oldCfg := global.GVA_CONFIG.MCP
	t.Cleanup(func() {
		global.GVA_CONFIG.MCP = oldCfg
		defaultCapabilityClient.Clear()
	})

	t.Setenv("GVA_ENV", "prod")
	ttl := 0
	stateless := true
	global.GVA_CONFIG.MCP = config.MCP{
		Name:               "GVA_MCP",
		Version:            "v1.0.0",
		Path:               "/mcp",
		AuthHeader:         "x-token",
		ExposeMode:         config.MCPExposeModeBoth,
		ExposeDevTools:     false,
		CapabilityCacheTTL: &ttl,
		Stateless:          &stateless,
	}

	if global.GVA_CONFIG.MCP.AllowsStaticDevTools() {
		t.Fatalf("expected static dev tools to default to off when expose_dev_tools=false")
	}
	if mode := global.GVA_CONFIG.MCP.EffectiveExposeModeForEnv(); mode != config.MCPExposeModeProgressive {
		t.Fatalf("expected progressive mode in prod env, got %q", mode)
	}

	var receivedPath string
	var receivedBody map[string]any
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case callerCapabilitiesEndpoint:
			if r.Header.Get("x-token") != "valid-token" {
				w.WriteHeader(http.StatusUnauthorized)
				_ = json.NewEncoder(w).Encode(map[string]any{"code": 7, "msg": "unauthorized"})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code": 0,
				"msg":  "获取成功",
				"data": systemRes.CallerCapabilityCatalog{
					CatalogVersion:    "cat-v1",
					PermissionVersion: "perm-v1",
					Edition:           "community",
					Features: &systemRes.CallerCapabilityFeatures{
						ManagedConfig: false,
						SsoTicket:     false,
						MultiRole:     false,
						DataScope:     false,
					},
					User: systemRes.CallerCapabilityUser{
						ID:           1,
						Username:     "admin",
						AuthorityIDs: []uint{888},
						IsAdmin:      true,
					},
					Modules: []systemRes.CallerCapabilityModule{
						{Name: "api", Label: "api", ApiCount: 1, ReadOnlyCount: 0, WriteCount: 1},
					},
					Commands: []systemRes.CallerCapabilityCommand{
						{
							CommandName: "api-list",
							ApiID:       10,
							ApiGroup:    "api",
							Method:      "POST",
							Path:        "/api/getApiList",
							Summary:     "分页获取API列表",
							ContentType: "application/json",
							Parameters: []systemRes.McpManifestParameter{
								{Name: "page", Field: "page", Type: "integer", Required: true, Location: "body"},
								{Name: "pageSize", Field: "pageSize", Type: "integer", Required: true, Location: "body"},
							},
						},
					},
				},
			})
		case "/api/getApiList":
			receivedPath = r.URL.Path
			_ = json.NewDecoder(r.Body).Decode(&receivedBody)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code": 0,
				"msg":  "获取成功",
				"data": map[string]any{"total": 1, "list": []any{}},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer upstream.Close()
	global.GVA_CONFIG.MCP.UpstreamBaseURL = upstream.URL

	// 1. 测试 http auth 拦截无 token 与无效 token
	protected := withMCPHTTPAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if capabilitySnapshotFromContext(r.Context()) == nil {
			t.Errorf("expected capability snapshot in request context")
		}
		w.WriteHeader(http.StatusOK)
	}))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	protected.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/mcp", nil)
	req.Header.Set("x-token", "bad-token")
	protected.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for bad token, got %d", rec.Code)
	}

	// 2. 测试渐进式元工具调用 + 格式自纠偏
	snap, err := defaultCapabilityClient.Get(context.Background(), "valid-token", true)
	if err != nil {
		t.Fatalf("unexpected error fetching catalog: %v", err)
	}
	ctx := withCapabilitySnapshot(withAuthToken(context.Background(), "valid-token"), snap)

	// 2a. 传错字段名（page_size 而不是 pageSize）应触发自纠偏提示
	badReq := mcp.CallToolRequest{}
	badReq.Params.Name = metaToolExecuteGvaAPI
	badReq.Params.Arguments = map[string]any{
		"commandName": "api-list",
		"params": map[string]any{
			"page":      1,
			"page_size": 10,
		},
	}
	badRes, err := handleExecuteGvaAPI(ctx, badReq)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !badRes.IsError {
		t.Fatalf("expected format error result for unknown param page_size")
	}

	// 2b. 正确参数应转发至上游
	okReq := mcp.CallToolRequest{}
	okReq.Params.Name = metaToolExecuteGvaAPI
	okReq.Params.Arguments = map[string]any{
		"commandName": "api-list",
		"params": map[string]any{
			"page":     1,
			"pageSize": 10,
		},
	}
	okRes, err := handleExecuteGvaAPI(ctx, okReq)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if okRes.IsError {
		t.Fatalf("expected success tool result, got error: %+v", okRes.Content)
	}
	if receivedPath != "/api/getApiList" || receivedBody["pageSize"] != float64(10) {
		t.Fatalf("unexpected upstream request: path=%s body=%+v", receivedPath, receivedBody)
	}

	// 2c. 未授权命令名拒绝执行
	denyReq := mcp.CallToolRequest{}
	denyReq.Params.Name = metaToolExecuteGvaAPI
	denyReq.Params.Arguments = map[string]any{
		"commandName": "user-delete",
		"params":      map[string]any{},
	}
	denyRes, err := handleExecuteGvaAPI(ctx, denyReq)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !denyRes.IsError {
		t.Fatalf("expected permission denied for unauthorized command")
	}
}

package mcpTool

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/flipped-aurora/gin-vue-admin/server/config"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	pluginv2 "github.com/flipped-aurora/gin-vue-admin/server/utils/plugin/v2"
	mcpServer "github.com/mark3labs/mcp-go/server"
)

func init() {
	pluginv2.RegisterDynamicCapabilityInvalidator("mcp-capability-cache", ClearCapabilityCache)
}

func NewMCPServer() *mcpServer.MCPServer {
	cfg := global.GVA_CONFIG.MCP

	s := mcpServer.NewMCPServer(
		cfg.Name,
		cfg.Version,
		mcpServer.WithPromptCapabilities(false),
		mcpServer.WithToolFilter(mcpToolFilter),
		mcpServer.WithToolHandlerMiddleware(mcpToolAuthzMiddleware),
		mcpServer.WithHooks(newMCPAuthzHooks()),
	)

	global.GVA_MCP_SERVER = s
	RegisterEligibleStaticTools(s)

	mode := cfg.EffectiveExposeModeForEnv()
	if mode == config.MCPExposeModeProgressive || mode == config.MCPExposeModeBoth {
		registerMetaTools(s)
	}

	return s
}

func NewStreamableHTTPServer() *mcpServer.StreamableHTTPServer {
	cfg := global.GVA_CONFIG.MCP
	path := cfg.Path
	if path == "" {
		path = "/mcp"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	mux := http.NewServeMux()
	httpSrv := &http.Server{
		Handler: mux,
	}

	opts := []mcpServer.StreamableHTTPOption{
		mcpServer.WithHTTPContextFunc(WithHTTPRequestContext),
		mcpServer.WithStreamableHTTPServer(httpSrv),
		mcpServer.WithStateLess(cfg.EffectiveStateless()),
	}

	handler := mcpServer.NewStreamableHTTPServer(NewMCPServer(), opts...)
	mux.Handle(path, withMCPHTTPAuth(handler))
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status":           "ok",
			"edition":          "community",
			"env":              config.EffectiveEnv(),
			"productionLocked": !config.IsExplicitDevOrTestEnv(),
			"devToolsAllowed":  EffectiveExposeDevTools(nil),
			"exposeMode":       cfg.EffectiveExposeModeForEnv(),
			"stateless":        cfg.EffectiveStateless(),
		})
	})

	return handler
}

// NewEmbeddedHTTPHandler 返回可直接挂载到主 Gin 路由组（PublicGroup.Any("/mcp", ...)）上的 MCP Streamable HTTP Handler。
// 无论前端 Nginx 将后端 API 反代为何种前缀（/api、/prod-api、/backend 或独立子域），
// 客户端只需沿着同一 API 入口访问 ${serverUrl}/mcp 即可连通，无需额外配置独立 8889 端口反代。
func NewEmbeddedHTTPHandler() http.Handler {
	cfg := global.GVA_CONFIG.MCP
	opts := []mcpServer.StreamableHTTPOption{
		mcpServer.WithHTTPContextFunc(WithHTTPRequestContext),
		mcpServer.WithStateLess(cfg.EffectiveStateless()),
	}
	handler := mcpServer.NewStreamableHTTPServer(NewMCPServer(), opts...)
	return withMCPHTTPAuth(handler)
}

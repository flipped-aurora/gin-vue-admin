package mcpTool

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/flipped-aurora/gin-vue-admin/server/config"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	mcpServer "github.com/mark3labs/mcp-go/server"
)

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
	if cfg.AllowsStaticDevTools() {
		RegisterAllTools(s)
	}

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
			"devToolsAllowed":  cfg.AllowsStaticDevTools(),
			"exposeMode":       cfg.EffectiveExposeModeForEnv(),
			"stateless":        cfg.EffectiveStateless(),
		})
	})

	return handler
}

package config

import (
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	MCPExposeModeProgressive    = "progressive"
	MCPExposeModeFilteredNative = "filtered_native"
	MCPExposeModeBoth           = "both"

	MCPCatalogSourceAuto         = "auto"
	MCPCatalogSourceBindingsOnly = "bindings_only"

	defaultMCPCapabilityCacheTTL = 30 * time.Second
)

type MCP struct {
	Name               string `mapstructure:"name" json:"name" yaml:"name"`
	Version            string `mapstructure:"version" json:"version" yaml:"version"`
	Path               string `mapstructure:"path" json:"path" yaml:"path"`
	Addr               int    `mapstructure:"addr" json:"addr" yaml:"addr"`
	BaseURL            string `mapstructure:"base_url" json:"base_url" yaml:"base_url"`
	PublicURL          string `mapstructure:"public_url" json:"public_url" yaml:"public_url"`
	UpstreamBaseURL    string `mapstructure:"upstream_base_url" json:"upstream_base_url" yaml:"upstream_base_url"`
	AuthHeader         string `mapstructure:"auth_header" json:"auth_header" yaml:"auth_header"`
	RequestTimeout     int    `mapstructure:"request_timeout" json:"request_timeout" yaml:"request_timeout"`
	ExposeMode         string `mapstructure:"expose_mode" json:"expose_mode" yaml:"expose_mode"`
	CatalogSource      string `mapstructure:"catalog_source" json:"catalog_source" yaml:"catalog_source"`
	ExposeDevTools     bool   `mapstructure:"expose_dev_tools" json:"expose_dev_tools" yaml:"expose_dev_tools"`
	DevAuthorityIDs    []uint `mapstructure:"dev_authority_ids" json:"dev_authority_ids" yaml:"dev_authority_ids"`
	CapabilityCacheTTL *int   `mapstructure:"capability_cache_ttl" json:"capability_cache_ttl" yaml:"capability_cache_ttl"`
	Stateless          *bool  `mapstructure:"stateless" json:"stateless" yaml:"stateless"`

	// Deprecated fields kept for backward compatibility with older configs.
	SSEPath     string `mapstructure:"sse_path" json:"sse_path" yaml:"sse_path"`
	MessagePath string `mapstructure:"message_path" json:"message_path" yaml:"message_path"`
	UrlPrefix   string `mapstructure:"url_prefix" json:"url_prefix" yaml:"url_prefix"`
	Separate    bool   `mapstructure:"separate" json:"separate" yaml:"separate"`
}

// EffectiveEnv 返回生效的应用运行环境标识（优先读取 GVA_ENV），统一转为小写。
func EffectiveEnv() string {
	return strings.ToLower(strings.TrimSpace(os.Getenv("GVA_ENV")))
}

// IsExplicitDevOrTestEnv 仅当显式声明为开发/测试环境且未运行在 GIN release 模式时返回 true。
// 未配置 GVA_ENV 或配置为 prod/staging 等其它值时一律按安全态（非开发态）处理。
func IsExplicitDevOrTestEnv() bool {
	if strings.EqualFold(strings.TrimSpace(os.Getenv("GIN_MODE")), gin.ReleaseMode) || gin.Mode() == gin.ReleaseMode {
		return false
	}
	switch EffectiveEnv() {
	case "dev", "development", "test", "testing", "local":
		return true
	default:
		return false
	}
}

// EffectiveCatalogSource 返回能力目录来源策略，开源版默认 auto（自动发现当前角色有权限的 sys_apis）。
func (m MCP) EffectiveCatalogSource() string {
	if strings.EqualFold(strings.TrimSpace(m.CatalogSource), MCPCatalogSourceBindingsOnly) {
		return MCPCatalogSourceBindingsOnly
	}
	return MCPCatalogSourceAuto
}

// EffectiveExposeMode 返回配置的暴露模式，未配置或非法时默认 progressive。
func (m MCP) EffectiveExposeMode() string {
	switch strings.ToLower(strings.TrimSpace(m.ExposeMode)) {
	case MCPExposeModeFilteredNative:
		return MCPExposeModeFilteredNative
	case MCPExposeModeBoth:
		return MCPExposeModeBoth
	default:
		return MCPExposeModeProgressive
	}
}

// EffectiveExposeModeForEnv 结合运行环境返回最终生效的暴露模式：
// 非显式 dev/test 环境强制锁定为渐进式服务发现模式（progressive），防止误配暴露原生直出工具。
func (m MCP) EffectiveExposeModeForEnv() string {
	if !IsExplicitDevOrTestEnv() {
		return MCPExposeModeProgressive
	}
	return m.EffectiveExposeMode()
}

// AllowsStaticDevTools 判断当前运行环境与配置是否允许暴露 GVA 原生静态开发期 MCP 工具。
// 非显式 dev/test 环境一律硬拒绝，即使配置文件误开了 expose_dev_tools: true 也不生效。
func (m MCP) AllowsStaticDevTools() bool {
	return IsExplicitDevOrTestEnv() && m.ExposeDevTools
}

// EffectiveStateless 返回是否开启无状态 Streamable HTTP 模式，默认 true。
func (m MCP) EffectiveStateless() bool {
	if m.Stateless == nil {
		return true
	}
	return *m.Stateless
}

// EffectiveCapabilityCacheTTL 返回能力目录缓存 TTL；未配置默认 30s，显式 <= 0 表示关闭缓存。
func (m MCP) EffectiveCapabilityCacheTTL() time.Duration {
	if m.CapabilityCacheTTL == nil {
		return defaultMCPCapabilityCacheTTL
	}
	if *m.CapabilityCacheTTL <= 0 {
		return 0
	}
	return time.Duration(*m.CapabilityCacheTTL) * time.Second
}

// EffectiveDevAuthorityIDs 返回允许使用静态开发工具的角色 ID 白名单，默认 [888]。
func (m MCP) EffectiveDevAuthorityIDs() []uint {
	out := make([]uint, 0, len(m.DevAuthorityIDs))
	seen := make(map[uint]struct{}, len(m.DevAuthorityIDs))
	for _, id := range m.DevAuthorityIDs {
		if id == 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	if len(out) == 0 {
		return []uint{888}
	}
	return out
}

// EffectiveAuthHeader 返回 MCP 鉴权请求头名称，默认 x-token。
func (m MCP) EffectiveAuthHeader() string {
	if h := strings.TrimSpace(m.AuthHeader); h != "" {
		return h
	}
	return "x-token"
}

// EffectivePublicURL 返回对外暴露给外部客户端（如 Harness）的 MCP URL。
// 优先使用 public_url，其次回退显式配置的 base_url；两者均未配置时返回空串，避免默认泄露 127.0.0.1。
func (m MCP) EffectivePublicURL() string {
	if u := strings.TrimSpace(m.PublicURL); u != "" {
		return strings.TrimRight(u, "/")
	}
	if u := strings.TrimSpace(m.BaseURL); u != "" {
		return strings.TrimRight(u, "/")
	}
	return ""
}

package mcpTool

import (
	"strings"
	"sync"

	"github.com/flipped-aurora/gin-vue-admin/server/config"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
)

var (
	runtimeStaticPolicyMu sync.RWMutex
	runtimeStaticPolicy   config.MCPStaticToolPolicy
)

func isExplicitDevOrTestEnv() bool {
	return config.IsExplicitDevOrTestEnv()
}

func effectiveAppEnv() string {
	return config.EffectiveEnv()
}

// GetRuntimeStaticToolPolicy 返回进程内当前生效的运行时静态工具策略副本。
func GetRuntimeStaticToolPolicy() config.MCPStaticToolPolicy {
	runtimeStaticPolicyMu.RLock()
	defer runtimeStaticPolicyMu.RUnlock()
	return runtimeStaticPolicy.Normalize()
}

// SetRuntimeStaticToolPolicy 更新进程内运行时静态工具策略（立即生效，无需重启 MCP）。
func SetRuntimeStaticToolPolicy(policy config.MCPStaticToolPolicy) {
	normalized := policy.Normalize()
	runtimeStaticPolicyMu.Lock()
	runtimeStaticPolicy = normalized
	runtimeStaticPolicyMu.Unlock()
}

// ResetRuntimeStaticToolPolicy 清空进程内运行时静态工具策略（供测试或重置使用）。
func ResetRuntimeStaticToolPolicy() {
	runtimeStaticPolicyMu.Lock()
	runtimeStaticPolicy = config.MCPStaticToolPolicy{}
	runtimeStaticPolicyMu.Unlock()
}

// ClearCapabilityCache 主动清空 MCP 能力目录缓存，使最新静态工具策略与权限立即生效。
func ClearCapabilityCache() {
	defaultCapabilityClient.Clear()
}

func resolveActiveStaticPolicy(snap *callerCapabilitySnapshot) config.MCPStaticToolPolicy {
	if snap != nil && snap.Catalog.StaticToolPolicy != nil {
		return snap.Catalog.StaticToolPolicy.Normalize()
	}
	return GetRuntimeStaticToolPolicy()
}

// EffectiveExposeDevTools 判断结合静态配置与运行时策略后，当前是否开启 dev 类静态工具。
// 安全默认值为 false；非 dev/test 环境仅作风险提示，不再硬锁死，由用户自主决定开启或关闭。
func EffectiveExposeDevTools(policy *config.MCPStaticToolPolicy) bool {
	if policy != nil {
		if policy.ExposeDevTools != nil {
			return *policy.ExposeDevTools
		}
		return global.GVA_CONFIG.MCP.ExposeDevTools
	}
	runtimePolicy := GetRuntimeStaticToolPolicy()
	if runtimePolicy.ExposeDevTools != nil {
		return *runtimePolicy.ExposeDevTools
	}
	return global.GVA_CONFIG.MCP.ExposeDevTools
}

// StaticToolDecision 描述静态工具在全局环境/开关/角色层面的判定结果。
type StaticToolDecision struct {
	Allowed               bool
	Category              ToolCategory
	Reason                string
	EffectiveAuthorityIDs []uint
}

// EvaluateStaticToolGlobal 评估单个静态工具在当前环境、配置与运行时策略下是否全局启用，
// 并返回其生效的角色白名单（空切片表示业务工具不限角色，仅需登录认证）。
func EvaluateStaticToolGlobal(name string, policy config.MCPStaticToolPolicy) StaticToolDecision {
	entry, ok := getRegisteredStaticTool(name)
	if !ok {
		return StaticToolDecision{
			Allowed:  false,
			Category: ToolCategoryDev,
			Reason:   "静态工具未注册",
		}
	}

	cfg := global.GVA_CONFIG.MCP
	category := entry.meta.Category
	roles := resolveStaticToolAuthorityIDs(name, entry.meta, cfg, policy)

	// Gate 1: 开发向静态工具总开关（默认关闭，用户可按需在配置或运行时开启，非 dev/test 环境仅提示风险不锁死）
	if category == ToolCategoryDev && !EffectiveExposeDevTools(&policy) {
		return StaticToolDecision{
			Allowed:               false,
			Category:              category,
			Reason:                "当前未开启开发向静态 MCP 工具（expose_dev_tools=false）",
			EffectiveAuthorityIDs: roles,
		}
	}

	// Gate 2: 运行时单工具覆盖优先（允许用户在后台自由开关），其次回退运行时/配置黑白名单
	if override, hasOverride := policy.ToolOverrides[name]; hasOverride {
		if !override {
			return StaticToolDecision{
				Allowed:               false,
				Category:              category,
				Reason:                "该静态工具已在后台运行时关闭",
				EffectiveAuthorityIDs: roles,
			}
		}
		return StaticToolDecision{
			Allowed:               true,
			Category:              category,
			EffectiveAuthorityIDs: roles,
		}
	}
	if cfg.IsStaticToolDisabledByConfig(name) {
		return StaticToolDecision{
			Allowed:               false,
			Category:              category,
			Reason:                "该静态工具在配置 disabled_tools 中默认禁用（可通过运行时开关覆盖）",
			EffectiveAuthorityIDs: roles,
		}
	}
	if containsToolName(policy.DisabledTools, name) {
		return StaticToolDecision{
			Allowed:               false,
			Category:              category,
			Reason:                "该静态工具已在运行时黑名单中禁用",
			EffectiveAuthorityIDs: roles,
		}
	}
	if len(policy.EnabledTools) > 0 {
		if !containsToolName(policy.EnabledTools, name) {
			return StaticToolDecision{
				Allowed:               false,
				Category:              category,
				Reason:                "该静态工具不在运行时白名单 enabledTools 中",
				EffectiveAuthorityIDs: roles,
			}
		}
		return StaticToolDecision{
			Allowed:               true,
			Category:              category,
			EffectiveAuthorityIDs: roles,
		}
	}
	if !cfg.IsStaticToolEnabledByConfig(name) {
		return StaticToolDecision{
			Allowed:               false,
			Category:              category,
			Reason:                "该静态工具不在配置 enabled_tools 白名单中",
			EffectiveAuthorityIDs: roles,
		}
	}

	return StaticToolDecision{
		Allowed:               true,
		Category:              category,
		EffectiveAuthorityIDs: roles,
	}
}

// EvaluateStaticToolForCaller 结合当前调用者身份快照与策略判定是否允许看到/调用指定静态工具。
func EvaluateStaticToolForCaller(snap *callerCapabilitySnapshot, name string) StaticToolDecision {
	if snap == nil {
		return StaticToolDecision{
			Allowed:  false,
			Category: ToolCategoryDev,
			Reason:   "缺少调用者身份上下文",
		}
	}
	policy := resolveActiveStaticPolicy(snap)
	decision := EvaluateStaticToolGlobal(name, policy)
	if !decision.Allowed {
		return decision
	}

	// Gate 3: 角色级访问控制
	if len(decision.EffectiveAuthorityIDs) > 0 {
		if callerHasAnyAuthority(snap.Catalog.User.AuthorityIDs, decision.EffectiveAuthorityIDs) {
			return decision
		}
		// 兼容旧测试/自定义 IsAdmin 场景：当角色列表直接命中 dev_authority_ids 默认策略且调用者已判定为 IsAdmin 时放行
		if decision.Category == ToolCategoryDev &&
			len(policy.ToolRoles[name]) == 0 &&
			len(global.GVA_CONFIG.MCP.EffectiveToolAuthorityIDs(name)) == 0 &&
			snap.Catalog.User.IsAdmin {
			return decision
		}
		decision.Allowed = false
		decision.Reason = "当前用户角色无权调用该静态工具"
		return decision
	}

	if decision.Category == ToolCategoryDev && !snap.Catalog.User.IsAdmin {
		decision.Allowed = false
		decision.Reason = "当前用户无权调用内置开发工具"
		return decision
	}

	return decision
}

func resolveStaticToolAuthorityIDs(name string, meta ToolMeta, cfg config.MCP, policy config.MCPStaticToolPolicy) []uint {
	if roles := config.NormalizeMCPAuthorityIDs(policy.ToolRoles[name]); len(roles) > 0 {
		return roles
	}
	if roles := cfg.EffectiveToolAuthorityIDs(name); len(roles) > 0 {
		return roles
	}
	if roles := config.NormalizeMCPAuthorityIDs(meta.AuthorityIDs); len(roles) > 0 {
		return roles
	}
	if meta.Category == ToolCategoryDev {
		return cfg.EffectiveDevAuthorityIDs()
	}
	return nil
}

func callerHasAnyAuthority(callerRoles []uint, allowedRoles []uint) bool {
	if len(callerRoles) == 0 || len(allowedRoles) == 0 {
		return false
	}
	allowedSet := make(map[uint]struct{}, len(allowedRoles))
	for _, id := range allowedRoles {
		allowedSet[id] = struct{}{}
	}
	for _, id := range callerRoles {
		if _, ok := allowedSet[id]; ok {
			return true
		}
	}
	return false
}

func containsToolName(list []string, target string) bool {
	target = strings.TrimSpace(target)
	for _, item := range list {
		if strings.TrimSpace(item) == target {
			return true
		}
	}
	return false
}

// StaticToolStatusItem 描述管理后台展示的单个静态工具治理状态。
type StaticToolStatusItem struct {
	Name                  string `json:"name"`
	Description           string `json:"description"`
	Category              string `json:"category"`
	ReadOnly              bool   `json:"readOnly"`
	Destructive           bool   `json:"destructive"`
	ConfigDisabled        bool   `json:"configDisabled"`
	RuntimeEnabled        *bool  `json:"runtimeEnabled,omitempty"`
	EffectiveEnabled      bool   `json:"effectiveEnabled"`
	DisabledReason        string `json:"disabledReason,omitempty"`
	EffectiveAuthorityIDs []uint `json:"effectiveAuthorityIds"`
}

// StaticToolsOverview 描述静态 MCP 工具的全局治理视图与运行时策略。
type StaticToolsOverview struct {
	Env                     string                     `json:"env"`
	ProductionLocked        bool                       `json:"productionLocked"`
	ExposeDevToolsConfig    bool                       `json:"exposeDevToolsConfig"`
	ExposeDevToolsEffective bool                       `json:"exposeDevToolsEffective"`
	DevAuthorityIDs         []uint                     `json:"devAuthorityIds"`
	ConfigEnabledTools      []string                   `json:"configEnabledTools"`
	ConfigDisabledTools     []string                   `json:"configDisabledTools"`
	Policy                  config.MCPStaticToolPolicy `json:"policy"`
	Tools                   []StaticToolStatusItem     `json:"tools"`
}

// BuildStaticToolsOverview 汇总所有已注册静态工具的分类、配置、角色与当前生效状态。
func BuildStaticToolsOverview(policy config.MCPStaticToolPolicy) StaticToolsOverview {
	normalized := policy.Normalize()
	cfg := global.GVA_CONFIG.MCP
	registered := ListRegisteredStaticTools()
	tools := make([]StaticToolStatusItem, 0, len(registered))

	for _, meta := range registered {
		decision := EvaluateStaticToolGlobal(meta.Name, normalized)
		var runtimeOverride *bool
		if v, ok := normalized.ToolOverrides[meta.Name]; ok {
			val := v
			runtimeOverride = &val
		}
		roles := decision.EffectiveAuthorityIDs
		if roles == nil {
			roles = []uint{}
		}
		tools = append(tools, StaticToolStatusItem{
			Name:                  meta.Name,
			Description:           meta.Description,
			Category:              string(meta.Category),
			ReadOnly:              meta.ReadOnly,
			Destructive:           meta.Destructive,
			ConfigDisabled:        cfg.IsStaticToolDisabledByConfig(meta.Name),
			RuntimeEnabled:        runtimeOverride,
			EffectiveEnabled:      decision.Allowed,
			DisabledReason:        decision.Reason,
			EffectiveAuthorityIDs: roles,
		})
	}

	enabledCfg := cfg.EffectiveEnabledTools()
	if enabledCfg == nil {
		enabledCfg = []string{}
	}
	disabledCfg := cfg.EffectiveDisabledTools()
	if disabledCfg == nil {
		disabledCfg = []string{}
	}

	return StaticToolsOverview{
		Env:                     effectiveAppEnv(),
		ProductionLocked:        !isExplicitDevOrTestEnv(),
		ExposeDevToolsConfig:    cfg.ExposeDevTools,
		ExposeDevToolsEffective: EffectiveExposeDevTools(&normalized),
		DevAuthorityIDs:         cfg.EffectiveDevAuthorityIDs(),
		ConfigEnabledTools:      enabledCfg,
		ConfigDisabledTools:     disabledCfg,
		Policy:                  normalized,
		Tools:                   tools,
	}
}

package plugin

import (
	"context"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
)

// DynamicCapabilityCaller 描述请求能力目录的已认证调用者身份（跨开源版与授权版统一）。
type DynamicCapabilityCaller struct {
	UserID       uint
	Username     string
	MultiRole    bool
	AuthorityIDs []uint
}

// DynamicCapabilityParameter 描述动态能力命令的单个入参 Schema。
type DynamicCapabilityParameter struct {
	Name        string         `json:"name"`
	Flag        string         `json:"flag"`
	Type        string         `json:"type"`
	Required    bool           `json:"required"`
	Description string         `json:"description"`
	Location    string         `json:"location"`
	Field       string         `json:"field"`
	Format      string         `json:"format,omitempty"`
	Enum        []any          `json:"enum,omitempty"`
	Default     any            `json:"default,omitempty"`
	Example     any            `json:"example,omitempty"`
	Schema      map[string]any `json:"schema,omitempty"`
}

// DynamicCapabilityResponseField 描述动态能力命令的单个响应字段说明。
type DynamicCapabilityResponseField struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// DynamicCapabilityModule 描述动态能力命令所属业务模块的展示元数据。
type DynamicCapabilityModule struct {
	Name  string `json:"name"`  // 模块唯一分组标识（与命令的 ApiGroup 对应）
	Label string `json:"label"` // 模块中文展示名（如 "合同台账"）
}

// DynamicCapabilityCommand 描述插件在运行时动态注册的一条业务接口命令。
type DynamicCapabilityCommand struct {
	CommandName      string                           `json:"commandName"`
	ApiID            uint                             `json:"apiId,omitempty"`
	ApiGroup         string                           `json:"apiGroup"`
	Method           string                           `json:"method"`
	Path             string                           `json:"path"`
	Summary          string                           `json:"summary"`
	Description      string                           `json:"description,omitempty"`
	ContentType      string                           `json:"contentType,omitempty"`
	Title            string                           `json:"title,omitempty"`
	ReadOnly         bool                             `json:"readOnly"`
	Destructive      bool                             `json:"destructive"`
	Idempotent       bool                             `json:"idempotent"`
	OpenWorld        bool                             `json:"openWorld"`
	RiskLevel        string                           `json:"riskLevel,omitempty"`
	RequiresApproval bool                             `json:"requiresApproval"`
	Parameters       []DynamicCapabilityParameter     `json:"parameters,omitempty"`
	Response         []DynamicCapabilityResponseField `json:"response,omitempty"`
	ExampleParams    map[string]any                   `json:"exampleParams,omitempty"`
}

// DynamicCapabilityResult 描述动态能力提供者针对当前调用者返回的增量模块、命令与摘要。
type DynamicCapabilityResult struct {
	// Modules 可选：为动态命令所属 ApiGroup 提供中文展示名（Label）；
	// ApiCount / ReadOnlyCount / WriteCount 始终由核心按最终放行命令统一统计。
	Modules []DynamicCapabilityModule
	// Commands 当前调用者可见的动态能力命令列表，仍会经过核心路径校验、保留名拦截、风险默认值兜底与 Casbin 鉴权。
	Commands []DynamicCapabilityCommand
	// Digest 可选：参与 CatalogVersion 计算的版本指纹（如元数据版本号或更新时间）。
	Digest string
}

// DynamicCapabilityProvider 允许插件向 GVA MCP / Harness 能力目录注入运行时动态能力。
// 该接口同时兼容 gin-vue-admin（开源版）与 gin-vue-admin-licensed（授权版）。
type DynamicCapabilityProvider func(ctx context.Context, caller DynamicCapabilityCaller) (DynamicCapabilityResult, error)

// NamedDynamicCapabilityProvider 表示已注册的具名动态能力提供者快照项。
type NamedDynamicCapabilityProvider struct {
	Name     string
	Provider DynamicCapabilityProvider
}

var (
	dynamicCapProvidersMu       sync.RWMutex
	dynamicCapProviders         = make(map[string]DynamicCapabilityProvider)
	dynamicCapInvalidatorsMu    sync.RWMutex
	dynamicCapInvalidators      = make(map[string]func())
	dynamicCapabilityGeneration atomic.Uint64
)

// RegisterDynamicCapabilityProvider 注册一个运行时动态能力提供者（同名重复注册会覆盖旧值）。
// 注册后会自动递增动态目录代数并通知已注册的缓存失效器。
func RegisterDynamicCapabilityProvider(name string, provider DynamicCapabilityProvider) {
	cleanName := strings.TrimSpace(name)
	if cleanName == "" || provider == nil {
		return
	}
	dynamicCapProvidersMu.Lock()
	dynamicCapProviders[cleanName] = provider
	dynamicCapProvidersMu.Unlock()
	NotifyDynamicCapabilitiesChanged()
}

// UnregisterDynamicCapabilityProvider 注销指定名称的动态能力提供者并触发缓存失效。
func UnregisterDynamicCapabilityProvider(name string) {
	cleanName := strings.TrimSpace(name)
	if cleanName == "" {
		return
	}
	dynamicCapProvidersMu.Lock()
	_, existed := dynamicCapProviders[cleanName]
	delete(dynamicCapProviders, cleanName)
	dynamicCapProvidersMu.Unlock()
	if existed {
		NotifyDynamicCapabilitiesChanged()
	}
}

// ListDynamicCapabilityProviders 返回当前已注册的动态能力提供者名称快照（按字典序稳定排序）。
func ListDynamicCapabilityProviders() []string {
	dynamicCapProvidersMu.RLock()
	defer dynamicCapProvidersMu.RUnlock()
	names := make([]string, 0, len(dynamicCapProviders))
	for name := range dynamicCapProviders {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// SnapshotDynamicCapabilityProviders 返回按名称排序的已注册提供者快照，供能力目录构建器消费。
func SnapshotDynamicCapabilityProviders() []NamedDynamicCapabilityProvider {
	dynamicCapProvidersMu.RLock()
	defer dynamicCapProvidersMu.RUnlock()
	if len(dynamicCapProviders) == 0 {
		return nil
	}
	names := make([]string, 0, len(dynamicCapProviders))
	for name := range dynamicCapProviders {
		names = append(names, name)
	}
	sort.Strings(names)
	out := make([]NamedDynamicCapabilityProvider, 0, len(names))
	for _, name := range names {
		out = append(out, NamedDynamicCapabilityProvider{
			Name:     name,
			Provider: dynamicCapProviders[name],
		})
	}
	return out
}

// DynamicCapabilityGeneration 返回动态能力目录的全局变更代数，用于参与 CatalogVersion 计算。
func DynamicCapabilityGeneration() uint64 {
	return dynamicCapabilityGeneration.Load()
}

// RegisterDynamicCapabilityInvalidator 注册动态能力变更时的缓存失效回调（例如 server/mcp 清空能力快照缓存）。
func RegisterDynamicCapabilityInvalidator(name string, fn func()) {
	cleanName := strings.TrimSpace(name)
	if cleanName == "" || fn == nil {
		return
	}
	dynamicCapInvalidatorsMu.Lock()
	dynamicCapInvalidators[cleanName] = fn
	dynamicCapInvalidatorsMu.Unlock()
}

// UnregisterDynamicCapabilityInvalidator 注销指定名称的缓存失效回调。
func UnregisterDynamicCapabilityInvalidator(name string) {
	cleanName := strings.TrimSpace(name)
	if cleanName == "" {
		return
	}
	dynamicCapInvalidatorsMu.Lock()
	delete(dynamicCapInvalidators, cleanName)
	dynamicCapInvalidatorsMu.Unlock()
}

// NotifyDynamicCapabilitiesChanged 由动态插件在发布、更新或删除运行时实体/流程/表单后调用，
// 用于立刻递增 CatalogVersion 代数并通知 MCP 服务端清空能力目录缓存。
func NotifyDynamicCapabilitiesChanged() {
	dynamicCapabilityGeneration.Add(1)
	dynamicCapInvalidatorsMu.RLock()
	callbacks := make([]func(), 0, len(dynamicCapInvalidators))
	for _, fn := range dynamicCapInvalidators {
		callbacks = append(callbacks, fn)
	}
	dynamicCapInvalidatorsMu.RUnlock()
	for _, fn := range callbacks {
		func(cb func()) {
			defer func() {
				_ = recover()
			}()
			cb()
		}(fn)
	}
}

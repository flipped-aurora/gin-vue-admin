# MCP 动态能力目录扩展钩子（RegisterDynamicCapabilityProvider）

## 1. 定位与适用场景

默认情况下，GVA 的能力发现接口 `GET /mcpApi/getCallerCapabilities`（供 MCP 元工具与 GVA Harness 使用）基于**编译期静态接口**构建能力目录：从 `sys_apis` 发现接口，并从编译期生成的 `swagger.json` 提取参数 Schema。

对于**运行时动态产生业务接口或实体**的插件，其模块名与字段 Schema 在编译期并不存在，例如：

- **动态业务实体 / 无代码台账插件**（运行时热建表、增删字段、绑定字典与数据权限）
- **工作流 / 审批流插件**（按已发布流程定义动态生成发起/审批/查询命令）
- **低代码表单 / 问卷 / 工单插件**（按表单配置暴露动态提交与检索能力）
- **自定义 BI / 报表插件**（按已配置报表模板暴露带筛选参数的取数命令）

`RegisterDynamicCapabilityProvider` 定义在**开源版与授权版共用的标准插件包 `server/utils/plugin/v2`** 中。任何第三方/商业插件只需写**同一份代码**，即可同时兼容 **gin-vue-admin（开源版）** 与 **gin-vue-admin-licensed（授权版）**，无需改动 GVA 核心代码就能把运行时模块与完整参数 Schema 注入能力目录。

---

## 2. 暴露接口与类型契约

**跨版本统一包路径**：`github.com/flipped-aurora/gin-vue-admin/server/utils/plugin/v2`

（每个 v2 插件本来就会引入该包实现 `interfaces.Plugin` 与 `interfaces.Register`，零额外依赖。）

### 2.1 核心类型

```go
// DynamicCapabilityCaller 描述请求能力目录的已认证调用者身份（跨开源版与授权版统一）。
type DynamicCapabilityCaller struct {
	UserID       uint
	Username     string
	MultiRole    bool
	AuthorityIDs []uint
}

// DynamicCapabilityModule 描述动态能力命令所属业务模块的展示元数据。
type DynamicCapabilityModule struct {
	Name  string `json:"name"`  // 模块分组标识（与命令的 ApiGroup 对应）
	Label string `json:"label"` // 模块中文展示名（如 "合同台账"）
}

// DynamicCapabilityResult 描述动态能力提供者针对当前调用者返回的增量模块、命令与摘要。
type DynamicCapabilityResult struct {
	// Modules 可选：为动态命令所属 ApiGroup 提供中文展示名（Label）；
	// 未声明的 ApiGroup 自动以其自身作为 Label；
	// ApiCount / ReadOnlyCount / WriteCount 始终由核心按最终放行命令统一统计。
	Modules []DynamicCapabilityModule

	// Commands 当前调用者可见的动态能力命令列表。
	Commands []DynamicCapabilityCommand

	// Digest 可选：参与 CatalogVersion 计算的版本指纹（如元数据更新时间/版本号）。
	Digest string
}

// DynamicCapabilityProvider 由插件实现，按当前调用者身份返回运行时动态能力。
type DynamicCapabilityProvider func(
	ctx context.Context,
	caller DynamicCapabilityCaller,
) (DynamicCapabilityResult, error)
```

### 2.2 注册与失效函数

| 函数签名 | 职责 |
|---|---|
| `RegisterDynamicCapabilityProvider(name string, provider DynamicCapabilityProvider)` | 注册动态能力提供者（按 `name` 幂等覆盖）；注册时自动触发一次缓存失效 |
| `UnregisterDynamicCapabilityProvider(name string)` | 注销指定提供者并触发缓存失效（常用于测试清理或模块卸载） |
| `ListDynamicCapabilityProviders() []string` | 返回当前已注册提供者名称快照（字典序排序） |
| `RegisterDynamicCapabilityInvalidator(name string, fn func())` | 注册缓存失效回调（开源版与授权版 `server/mcp/server.go` 均已在 `init()` 中自动挂入 `ClearCapabilityCache`） |
| `UnregisterDynamicCapabilityInvalidator(name string)` | 注销指定缓存失效回调 |
| `NotifyDynamicCapabilitiesChanged()` | **插件在发布/变更/删除动态实体、流程或表单后调用**：立即递增 `CatalogVersion` 代数并触发所有失效回调清空 MCP 能力缓存 |

---

## 3. 插件接入示例（一份代码同时兼容开源版与授权版）

以下以「动态业务台账插件」为例，展示在 `initialize/` 或 `plugin.go` 中注册提供者，并在发布实体后刷新缓存的标准写法：

```go
package initialize

import (
	"context"
	"net/http"

	pluginv2 "github.com/flipped-aurora/gin-vue-admin/server/utils/plugin/v2"
)

func RegisterMcpCapabilities() {
	pluginv2.RegisterDynamicCapabilityProvider("dynamic-entity", func(
		ctx context.Context,
		caller pluginv2.DynamicCapabilityCaller,
	) (pluginv2.DynamicCapabilityResult, error) {
		// 1. 查询本插件已发布的动态实体元数据（注意透传 ctx）
		entities, versionDigest, err := loadPublishedEntities(ctx)
		if err != nil {
			return pluginv2.DynamicCapabilityResult{}, err
		}

		modules := make([]pluginv2.DynamicCapabilityModule, 0, len(entities))
		commands := make([]pluginv2.DynamicCapabilityCommand, 0, len(entities)*4)

		for _, entity := range entities {
			group := "dyn." + entity.Code
			modules = append(modules, pluginv2.DynamicCapabilityModule{
				Name:  group,
				Label: entity.Title, // 如 "合同台账"
			})

			commands = append(commands,
				pluginv2.DynamicCapabilityCommand{
					CommandName: group + ".list",
					ApiGroup:    group,
					Method:      http.MethodGet,
					Path:        "/dynData/" + entity.Code + "/list",
					Summary:     "分页查询" + entity.Title,
					ContentType: "application/json",
					Parameters:  buildQueryParameters(entity),
				},
				pluginv2.DynamicCapabilityCommand{
					CommandName: group + ".create",
					ApiGroup:    group,
					Method:      http.MethodPost,
					Path:        "/dynData/" + entity.Code + "/create",
					Summary:     "新建" + entity.Title + "记录",
					ContentType: "application/json",
					// 留空 RiskLevel/RequiresApproval 时核心会按 POST 自动兜底为 medium + 需审批
					Parameters: buildBodyParameters(entity),
				},
			)
		}

		return pluginv2.DynamicCapabilityResult{
			Modules:  modules,
			Commands: commands,
			Digest:   versionDigest,
		}, nil
	})
}

// OnDynamicEntityPublished 发布或修改动态实体结构后，立即通知能力目录与 MCP 缓存刷新。
func OnDynamicEntityPublished() {
	pluginv2.NotifyDynamicCapabilitiesChanged()
}
```

---

## 4. 两版本消费入口与核心护栏

- **开源版（`gin-vue-admin`）**：由 `server/service/system/sys_mcp_dynamic_provider.go` 消费 `pluginv2.SnapshotDynamicCapabilityProviders()`，在 `McpCatalogService.GetCallerCapabilities` 中合并，并通过单角色 Casbin 策略校验。
- **授权版（`gin-vue-admin-licensed`）**：由 `server/plugin/ai/service/sys_mcp_dynamic_provider.go` 消费 `pluginv2.SnapshotDynamicCapabilityProviders()`，在 `GetCallerCapabilities` 中合并，并通过多角色并集 Casbin 批量策略校验（同时保留 `ai/service.RegisterDynamicCapabilityProvider` 便捷桥接）。
- **MCP 缓存联动**：两版本的 `server/mcp/server.go` 均在 `init()` 中自动注册 `ClearCapabilityCache`。

核心统一强制执行以下 6 项安全与治理护栏：

1. **Casbin 强制鉴权**：每条动态命令的 `(Path, Method)` 均由核心校验当前调用者角色（开源版单角色 / 授权版多角色并集）；无权限的命令一律过滤，插件无法绕过权限边界。
2. **路径与方法白名单**：只允许以 `/` 开头的合法相对路径，拒绝 `..` 路径穿越、空白字符及 `http://`/`https://` 完整 URL；仅允许标准 HTTP 方法。
3. **保留工具名保护与重名去重**：拒绝与系统内置/保留工具名（如 `execute_gva_api`、`gva_execute`、`list_business_modules` 等）同名的命令；若与已有静态命令或其他插件命令重名，自动分配 `-2`、`-3` 后缀。
4. **写操作保守风险兜底**：若插件未显式提供合法的 `RiskLevel`（`low`/`medium`/`high`），核心按 HTTP 方法自动赋予保守默认注解（写操作默认需审批，`DELETE` 默认高危破坏性），防止漏填风险字段导致绕过审批。
5. **故障与 Panic 隔离**：提供者按名称字典序执行；单个提供者返回 `error` 或发生 `panic` 时只记录告警日志并跳过，不影响静态能力目录和其他健康插件。
6. **查询参数一致生效**：自动遵守 `IncludeSchemas`（为 `false` 时裁剪 `Parameters` 与 `Response`），授权版同时支持按模块 `Name` / 中文 `Label` 及 `Keyword` 过滤。

---

## 5. 插件开发注意事项

- **统一引入 `server/utils/plugin/v2`**：可销售或通用插件请直接调用 `pluginv2.RegisterDynamicCapabilityProvider` 与 `pluginv2.NotifyDynamicCapabilitiesChanged()`，不要直接依赖授权版专属包 `server/plugin/ai/service`。
- **路由必须真实存在并挂完整私有链**：钩子只负责声明“能力目录与参数 Schema”，实际执行时 MCP 仍通过 HTTP 请求落到插件自己的 Gin 路由，必须经过完整鉴权与 Casbin 中间件链。
- **发布动态模块时同步授权**：动态表或流程发布时，需确保目标角色在 Casbin 中对对应路径（精确路径或 `:entityCode` 通配路径）有权限，否则命令会被能力目录自动过滤。
- **及时调用 `NotifyDynamicCapabilitiesChanged()`**：凡涉及新增/删除实体、增改字段、调整枚举或停用模块的操作完成后，务必调用一次，避免 Harness / MCP 在 TTL 窗口内读到旧 Schema。
- **测试清理**：单元测试中注册临时提供者后，务必通过 `t.Cleanup(func() { pluginv2.UnregisterDynamicCapabilityProvider(name) })` 清理，避免污染同包其他测试。

# MCP 能力目录动态提供者扩展钩子（RegisterDynamicCapabilityProvider）

- **状态**：`done`
- **日期**：2026-12-31

## 需求目标

在开源版 `gin-vue-admin` 中同步提供与授权版完全一致的 `server/utils/plugin/v2` 动态能力目录扩展钩子（`RegisterDynamicCapabilityProvider` / `NotifyDynamicCapabilitiesChanged`），让面向插件市场销售的动态实体、工作流、表单、BI 等插件只需写一份代码，即可同时在开源版与授权版编译运行并接入 MCP / Harness 能力目录。

## 核心实现

- 新增 `server/utils/plugin/v2/capability_provider.go`（跨开源版与授权版统一的零依赖扩展契约与注册表）
- 新增 `server/service/system/sys_mcp_dynamic_provider.go` 并在 `server/service/system/sys_mcp_catalog.go` 的 `GetCallerCapabilities` 中合并动态能力（含 Casbin 鉴权、路径/方法校验、保留工具名拦截、写接口保守风险默认值、panic/错误隔离与 `CatalogVersion` 指纹）
- 更新 `server/mcp/server.go`，在 `init()` 中将 `ClearCapabilityCache` 注册为动态能力缓存失效器
- 新增单元测试 `server/service/system/sys_mcp_dynamic_provider_test.go`
- 同步开发者文档 `aiDoc/modules/mcp-dynamic-capability-provider.md`

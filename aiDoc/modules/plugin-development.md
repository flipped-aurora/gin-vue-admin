# 插件开发约束

## 后端插件结构

后端插件推荐保持以下结构：

- `api/`
- `config/`
- `initialize/`
- `model/`
- `model/request/`
- `router/`
- `service/`
- `plugin.go`

## 前端插件结构

前端插件推荐保持以下结构：

- `api/`
- `components/`
- `view/`
- `form/`
- `config.js` 或等价入口文件

## 插件入口约束

`plugin.go` 至少要承担以下职责：

- 实现项目要求的插件接口
- 在 `init()` 中完成插件注册
- 通过 `Register` 方法挂载路由
- 通过 `RouterPath` 返回插件根路径

## 插件设计原则

- 尽量自包含
- 保持可配置
- 预留扩展点
- 与主系统保持一致的风格与约定

## 动态能力目录扩展点（接入 MCP / Harness）

当插件提供**运行时动态生成**的业务能力（如动态实体/无代码表、工作流审批引擎、低代码表单、自定义报表等，接口参数无法在编译期写入 `swagger.json`）时，直接通过开源版与授权版共用的 `server/utils/plugin/v2` 包调用 `RegisterDynamicCapabilityProvider` 与 `NotifyDynamicCapabilitiesChanged()` 即可接入能力目录，一份插件代码同时兼容两个版本。完整契约、接入示例与安全护栏见 `aiDoc/modules/mcp-dynamic-capability-provider.md`。

## 推荐开发流程

1. 先明确插件边界与数据模型
2. 先完成后端模型、服务、接口与初始化
3. 再完成前端接口封装、页面与表单
4. 最后完成菜单、权限、联调与测试

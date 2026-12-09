# 远程 MCP 服务示例：Floo

## 这个服务是做什么的

Floo 是一个把 agent 构建的 Web 应用跑在生产环境的平台，提供托管、Postgres、人与 agent 的登录、定时任务、文件存储、密钥与日志。它的 MCP 服务是远程服务，使用 Streamable HTTP 传输，任何支持 `mcpServers` 配置的 MCP 客户端都可以直接接入，不需要本地安装。

- 服务地址：`https://api.getfloo.com/mcp`
- 鉴权：OAuth，或 `Authorization: Bearer <FLOO_KEY>`（`FLOO_KEY` 是用户的 Floo API Key）
- 文档：https://getfloo.com/docs/guides/mcp
- 代表性工具：`list_orgs`、`list_apps`、`create_app`、`plan_deploy`、`list_deploys`、`get_logs`、`set_env_var`

## 配置写法

沿用本项目 `buildMCPServerConfig`（`server/api/v1/system/auto_code_mcp.go`）生成的 `mcpServers` 结构，把 Floo 作为一个远程条目写进客户端配置：

```json
{
  "mcpServers": {
    "floo": {
      "url": "https://api.getfloo.com/mcp",
      "headers": {
        "Authorization": "Bearer ${FLOO_KEY}"
      }
    }
  }
}
```

## Go 客户端示例

本仓库的 `server/mcp/client.NewClient` 本身就是按远程 Streamable HTTP 服务设计的：传入服务地址与请求头即可连接。连接 Floo 的完整示例见 `server/mcp/client/floo_example_test.go`，它读取环境变量 `FLOO_KEY` 拼出 Bearer 请求头，连接后列出 Floo 暴露的工具；未设置 `FLOO_KEY` 时该测试会自动跳过。

注意：`NewClient` 会校验 initialize 返回的 `serverInfo.name` 与传入的 `serverName` 一致，Floo 当前返回的服务名为 `floo`。

## 必须记住的限制

- `FLOO_KEY` 是密钥，不要写死在代码或提交进仓库，只通过环境变量或客户端的密钥配置注入。
- 本示例只是把 Floo 作为外部远程 MCP 服务接入，不改变 GVA 自身 MCP 服务（`server/mcp/`）的工具注册与配置。

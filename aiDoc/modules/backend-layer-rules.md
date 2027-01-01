# 后端分层约束

## 总原则

- 严格遵守 `Router -> API -> Service -> Model` 依赖方向
- 禁止跨层直接调用
- `enter.go` 作为组装与暴露入口，避免循环引用

## Model 层

- 数据模型优先继承 `global.GVA_MODEL`
- 字段应补全清晰的 `json` 与 `gorm` 标签
- `ID`、`CreatedAt`、`UpdatedAt` 这些基础字段沿用项目现有约定
- 请求模型放在 `model/request/`
- 列表查询模型应定义 `XxxSearch`，并内嵌通用的 `request.PageInfo`

## 类型一致性

- 同一字段在模型、请求结构、响应结构、前端使用处必须保持一致
- 状态字段、ID 字段、枚举字段、时间字段是高风险字段，必须重点检查
- 若涉及指针类型与非指针类型互转，必须在 Service 层显式处理 `nil`

## Service 层

- 只承载业务逻辑，不处理 HTTP 语义
- 不要依赖 `gin.Context`
- 函数应返回业务结果和 `error`
- 每个模块在 `service/` 下建立独立文件，并在 `service/enter.go` 注册

## API 层

- 负责参数提取、参数校验、调用 Service 和统一响应
- 参数从哪里取，取决于前端怎么传、协议怎么设计、当前逻辑需要什么，以及哪个位置更合理
- 不要把绑定方式写死成某一种固定模板

### 常见参数来源

- JSON body
- Query string
- Path params
- `multipart/form-data`
- Header
- Cookie

### 常见取法

- JSON body: `ShouldBindJSON`
- Query: `ShouldBindQuery`、`c.Query(...)`、`c.DefaultQuery(...)`
- Path: `c.Param(...)`
- form-data / file upload: `c.FormFile(...)`、`c.DefaultPostForm(...)`、`c.Request.FormValue(...)`
- Header: `c.GetHeader(...)`、`c.Request.Header.Get(...)`
- Cookie: `c.Cookie(...)`

### 使用原则

- 绑定方式要与真实参数来源一致
- 不要为了套模板，把 Header / Cookie / Query / form-data 中的数据强行改成 body
- 认证、追踪、网关透传等信息，很多时候本来就应该从 Header 或 Cookie 获取
- 上传文件时，应按上传协议从 `multipart/form-data` 中取文件和附带字段

- 必须通过 `service.ServiceGroupApp` 访问服务层
- 必须使用项目统一的 `response` 包输出结果
- 每个对外 API 都必须写完整且准确的 Swagger 注释

## Router 层

- 负责路由分组、中间件挂载和处理函数绑定
- 必须通过 `api.ApiGroupApp` 引用 API 层
- 每个模块在 `router/` 下建立独立文件，并在 `router/enter.go` 注册

## Initialize 层

插件或模块若需要初始化入口，至少关注以下职责：

- `gorm.go`: 表结构迁移
- `router.go`: 路由注册
- `menu.go`: 菜单与权限初始化
- `viper.go`: 配置加载
- `api.go`: API 注册

## Swagger 约束

> Swagger 注释与结构体字段注释不仅服务于前端联调，也是 GVA MCP 能力目录与 Harness AI 发现接口、构造入参、解读返回结果的唯一依据。**注释含糊或缺失会直接导致 AI 漏查接口、猜错参数类型或误读统计口径。**

对外 API 的 Swagger 注释必须准确、完整地说明：

- 功能说明（`@Summary` + 必要时的 `@Description`）
- 请求参数与结构体字段含义
- 响应结构与返回字段含义
- 路由路径与所属模块分组（`@Tags`）
- 鉴权要求（`@Security`）

### 接口作用与口径要写清楚

- `@Summary` 必须明确写出**业务对象 + 动作**（例如「查询插件与授权成功订单（分页与经营汇总）」），不要只写「获取订单」「查询列表」这类泛泛描述
- 存在多模式分支、前置条件、特殊权限限制或与相近接口容易混淆时，必须补充 `@Description` 说明触发条件与口径差异
- 若某参数是**嵌套结构体/可选开关对象**，必须在 `@Summary`/`@Description` 与字段注释中明示其为对象（例如「传 `report` 对象开启经营报表模式，空对象 `{}` 也生效」），不要只写「传 report」以免调用方和 AI 误传布尔值 `true` 或字符串 `"1"`

### 请求与响应字段必须写清含义

Swag 会自动把 Go 结构体字段的行尾注释（`// ...`）抽取为 Swagger 的字段 `description`，所有请求（`model/.../request/`）与响应（`model/.../response/` 及对外返回的 Model）的业务字段必须补全清晰的中文注释：

- **枚举 / 状态字段**：必须逐值说明业务含义，不能只写 `binding:"oneof=..."` 而不解释（例如 `// 订单类型：plugin=插件订单，license=全部授权订单，self=单项目授权，unlimited=无限授权`）
- **日期 / 时间字段**：必须写明格式、边界（含/不含）与是否需成对传递（例如 `// 下单开始日期，格式 YYYY-MM-DD（含当日），需与 end 成对传递`）
- **金额 / 数量 / 时长等计量字段**：必须写明单位（例如 `// 订单实付金额（单位：分）`、`// 优惠金额（单位：元）`、`// 超时时间（单位：秒）`），杜绝因单位不明导致统计放大或缩小
- **嵌套对象 / 指针开关字段**：说明结构用途及省略 / 传空对象 `{}` 的语义差异
- **高频筛选与关键入参**：补充 `example:"..."` 标签，便于 Swagger 与 MCP 自动生成可直接运行的 `exampleParams`

### 模块分组与只读语义要统一

- 同一业务域下的查询、创建、更新、删除接口，其 `@Tags` 与 `sys_apis.api_group` 必须统一命名（统一中文或统一英文），禁止把同一业务的查询和写操作拆成中英文两个分组（如 `Order` 与 `订单`）
- 简单只读查询优先使用 `GET`；因复杂嵌套筛选体必须使用 `POST` 的纯查询接口，应在接口注释中注明只读查询语义，并同步检查其只读/风险注解，避免被误判为写操作触发审批拦截

### 响应类型要落到具体类型

`@Success` 的 `data` 必须反映真实返回类型，让 swag 能生成有意义的返回结构，而不是空对象：

- 分页列表：`response.Response{data=response.PageResult{list=[]xxx.Model},msg=string}`
  - `response.PageResult.List` 是 `interface{}`，只写 `data=response.PageResult` 会让 swag 把 `list` 生成成空对象，必须用嵌套覆盖把元素类型补上
- 非分页列表 / 直接返回数组：`response.Response{data=[]xxx.Model,msg=string}`
- 单对象 / 详情：`response.Response{data=xxx.Model,msg=string}`
- 仅返回提示、无数据（创建 / 更新 / 删除）：`response.Response{msg=string}`
- 仅当返回的是动态结构或示例数据（数据源、临时 `gin.H` 拼装等）时，才用 `data=object` 或 `data=[]interface{}`

### 鉴权注释要与路由分组一致

- 私有分组（`PrivateGroup`，挂 `JWTAuth` + `Casbin`）及登录态分组（`AuthedGroup`，挂 `JWTAuth`）的接口写 `@Security ApiKeyAuth`
- 公开分组（`PublicGroup`）的接口不写 `@Security`，否则文档与真实鉴权不符

### 文档产物必须同步更新

- 新增、修改接口路由、Swagger 注释或 Request/Response 结构体字段后，**必须同步重新生成 Swagger 产物（`swag init`）**，确保 `server/docs/swagger.json`、`swagger.yaml`、`docs.go` 与真实代码一致

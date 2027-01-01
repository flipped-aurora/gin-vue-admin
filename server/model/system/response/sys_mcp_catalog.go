package response

import "github.com/flipped-aurora/gin-vue-admin/server/config"

type McpManifestParameter struct {
	Name        string         `json:"name"`                  // 参数名称
	Flag        string         `json:"flag"`                  // CLI 命令行参数标志名
	Type        string         `json:"type"`                  // 参数数据类型（string/integer/boolean/object/array）
	Required    bool           `json:"required"`              // 是否必填
	Description string         `json:"description"`           // 参数业务含义说明
	Location    string         `json:"location"`              // 参数位置（query/body/path/header/formData）
	Field       string         `json:"field"`                 // 对应接口入参字段名
	Format      string         `json:"format,omitempty"`      // 数据格式（如 date-time/uuid）
	Enum        []any          `json:"enum,omitempty"`        // 允许的枚举值列表
	Default     any            `json:"default,omitempty"`     // 默认值
	Example     any            `json:"example,omitempty"`     // 示例值
	Schema      map[string]any `json:"schema,omitempty"`      // 嵌套对象或数组 JSON Schema 定义
}

type McpManifestResponseField struct {
	Name        string `json:"name"`        // 响应字段名称
	Description string `json:"description"` // 响应字段业务说明
}

type CallerCapabilityUser struct {
	ID            uint   `json:"id"`            // 当前登录用户ID
	Username      string `json:"username"`      // 当前登录用户名
	MultiRole     bool   `json:"multiRole"`     // 是否开启多角色权限并集
	AuthorityIDs  []uint `json:"authorityIds"`  // 当前生效的角色ID列表
	IsAdmin       bool   `json:"isAdmin"`       // 是否管理员角色
	CanStartMcp   bool   `json:"canStartMcp"`   // 是否具备启动 MCP 服务权限
	CanRestartMcp bool   `json:"canRestartMcp"` // 是否具备重启 MCP 服务权限
}

type CallerCapabilityConnection struct {
	McpURL     string `json:"mcpUrl"`     // MCP 服务连接地址
	Transport  string `json:"transport"`  // MCP 传输协议（如 streamable-http）
	AuthHeader string `json:"authHeader"` // 认证请求头名称（默认 x-token）
}

type CallerCapabilityModule struct {
	Name          string `json:"name"`          // 业务模块分组名
	Label         string `json:"label"`         // 业务模块展示名称
	ApiCount      int    `json:"apiCount"`      // 模块下已授权接口总数
	ReadOnlyCount int    `json:"readOnlyCount"` // 模块下只读查询接口数
	WriteCount    int    `json:"writeCount"`    // 模块下写操作接口数
}

type CallerCapabilityFeatures struct {
	ManagedConfig bool `json:"managedConfig"` // 是否支持企业托管 LLM 与群体配置下发
	SsoTicket     bool `json:"ssoTicket"`     // 是否支持外部浏览器一次性免登票据
	MultiRole     bool `json:"multiRole"`     // 是否支持多角色权限并集
	DataScope     bool `json:"dataScope"`     // 是否支持行级数据权限隔离
}

type CallerCapabilityCommand struct {
	CommandName      string                     `json:"commandName"`             // MCP 调用命令名（唯一标识）
	ApiID            uint                       `json:"apiId"`                   // 对应的 sys_apis 主键ID
	ApiGroup         string                     `json:"apiGroup"`                // 所属业务模块分组
	Method           string                     `json:"method"`                  // HTTP 请求方法（GET/POST/PUT/DELETE）
	Path             string                     `json:"path"`                    // 接口路由路径
	Summary          string                     `json:"summary"`                 // 接口简要功能说明
	Description      string                     `json:"description,omitempty"`   // 接口详细口径与使用说明
	ContentType      string                     `json:"contentType,omitempty"`   // 请求体媒体类型（如 application/json）
	Title            string                     `json:"title,omitempty"`         // 接口可读标题
	ReadOnly         bool                       `json:"readOnly"`                // 是否纯只读查询接口
	Destructive      bool                       `json:"destructive"`             // 是否破坏性操作（如删除/清空）
	Idempotent       bool                       `json:"idempotent"`              // 是否幂等操作
	OpenWorld        bool                       `json:"openWorld"`               // 是否访问外部网络/第三方系统
	RiskLevel        string                     `json:"riskLevel"`               // 风险等级：low=低风险，medium=中风险，high=高风险
	RequiresApproval bool                       `json:"requiresApproval"`        // 调用前是否需人工审批确认
	Parameters       []McpManifestParameter     `json:"parameters,omitempty"`    // 接口参数结构列表（includeSchemas=true 时返回）
	Response         []McpManifestResponseField `json:"response,omitempty"`      // 响应字段说明列表
	ExampleParams    map[string]any             `json:"exampleParams,omitempty"` // 可直接参考的调用参数示例
}

type CallerCapabilityCatalog struct {
	CatalogVersion    string                      `json:"catalogVersion"`             // 能力目录版本号
	PermissionVersion string                      `json:"permissionVersion"`          // 当前用户权限版本号
	Edition           string                      `json:"edition,omitempty"`          // 服务端版本形态：community=开源版，licensed=授权版
	ServerVersion     string                      `json:"serverVersion,omitempty"`    // GVA 服务端语义化版本号
	Features          *CallerCapabilityFeatures   `json:"features,omitempty"`         // 服务端支持的企业特性开关集合
	User              CallerCapabilityUser        `json:"user"`                       // 当前调用者身份与权限摘要
	Connection        CallerCapabilityConnection  `json:"connection"`                 // MCP 连接配置信息
	StaticToolPolicy  *config.MCPStaticToolPolicy `json:"staticToolPolicy,omitempty"` // 静态内置 MCP 工具策略配置
	Modules           []CallerCapabilityModule    `json:"modules"`                    // 当前用户可见的业务模块概览列表
	Commands          []CallerCapabilityCommand   `json:"commands"`                   // 当前用户被授权调用的接口命令清单
}

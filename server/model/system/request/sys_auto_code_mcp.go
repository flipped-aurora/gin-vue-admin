package request

type AutoMcpTool struct {
	Name        string `json:"name" form:"name" binding:"required"`               // MCP 工具英文标识名（唯一，建议 snake_case）
	Description string `json:"description" form:"description" binding:"required"` // MCP 工具功能说明（供大模型判断是否调用）
	Category    string `json:"category" form:"category"`                          // 工具分类：dev（默认，开发向）或 business（业务向）
	Params      []struct {
		Name        string `json:"name" form:"name" binding:"required"`               // 入参字段名
		Description string `json:"description" form:"description" binding:"required"` // 入参说明
		Type        string `json:"type" form:"type" binding:"required"`               // 入参类型：string / number / boolean / object / array
		Required    bool   `json:"required" form:"required"`                          // 是否必填
		Default     string `json:"default" form:"default"`                            // 默认值字符串
	} `json:"params" form:"params"` // 工具入参定义列表
	Response []struct {
		Type string `json:"type" form:"type" binding:"required"` // 响应内容类型：text / image
	} `json:"response" form:"response"` // 工具响应格式定义列表
}

type AutoMcpTestReq struct {
	Name      string                 `json:"name" binding:"required"`      // 待测试调用的 MCP 工具名
	Arguments map[string]interface{} `json:"arguments" binding:"required"` // 传给 MCP 工具的参数键值对象
}

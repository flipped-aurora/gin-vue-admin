package request

type AutoMcpTool struct {
	Name        string `json:"name" form:"name" binding:"required"`
	Description string `json:"description" form:"description" binding:"required"`
	Category    string `json:"category" form:"category"` // 工具分类：dev（默认，开发向）或 business（业务向）
	Params      []struct {
		Name        string `json:"name" form:"name" binding:"required"`
		Description string `json:"description" form:"description" binding:"required"`
		Type        string `json:"type" form:"type" binding:"required"` // string, number, boolean, object, array
		Required    bool   `json:"required" form:"required"`
		Default     string `json:"default" form:"default"`
	} `json:"params" form:"params"`
	Response []struct {
		Type string `json:"type" form:"type" binding:"required"` // text, image
	} `json:"response" form:"response"`
}

type AutoMcpTestReq struct {
	Name      string                 `json:"name" binding:"required"`
	Arguments map[string]interface{} `json:"arguments" binding:"required"`
}

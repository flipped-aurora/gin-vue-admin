package request

import (
	common "github.com/flipped-aurora/gin-vue-admin/server/model/common"
	commonReq "github.com/flipped-aurora/gin-vue-admin/server/model/common/request"
	system "github.com/flipped-aurora/gin-vue-admin/server/model/system"
)

type SysAIWorkflowSessionUpsert struct {
	ID             uint                       `json:"id"`             // 会话ID（0 表示新建，大于 0 表示更新已有会话）
	Tab            string                     `json:"tab"`            // 工作流标签页标识（区分不同 AI 工作流模式）
	Title          string                     `json:"title"`          // 会话标题
	Summary        string                     `json:"summary"`        // 会话摘要
	ConversationID string                     `json:"conversationId"` // 远端或本地对话ID
	MessageID      string                     `json:"messageId"`      // 最近一条消息ID
	CurrentNodeID  string                     `json:"currentNodeId"`  // 当前所在工作流节点ID
	Settings       common.JSONMap             `json:"settings"`       // 会话配置参数（键值对象）
	FormData       common.JSONMap             `json:"formData"`       // 工作流表单数据（键值对象）
	ResultData     common.JSONMap             `json:"resultData"`     // 工作流执行结果数据（键值对象）
	Messages       []system.AIWorkflowMessage `json:"messages"`       // 会话历史消息列表
}

type SysAIWorkflowSessionSearch struct {
	commonReq.PageInfo
	Tab string `json:"tab" form:"tab"` // 工作流标签页标识过滤，为空时查询全部
}

type SysAIWorkflowMarkdownDump struct {
	ID             uint                       `json:"id"`             // 会话ID
	Tab            string                     `json:"tab"`            // 工作流标签页标识
	Title          string                     `json:"title"`          // 会话标题
	Summary        string                     `json:"summary"`        // 会话摘要
	ConversationID string                     `json:"conversationId"` // 对话ID
	MessageID      string                     `json:"messageId"`      // 消息ID
	CurrentNodeID  string                     `json:"currentNodeId"`  // 当前所在工作流节点ID
	Settings       common.JSONMap             `json:"settings"`       // 会话配置参数（键值对象）
	FormData       common.JSONMap             `json:"formData"`       // 工作流表单数据（键值对象）
	ResultData     common.JSONMap             `json:"resultData"`     // 工作流执行结果数据（键值对象）
	Messages       []system.AIWorkflowMessage `json:"messages"`       // 待导出的会话消息列表
}

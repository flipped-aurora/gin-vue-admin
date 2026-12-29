package response

import "time"

type SysAIWorkflowSessionListItem struct {
	ID             uint      `json:"ID"`             // 会话主键ID
	CreatedAt      time.Time `json:"CreatedAt"`      // 创建时间（RFC3339）
	UpdatedAt      time.Time `json:"UpdatedAt"`      // 最后更新时间（RFC3339）
	Tab            string    `json:"tab"`            // 工作流标签页标识
	Title          string    `json:"title"`          // 会话标题
	Summary        string    `json:"summary"`        // 会话摘要
	ConversationID string    `json:"conversationId"` // 对话ID
	CurrentNodeID  string    `json:"currentNodeId"`  // 当前所在工作流节点ID
}

type AIWorkflowMarkdownDumpResult struct {
	FileName     string `json:"fileName"`     // 生成的 Markdown 文件名
	FilePath     string `json:"filePath"`     // 服务器上的绝对文件路径
	RelativePath string `json:"relativePath"` // 相对项目根目录的路径
	Directory    string `json:"directory"`    // 导出文件所在目录路径
}

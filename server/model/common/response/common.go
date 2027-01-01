package response

type PageResult struct {
	List     interface{} `json:"list"`     // 当前页数据列表
	Total    int64       `json:"total"`    // 总记录数
	Page     int         `json:"page"`     // 当前页码（从1开始）
	PageSize int         `json:"pageSize"` // 每页条数
}

package response

import (
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
)

type SysAPIResponse struct {
	Api system.SysApi `json:"api"` // API 详情对象
}

type SysAPIListResponse struct {
	Apis []system.SysApi `json:"apis"` // API 列表
}

type SysSyncApis struct {
	NewApis    []system.SysApi `json:"newApis"`    // 路由中新增但数据库尚未录入的 API 列表
	DeleteApis []system.SysApi `json:"deleteApis"` // 数据库存在但路由已移除的 API 列表
}

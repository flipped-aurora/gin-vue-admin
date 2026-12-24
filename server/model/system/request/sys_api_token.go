package request

import (
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/request"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
)

type SysApiTokenSearch struct {
	system.SysApiToken
	request.PageInfo
	Status *bool `json:"status" form:"status"`
}

type CreateSysApiTokenReq struct {
	UserID      uint   `json:"userId"`
	AuthorityID uint   `json:"authorityId"`
	Days        int    `json:"days"` // -1为永久, 其他为天数
	Remark      string `json:"remark"`
}

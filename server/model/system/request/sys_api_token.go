package request

import (
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/request"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
)

type SysApiTokenSearch struct {
	system.SysApiToken
	request.PageInfo
	Status *bool `json:"status" form:"status"` // 令牌状态筛选：true=有效，false=已失效（不传表示全部）
}

type CreateSysApiTokenReq struct {
	UserID      uint   `json:"userId"`      // 归属用户ID
	AuthorityID uint   `json:"authorityId"` // 绑定角色ID
	Days        int    `json:"days"`        // 有效期天数（单位：天；-1=永久有效）
	Remark      string `json:"remark"`      // 令牌用途备注
}

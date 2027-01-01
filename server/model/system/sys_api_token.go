package system

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"time"
)

type SysApiToken struct {
	global.GVA_MODEL
	UserID      uint      `json:"userId" gorm:"comment:用户ID"`               // 关联用户ID
	User        SysUser   `json:"user" gorm:"foreignKey:UserID;"`           // 关联用户信息
	AuthorityID uint      `json:"authorityId" gorm:"comment:角色ID"`          // 令牌生效的角色ID
	Token       string    `json:"token" gorm:"type:text;comment:Token"`     // 签发的 API Token 字符串
	Status      bool      `json:"status" gorm:"default:true;comment:状态"`    // 令牌状态：true 有效，false 已作废
	ExpiresAt   time.Time `json:"expiresAt" gorm:"comment:过期时间"`            // 令牌过期时间（RFC3339）
	Remark      string    `json:"remark" gorm:"comment:备注"`                 // 令牌用途备注
}

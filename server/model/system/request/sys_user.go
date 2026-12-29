package request

import (
	common "github.com/flipped-aurora/gin-vue-admin/server/model/common/request"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
)

// Register User register structure
type Register struct {
	Username     string `json:"userName" example:"用户名"`
	Password     string `json:"passWord" example:"密码"`
	NickName     string `json:"nickName" example:"昵称"`
	HeaderImg    string `json:"headerImg" example:"头像链接"`
	AuthorityId  uint   `json:"authorityId" swaggertype:"string" example:"int 角色id"`
	Enable       int    `json:"enable" swaggertype:"string" example:"int 是否启用"`
	AuthorityIds []uint `json:"authorityIds" swaggertype:"string" example:"[]uint 角色id"`
	Phone        string `json:"phone" example:"电话号码"`
	Email        string `json:"email" example:"电子邮箱"`
}

// Login User login structure
type Login struct {
	Username   string `json:"username"`   // 用户名
	Password   string `json:"password"`   // 密码
	Captcha    string `json:"captcha"`    // 验证码
	CaptchaId  string `json:"captchaId"`  // 验证码ID
	ClientType string `json:"clientType"` // 登录端类型（可选：web/harness；留空则读取 X-Client-Type / X-Caller-Source，默认 web）
}

// CreateSsoTicketReq 签发一次性免登票据请求（可选 scene 区分即时唤起与首次安装接力）
type CreateSsoTicketReq struct {
	Scene string `json:"scene"` // 可选："" / "instant"（45 秒）；"install_handoff"（15 分钟、仅限 harness 通道、源会话有效期内可用）
}

// ExchangeSsoTicketReq 使用一次性登录票据换取后台登录态
type ExchangeSsoTicketReq struct {
	Ticket     string `json:"ticket" binding:"required"` // 一次性登录票据
	ClientType string `json:"clientType"`                // 登录端类型（可选：web/harness；留空则读取 X-Client-Type / X-Caller-Source，默认 web）
}

// ChangePasswordReq Modify password structure
type ChangePasswordReq struct {
	ID          uint   `json:"-"`           // 从 JWT 中提取 user id，避免越权
	Password    string `json:"password"`    // 密码
	NewPassword string `json:"newPassword"` // 新密码
}

type ResetPassword struct {
	ID       uint   `json:"ID" form:"ID"`
	Password string `json:"password" form:"password" gorm:"comment:用户登录密码"` // 用户登录密码
}

// SetUserAuth Modify user's auth structure
type SetUserAuth struct {
	AuthorityId uint `json:"authorityId"` // 角色ID
}

// SetUserAuthorities Modify user's auth structure
type SetUserAuthorities struct {
	ID           uint
	AuthorityIds []uint `json:"authorityIds"` // 角色ID
}

type ChangeUserInfo struct {
	ID           uint                  `gorm:"primarykey"`                                                                           // 主键ID
	NickName     string                `json:"nickName" gorm:"default:系统用户;comment:用户昵称"`                                            // 用户昵称
	Phone        string                `json:"phone"  gorm:"comment:用户手机号"`                                                          // 用户手机号
	AuthorityIds []uint                `json:"authorityIds" gorm:"-"`                                                                // 角色ID
	Email        string                `json:"email"  gorm:"comment:用户邮箱"`                                                           // 用户邮箱
	HeaderImg    string                `json:"headerImg" gorm:"default:https://qmplusimg.henrongyi.top/gva_header.jpg;comment:用户头像"` // 用户头像
	Enable       int                   `json:"enable" gorm:"comment:冻结用户"`                                                           //冻结用户
	Authorities  []system.SysAuthority `json:"-" gorm:"many2many:sys_user_authority;"`
}

type GetUserList struct {
	common.PageInfo
	Username string `json:"username" form:"username"`
	NickName string `json:"nickName" form:"nickName"`
	Phone    string `json:"phone" form:"phone"`
	Email    string `json:"email" form:"email"`
	OrderKey string `json:"orderKey" form:"orderKey"` // 排序
	Desc     bool   `json:"desc" form:"desc"`         // 排序方式:升序false(默认)|降序true
}

// SetRoleUsers 通过角色ID全量覆盖关联用户列表
type SetRoleUsers struct {
	AuthorityId uint   `json:"authorityId" form:"authorityId"` // 角色ID
	UserIds     []uint `json:"userIds" form:"userIds"`         // 用户ID列表
}

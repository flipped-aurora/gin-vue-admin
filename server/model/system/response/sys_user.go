package response

import (
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
)

type SysUserResponse struct {
	User system.SysUser `json:"user"` // 用户详情对象
}

type LoginResponse struct {
	User      system.SysUser `json:"user"`      // 登录成功的用户信息
	Token     string         `json:"token"`     // JWT 认证令牌
	ExpiresAt int64          `json:"expiresAt"` // 令牌过期时间戳（单位：毫秒）
}

// SsoTicketResponse 一次性免登票据响应
type SsoTicketResponse struct {
	Ticket    string `json:"ticket"`    // 一次性免登票据（消费即焚）
	ExpiresAt int64  `json:"expiresAt"` // 票据过期时间戳（单位：毫秒）
}

package middleware

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/gin-gonic/gin"
)

// ServerMeta 在响应头中统一透出当前 GVA 版本号与发行版标识，便于桌面端/网关提前探测兼容性。
func ServerMeta() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-GVA-Version", global.Version)
		c.Header("X-GVA-Edition", "community")
		c.Next()
	}
}

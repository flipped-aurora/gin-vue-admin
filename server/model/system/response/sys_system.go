package response

import "github.com/flipped-aurora/gin-vue-admin/server/config"

type SysConfigResponse struct {
	Config config.Server `json:"config"` // 当前系统服务端配置对象
}

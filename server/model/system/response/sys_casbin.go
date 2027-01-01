package response

import (
	"github.com/flipped-aurora/gin-vue-admin/server/model/system/request"
)

type PolicyPathResponse struct {
	Paths []request.CasbinInfo `json:"paths"` // 角色拥有的 Casbin 接口权限路径列表
}

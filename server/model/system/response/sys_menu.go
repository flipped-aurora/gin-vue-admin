package response

import "github.com/flipped-aurora/gin-vue-admin/server/model/system"

type SysMenusResponse struct {
	Menus []system.SysMenu `json:"menus"` // 当前角色可见的动态路由菜单树
}

type SysBaseMenusResponse struct {
	Menus []system.SysBaseMenu `json:"menus"` // 基础菜单列表或菜单树
}

type SysBaseMenuResponse struct {
	Menu system.SysBaseMenu `json:"menu"` // 基础菜单详情对象
}

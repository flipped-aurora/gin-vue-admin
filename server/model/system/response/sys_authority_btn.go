package response

type SysAuthorityBtnRes struct {
	Selected []uint `json:"selected"` // 当前角色在该菜单下已授权的按钮ID列表
}

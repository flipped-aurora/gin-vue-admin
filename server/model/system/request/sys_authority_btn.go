package request

type SysAuthorityBtnReq struct {
	MenuID      uint   `json:"menuID"`      // 菜单ID
	AuthorityId uint   `json:"authorityId"` // 角色ID
	Selected    []uint `json:"selected"`    // 选中的按钮ID列表（保存时全量覆盖该角色在此菜单下的按钮权限）
}

package response

import "github.com/flipped-aurora/gin-vue-admin/server/model/system"

type SysAuthorityResponse struct {
	Authority system.SysAuthority `json:"authority"` // 角色对象
}

type SysAuthorityCopyResponse struct {
	Authority      system.SysAuthority `json:"authority"`      // 拷贝生成的新角色对象
	OldAuthorityId uint                `json:"oldAuthorityId"` // 被拷贝的源角色ID
}

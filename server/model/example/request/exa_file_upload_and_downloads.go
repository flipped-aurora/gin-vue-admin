package request

import (
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/request"
)

type ExaAttachmentCategorySearch struct {
	ClassId int `json:"classId" form:"classId"` // 附件分类ID，不传或传0时查询全部分类
	request.PageInfo
}

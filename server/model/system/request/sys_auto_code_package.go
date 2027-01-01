package request

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	model "github.com/flipped-aurora/gin-vue-admin/server/model/system"
)

type SysAutoCodePackageCreate struct {
	Desc        string `json:"desc" example:"描述"`          // 模板包中文描述
	Label       string `json:"label" example:"展示名"`        // 模板包展示名称
	Template    string `json:"template"  example:"模版"`     // 模板类型：package（业务包）或 plugin（插件）
	PackageName string `json:"packageName" example:"包名"`   // Go 包名（目录名，英文小写）
	Module      string `json:"-" example:"模块"`             // Go Module 路径（服务端自动填充）
}

func (r *SysAutoCodePackageCreate) AutoCode() AutoCode {
	return AutoCode{
		Package: r.PackageName,
		Module:  global.GVA_CONFIG.AutoCode.Module,
	}
}

func (r *SysAutoCodePackageCreate) Create() model.SysAutoCodePackage {
	return model.SysAutoCodePackage{
		Desc:        r.Desc,
		Label:       r.Label,
		Template:    r.Template,
		PackageName: r.PackageName,
		Module:      global.GVA_CONFIG.AutoCode.Module,
	}
}

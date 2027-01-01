package request

import "github.com/flipped-aurora/gin-vue-admin/server/model/system"

type SkillToolRequest struct {
	Tool string `json:"tool" example:"cursor"` // AI 编码工具标识（如 cursor/claude/codex/trae）
}

type SkillDetailRequest struct {
	Tool  string `json:"tool" example:"cursor"`    // AI 编码工具标识
	Skill string `json:"skill" example:"gva-crud"` // 技能目录名称
}

type SkillDeleteRequest struct {
	Tool  string `json:"tool" example:"cursor"`    // AI 编码工具标识
	Skill string `json:"skill" example:"gva-crud"` // 待删除技能名称
}

type SkillPackageRequest struct {
	Tool  string `json:"tool" example:"cursor"`    // AI 编码工具标识
	Skill string `json:"skill" example:"gva-crud"` // 待打包下载的技能名称
}

type SkillSaveRequest struct {
	Tool      string           `json:"tool" example:"cursor"`    // AI 编码工具标识
	Skill     string           `json:"skill" example:"gva-crud"` // 技能名称
	Meta      system.SkillMeta `json:"meta"`                     // 技能前置元数据（name/description等）
	Markdown  string           `json:"markdown"`                 // SKILL.md 正文 Markdown 内容
	SyncTools []string         `json:"syncTools"`                // 可选同步写入的其他 AI 工具标识列表
}

type SkillScriptCreateRequest struct {
	Tool       string `json:"tool" example:"cursor"`        // AI 编码工具标识
	Skill      string `json:"skill" example:"gva-crud"`     // 技能名称
	FileName   string `json:"fileName" example:"deploy.sh"` // 新建脚本文件名
	ScriptType string `json:"scriptType" example:"sh"`      // 脚本类型（如 sh/py/js）
}

type SkillResourceCreateRequest struct {
	Tool     string `json:"tool" example:"cursor"`          // AI 编码工具标识
	Skill    string `json:"skill" example:"gva-crud"`       // 技能名称
	FileName string `json:"fileName" example:"config.json"` // 新建资源文件名
}

type SkillReferenceCreateRequest struct {
	Tool     string `json:"tool" example:"cursor"`       // AI 编码工具标识
	Skill    string `json:"skill" example:"gva-crud"`    // 技能名称
	FileName string `json:"fileName" example:"guide.md"` // 新建参考文档文件名
}

type SkillTemplateCreateRequest struct {
	Tool     string `json:"tool" example:"cursor"`        // AI 编码工具标识
	Skill    string `json:"skill" example:"gva-crud"`     // 技能名称
	FileName string `json:"fileName" example:"crud.tmpl"` // 新建模板文件名
}

type SkillFileRequest struct {
	Tool     string `json:"tool" example:"cursor"`        // AI 编码工具标识
	Skill    string `json:"skill" example:"gva-crud"`     // 技能名称
	FileName string `json:"fileName" example:"deploy.sh"` // 目标文件名
}

type SkillFileSaveRequest struct {
	Tool     string `json:"tool" example:"cursor"`        // AI 编码工具标识
	Skill    string `json:"skill" example:"gva-crud"`     // 技能名称
	FileName string `json:"fileName" example:"deploy.sh"` // 目标文件名
	Content  string `json:"content"`                      // 文件正文内容
}

type SkillGlobalConstraintSaveRequest struct {
	Tool      string   `json:"tool" example:"cursor"` // AI 编码工具标识
	Content   string   `json:"content"`               // 全局规范约束正文
	SyncTools []string `json:"syncTools"`             // 可选同步写入的其他 AI 工具标识列表
}

type DownloadOnlineSkillReq struct {
	Tool    string `json:"tool" binding:"required" example:"cursor"` // 目标 AI 编码工具标识（必填）
	ID      uint   `json:"id" binding:"required" example:"1"`        // 在线技能市场技能ID（必填）
	Version string `json:"version" binding:"required" example:"1.0.0"` // 在线技能版本号（必填）
}

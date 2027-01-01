package system

import (
	"net/http"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/response"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system/request"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type SkillsApi struct{}

// GetTools
// @Tags      Skills
// @Summary   获取受支持的AI编码工具目录列表
// @Security  ApiKeyAuth
// @Produce   application/json
// @Success   200  {object}  response.Response{data=map[string]interface{},msg=string}  "返回支持的工具清单 tools"
// @Router    /skills/getTools [get]
func (s *SkillsApi) GetTools(c *gin.Context) {
	data, err := skillsService.Tools(c.Request.Context())
	if err != nil {
		global.GVA_LOG.Error("获取工具列表失败", zap.Error(err))
		response.FailWithMessage("获取工具列表失败", c)
		return
	}
	response.OkWithDetailed(gin.H{"tools": data}, "获取成功", c)
}

// GetSkillList
// @Tags      Skills
// @Summary   获取指定AI工具下的本地技能列表
// @Security  ApiKeyAuth
// @Accept    application/json
// @Produce   application/json
// @Param     data  body      request.SkillToolRequest                                 true  "目标AI工具标识"
// @Success   200   {object}  response.Response{data=map[string]interface{},msg=string}  "返回技能列表 skills"
// @Router    /skills/getSkillList [post]
func (s *SkillsApi) GetSkillList(c *gin.Context) {
	var req request.SkillToolRequest
	_ = c.ShouldBindJSON(&req)
	data, err := skillsService.List(c.Request.Context(), req.Tool)
	if err != nil {
		global.GVA_LOG.Error("获取技能列表失败", zap.Error(err))
		response.FailWithMessage("获取技能列表失败", c)
		return
	}
	response.OkWithDetailed(gin.H{"skills": data}, "获取成功", c)
}

// GetSkillDetail
// @Tags      Skills
// @Summary   获取单个技能的元数据与文件清单详情
// @Security  ApiKeyAuth
// @Accept    application/json
// @Produce   application/json
// @Param     data  body      request.SkillDetailRequest                               true  "AI工具与技能名称"
// @Success   200   {object}  response.Response{data=map[string]interface{},msg=string}  "返回技能详情 detail"
// @Router    /skills/getSkillDetail [post]
func (s *SkillsApi) GetSkillDetail(c *gin.Context) {
	var req request.SkillDetailRequest
	_ = c.ShouldBindJSON(&req)
	data, err := skillsService.Detail(c.Request.Context(), req.Tool, req.Skill)
	if err != nil {
		global.GVA_LOG.Error("获取技能详情失败", zap.Error(err))
		response.FailWithMessage("获取技能详情失败", c)
		return
	}
	response.OkWithDetailed(gin.H{"detail": data}, "获取成功", c)
}

// SaveSkill
// @Tags      Skills
// @Summary   保存技能定义（SKILL.md与元数据）
// @Security  ApiKeyAuth
// @Accept    application/json
// @Produce   application/json
// @Param     data  body      request.SkillSaveRequest       true  "技能内容与可选同步工具列表"
// @Success   200   {object}  response.Response{msg=string}  "保存成功"
// @Router    /skills/saveSkill [post]
func (s *SkillsApi) SaveSkill(c *gin.Context) {
	var req request.SkillSaveRequest
	_ = c.ShouldBindJSON(&req)
	if err := skillsService.Save(c.Request.Context(), req); err != nil {
		global.GVA_LOG.Error("保存技能失败", zap.Error(err))
		response.FailWithMessage("保存技能失败", c)
		return
	}
	response.OkWithMessage("保存成功", c)
}

// DeleteSkill
// @Tags      Skills
// @Summary   删除指定本地技能目录
// @Security  ApiKeyAuth
// @Accept    application/json
// @Produce   application/json
// @Param     data  body      request.SkillDeleteRequest     true  "目标工具与待删除技能名称"
// @Success   200   {object}  response.Response{msg=string}  "删除成功"
// @Router    /skills/deleteSkill [post]
func (s *SkillsApi) DeleteSkill(c *gin.Context) {
	var req request.SkillDeleteRequest
	_ = c.ShouldBindJSON(&req)
	if err := skillsService.Delete(c.Request.Context(), req); err != nil {
		global.GVA_LOG.Error("删除技能失败", zap.Error(err))
		response.FailWithMessage("删除技能失败: "+err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// CreateScript
// @Tags      Skills
// @Summary   在技能目录下新建脚本文件
// @Security  ApiKeyAuth
// @Accept    application/json
// @Produce   application/json
// @Param     data  body      request.SkillScriptCreateRequest                         true  "脚本文件名与脚本类型"
// @Success   200   {object}  response.Response{data=map[string]interface{},msg=string}  "创建成功，返回文件名与初始内容"
// @Router    /skills/createScript [post]
func (s *SkillsApi) CreateScript(c *gin.Context) {
	var req request.SkillScriptCreateRequest
	_ = c.ShouldBindJSON(&req)
	fileName, content, err := skillsService.CreateScript(c.Request.Context(), req)
	if err != nil {
		global.GVA_LOG.Error("创建脚本失败", zap.Error(err))
		response.FailWithMessage("创建脚本失败", c)
		return
	}
	response.OkWithDetailed(gin.H{"fileName": fileName, "content": content}, "创建成功", c)
}

// GetScript
// @Tags      Skills
// @Summary   读取技能目录下的脚本文件内容
// @Security  ApiKeyAuth
// @Accept    application/json
// @Produce   application/json
// @Param     data  body      request.SkillFileRequest                                 true  "工具、技能与脚本文件名"
// @Success   200   {object}  response.Response{data=map[string]interface{},msg=string}  "返回脚本内容 content"
// @Router    /skills/getScript [post]
func (s *SkillsApi) GetScript(c *gin.Context) {
	var req request.SkillFileRequest
	_ = c.ShouldBindJSON(&req)
	content, err := skillsService.GetScript(c.Request.Context(), req)
	if err != nil {
		global.GVA_LOG.Error("读取脚本失败", zap.Error(err))
		response.FailWithMessage("读取脚本失败", c)
		return
	}
	response.OkWithDetailed(gin.H{"content": content}, "获取成功", c)
}

// SaveScript
// @Tags      Skills
// @Summary   保存技能目录下的脚本文件内容
// @Security  ApiKeyAuth
// @Accept    application/json
// @Produce   application/json
// @Param     data  body      request.SkillFileSaveRequest   true  "脚本文件名与正文内容"
// @Success   200   {object}  response.Response{msg=string}  "保存成功"
// @Router    /skills/saveScript [post]
func (s *SkillsApi) SaveScript(c *gin.Context) {
	var req request.SkillFileSaveRequest
	_ = c.ShouldBindJSON(&req)
	if err := skillsService.SaveScript(c.Request.Context(), req); err != nil {
		global.GVA_LOG.Error("保存脚本失败", zap.Error(err))
		response.FailWithMessage("保存脚本失败", c)
		return
	}
	response.OkWithMessage("保存成功", c)
}

// CreateResource
// @Tags      Skills
// @Summary   在技能目录下新建资源文件
// @Security  ApiKeyAuth
// @Accept    application/json
// @Produce   application/json
// @Param     data  body      request.SkillResourceCreateRequest                       true  "资源文件名参数"
// @Success   200   {object}  response.Response{data=map[string]interface{},msg=string}  "创建成功，返回文件名与内容"
// @Router    /skills/createResource [post]
func (s *SkillsApi) CreateResource(c *gin.Context) {
	var req request.SkillResourceCreateRequest
	_ = c.ShouldBindJSON(&req)
	fileName, content, err := skillsService.CreateResource(c.Request.Context(), req)
	if err != nil {
		global.GVA_LOG.Error("创建资源失败", zap.Error(err))
		response.FailWithMessage("创建资源失败", c)
		return
	}
	response.OkWithDetailed(gin.H{"fileName": fileName, "content": content}, "创建成功", c)
}

// GetResource
// @Tags      Skills
// @Summary   读取技能目录下的资源文件内容
// @Security  ApiKeyAuth
// @Accept    application/json
// @Produce   application/json
// @Param     data  body      request.SkillFileRequest                                 true  "工具、技能与资源文件名"
// @Success   200   {object}  response.Response{data=map[string]interface{},msg=string}  "返回资源内容 content"
// @Router    /skills/getResource [post]
func (s *SkillsApi) GetResource(c *gin.Context) {
	var req request.SkillFileRequest
	_ = c.ShouldBindJSON(&req)
	content, err := skillsService.GetResource(c.Request.Context(), req)
	if err != nil {
		global.GVA_LOG.Error("读取资源失败", zap.Error(err))
		response.FailWithMessage("读取资源失败", c)
		return
	}
	response.OkWithDetailed(gin.H{"content": content}, "获取成功", c)
}

// SaveResource
// @Tags      Skills
// @Summary   保存技能目录下的资源文件内容
// @Security  ApiKeyAuth
// @Accept    application/json
// @Produce   application/json
// @Param     data  body      request.SkillFileSaveRequest   true  "资源文件名与正文内容"
// @Success   200   {object}  response.Response{msg=string}  "保存成功"
// @Router    /skills/saveResource [post]
func (s *SkillsApi) SaveResource(c *gin.Context) {
	var req request.SkillFileSaveRequest
	_ = c.ShouldBindJSON(&req)
	if err := skillsService.SaveResource(c.Request.Context(), req); err != nil {
		global.GVA_LOG.Error("保存资源失败", zap.Error(err))
		response.FailWithMessage("保存资源失败", c)
		return
	}
	response.OkWithMessage("保存成功", c)
}

// CreateReference
// @Tags      Skills
// @Summary   在技能目录下新建参考文档文件
// @Security  ApiKeyAuth
// @Accept    application/json
// @Produce   application/json
// @Param     data  body      request.SkillReferenceCreateRequest                      true  "参考文档文件名参数"
// @Success   200   {object}  response.Response{data=map[string]interface{},msg=string}  "创建成功，返回文件名与内容"
// @Router    /skills/createReference [post]
func (s *SkillsApi) CreateReference(c *gin.Context) {
	var req request.SkillReferenceCreateRequest
	_ = c.ShouldBindJSON(&req)
	fileName, content, err := skillsService.CreateReference(c.Request.Context(), req)
	if err != nil {
		global.GVA_LOG.Error("创建参考失败", zap.Error(err))
		response.FailWithMessage("创建参考失败", c)
		return
	}
	response.OkWithDetailed(gin.H{"fileName": fileName, "content": content}, "创建成功", c)
}

// GetReference
// @Tags      Skills
// @Summary   读取技能目录下的参考文档内容
// @Security  ApiKeyAuth
// @Accept    application/json
// @Produce   application/json
// @Param     data  body      request.SkillFileRequest                                 true  "工具、技能与参考文档文件名"
// @Success   200   {object}  response.Response{data=map[string]interface{},msg=string}  "返回参考文档内容 content"
// @Router    /skills/getReference [post]
func (s *SkillsApi) GetReference(c *gin.Context) {
	var req request.SkillFileRequest
	_ = c.ShouldBindJSON(&req)
	content, err := skillsService.GetReference(c.Request.Context(), req)
	if err != nil {
		global.GVA_LOG.Error("读取参考失败", zap.Error(err))
		response.FailWithMessage("读取参考失败", c)
		return
	}
	response.OkWithDetailed(gin.H{"content": content}, "获取成功", c)
}

// SaveReference
// @Tags      Skills
// @Summary   保存技能目录下的参考文档内容
// @Security  ApiKeyAuth
// @Accept    application/json
// @Produce   application/json
// @Param     data  body      request.SkillFileSaveRequest   true  "参考文档文件名与正文内容"
// @Success   200   {object}  response.Response{msg=string}  "保存成功"
// @Router    /skills/saveReference [post]
func (s *SkillsApi) SaveReference(c *gin.Context) {
	var req request.SkillFileSaveRequest
	_ = c.ShouldBindJSON(&req)
	if err := skillsService.SaveReference(c.Request.Context(), req); err != nil {
		global.GVA_LOG.Error("保存参考失败", zap.Error(err))
		response.FailWithMessage("保存参考失败", c)
		return
	}
	response.OkWithMessage("保存成功", c)
}

// CreateTemplate
// @Tags      Skills
// @Summary   在技能目录下新建模板文件
// @Security  ApiKeyAuth
// @Accept    application/json
// @Produce   application/json
// @Param     data  body      request.SkillTemplateCreateRequest                       true  "模板文件名参数"
// @Success   200   {object}  response.Response{data=map[string]interface{},msg=string}  "创建成功，返回文件名与内容"
// @Router    /skills/createTemplate [post]
func (s *SkillsApi) CreateTemplate(c *gin.Context) {
	var req request.SkillTemplateCreateRequest
	_ = c.ShouldBindJSON(&req)
	fileName, content, err := skillsService.CreateTemplate(c.Request.Context(), req)
	if err != nil {
		global.GVA_LOG.Error("创建模板失败", zap.Error(err))
		response.FailWithMessage("创建模板失败", c)
		return
	}
	response.OkWithDetailed(gin.H{"fileName": fileName, "content": content}, "创建成功", c)
}

// GetTemplate
// @Tags      Skills
// @Summary   读取技能目录下的模板文件内容
// @Security  ApiKeyAuth
// @Accept    application/json
// @Produce   application/json
// @Param     data  body      request.SkillFileRequest                                 true  "工具、技能与模板文件名"
// @Success   200   {object}  response.Response{data=map[string]interface{},msg=string}  "返回模板内容 content"
// @Router    /skills/getTemplate [post]
func (s *SkillsApi) GetTemplate(c *gin.Context) {
	var req request.SkillFileRequest
	_ = c.ShouldBindJSON(&req)
	content, err := skillsService.GetTemplate(c.Request.Context(), req)
	if err != nil {
		global.GVA_LOG.Error("读取模板失败", zap.Error(err))
		response.FailWithMessage("读取模板失败", c)
		return
	}
	response.OkWithDetailed(gin.H{"content": content}, "获取成功", c)
}

// SaveTemplate
// @Tags      Skills
// @Summary   保存技能目录下的模板文件内容
// @Security  ApiKeyAuth
// @Accept    application/json
// @Produce   application/json
// @Param     data  body      request.SkillFileSaveRequest   true  "模板文件名与正文内容"
// @Success   200   {object}  response.Response{msg=string}  "保存成功"
// @Router    /skills/saveTemplate [post]
func (s *SkillsApi) SaveTemplate(c *gin.Context) {
	var req request.SkillFileSaveRequest
	_ = c.ShouldBindJSON(&req)
	if err := skillsService.SaveTemplate(c.Request.Context(), req); err != nil {
		global.GVA_LOG.Error("保存模板失败", zap.Error(err))
		response.FailWithMessage("保存模板失败", c)
		return
	}
	response.OkWithMessage("保存成功", c)
}

// GetGlobalConstraint
// @Tags      Skills
// @Summary   读取指定AI工具的全局规范约束文件
// @Security  ApiKeyAuth
// @Accept    application/json
// @Produce   application/json
// @Param     data  body      request.SkillToolRequest                                 true  "目标AI工具标识"
// @Success   200   {object}  response.Response{data=map[string]interface{},msg=string}  "返回规范内容 content 与是否存在 exists"
// @Router    /skills/getGlobalConstraint [post]
func (s *SkillsApi) GetGlobalConstraint(c *gin.Context) {
	var req request.SkillToolRequest
	_ = c.ShouldBindJSON(&req)
	content, exists, err := skillsService.GetGlobalConstraint(c.Request.Context(), req.Tool)
	if err != nil {
		global.GVA_LOG.Error("读取全局约束失败", zap.Error(err))
		response.FailWithMessage("读取全局约束失败", c)
		return
	}
	response.OkWithDetailed(gin.H{"content": content, "exists": exists}, "获取成功", c)
}

// SaveGlobalConstraint
// @Tags      Skills
// @Summary   保存指定AI工具的全局规范约束文件
// @Security  ApiKeyAuth
// @Accept    application/json
// @Produce   application/json
// @Param     data  body      request.SkillGlobalConstraintSaveRequest  true  "全局约束正文与可选同步工具列表"
// @Success   200   {object}  response.Response{msg=string}             "保存成功"
// @Router    /skills/saveGlobalConstraint [post]
func (s *SkillsApi) SaveGlobalConstraint(c *gin.Context) {
	var req request.SkillGlobalConstraintSaveRequest
	_ = c.ShouldBindJSON(&req)
	if err := skillsService.SaveGlobalConstraint(c.Request.Context(), req); err != nil {
		global.GVA_LOG.Error("保存全局约束失败", zap.Error(err))
		response.FailWithMessage("保存全局约束失败", c)
		return
	}
	response.OkWithMessage("保存成功", c)
}

// PackageSkill
// @Tags      Skills
// @Summary   打包下载指定本地技能为ZIP压缩包
// @Security  ApiKeyAuth
// @Accept    application/json
// @Produce   application/zip
// @Param     data  body      request.SkillPackageRequest  true  "待打包的工具与技能名称"
// @Success   200   {file}    binary                       "技能ZIP压缩包"
// @Router    /skills/packageSkill [post]
func (s *SkillsApi) PackageSkill(c *gin.Context) {
	var req request.SkillPackageRequest
	_ = c.ShouldBindJSON(&req)

	fileName, data, err := skillsService.Package(c.Request.Context(), req)
	if err != nil {
		global.GVA_LOG.Error("打包技能失败", zap.Error(err))
		response.FailWithMessage("打包技能失败: "+err.Error(), c)
		return
	}

	c.Header("Content-Type", "application/zip")
	c.Header("Content-Disposition", "attachment; filename=\""+fileName+"\"")
	c.Data(http.StatusOK, "application/zip", data)
}

// DownloadOnlineSkill
// @Tags      Skills
// @Summary   从在线技能市场下载并安装技能到本地工具目录
// @Accept    application/json
// @Produce   application/json
// @Param     data  body      request.DownloadOnlineSkillReq  true  "在线技能ID、版本号与目标AI工具"
// @Success   200   {object}  response.Response{msg=string}   "下载成功"
// @Router    /skills/downloadOnlineSkill [post]
func (s *SkillsApi) DownloadOnlineSkill(c *gin.Context) {
	var req request.DownloadOnlineSkillReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误", c)
		return
	}

	if err := skillsService.DownloadOnlineSkill(c.Request.Context(), req); err != nil {
		global.GVA_LOG.Error("下载在线技能失败", zap.Error(err))
		response.FailWithMessage("下载在线技能失败: "+err.Error(), c)
		return
	}
	response.OkWithMessage("下载成功", c)
}

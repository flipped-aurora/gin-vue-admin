package system

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	commonReq "github.com/flipped-aurora/gin-vue-admin/server/model/common/request"
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/response"
	systemModel "github.com/flipped-aurora/gin-vue-admin/server/model/system"
	systemReq "github.com/flipped-aurora/gin-vue-admin/server/model/system/request"
	systemRes "github.com/flipped-aurora/gin-vue-admin/server/model/system/response"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

var (
	_ systemModel.SysAIWorkflowSession
	_ systemRes.SysAIWorkflowSessionListItem
	_ systemRes.AIWorkflowMarkdownDumpResult
)

type AIWorkflowSessionApi struct{}

// Save
// @Tags      AutoCode
// @Summary   新建或更新AI工作流会话
// @Security  ApiKeyAuth
// @Accept    application/json
// @Produce   application/json
// @Param     data  body      systemReq.SysAIWorkflowSessionUpsert                                    true  "会话保存参数"
// @Success   200   {object}  response.Response{data=map[string]systemModel.SysAIWorkflowSession,msg=string}  "保存成功，返回会话详情"
// @Router    /autoCode/saveAIWorkflowSession [post]
func (a *AIWorkflowSessionApi) Save(c *gin.Context) {
	var info systemReq.SysAIWorkflowSessionUpsert
	if err := c.ShouldBindJSON(&info); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	session, err := aiWorkflowSessionService.Save(c.Request.Context(), utils.GetUserID(c), info)
	if err != nil {
		global.GVA_LOG.Error("保存 AI 工作流会话失败", zap.Error(err))
		response.FailWithMessage("保存会话失败", c)
		return
	}

	response.OkWithDetailed(gin.H{"session": session}, "保存成功", c)
}

// GetList
// @Tags      AutoCode
// @Summary   分页查询当前用户的AI工作流会话列表
// @Security  ApiKeyAuth
// @Accept    application/json
// @Produce   application/json
// @Param     data  body      systemReq.SysAIWorkflowSessionSearch                                                        true  "分页与筛选条件"
// @Success   200   {object}  response.Response{data=response.PageResult{list=[]systemRes.SysAIWorkflowSessionListItem},msg=string}  "返回会话摘要分页列表"
// @Router    /autoCode/getAIWorkflowSessionList [post]
func (a *AIWorkflowSessionApi) GetList(c *gin.Context) {
	var info systemReq.SysAIWorkflowSessionSearch
	if err := c.ShouldBindJSON(&info); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	list, total, err := aiWorkflowSessionService.GetList(c.Request.Context(), utils.GetUserID(c), info)
	if err != nil {
		global.GVA_LOG.Error("获取 AI 工作流会话列表失败", zap.Error(err))
		response.FailWithMessage("获取会话列表失败", c)
		return
	}

	response.OkWithDetailed(response.PageResult{
		List:     list,
		Total:    total,
		Page:     info.Page,
		PageSize: info.PageSize,
	}, "获取成功", c)
}

// GetDetail
// @Tags      AutoCode
// @Summary   按ID获取AI工作流会话详情
// @Security  ApiKeyAuth
// @Accept    application/json
// @Produce   application/json
// @Param     data  body      commonReq.GetById                                                       true  "会话ID"
// @Success   200   {object}  response.Response{data=map[string]systemModel.SysAIWorkflowSession,msg=string}  "返回完整会话记录"
// @Router    /autoCode/getAIWorkflowSessionDetail [post]
func (a *AIWorkflowSessionApi) GetDetail(c *gin.Context) {
	var info commonReq.GetById
	if err := c.ShouldBindJSON(&info); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	session, err := aiWorkflowSessionService.GetDetail(c.Request.Context(), utils.GetUserID(c), info.Uint())
	if err != nil {
		global.GVA_LOG.Error("获取 AI 工作流会话详情失败", zap.Error(err))
		response.FailWithMessage("获取会话详情失败", c)
		return
	}

	response.OkWithDetailed(gin.H{"session": session}, "获取成功", c)
}

// Delete
// @Tags      AutoCode
// @Summary   按ID删除AI工作流会话
// @Security  ApiKeyAuth
// @Accept    application/json
// @Produce   application/json
// @Param     data  body      commonReq.GetById              true  "待删除会话ID"
// @Success   200   {object}  response.Response{msg=string}  "删除成功"
// @Router    /autoCode/deleteAIWorkflowSession [post]
func (a *AIWorkflowSessionApi) Delete(c *gin.Context) {
	var info commonReq.GetById
	if err := c.ShouldBindJSON(&info); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	if err := aiWorkflowSessionService.Delete(c.Request.Context(), utils.GetUserID(c), info.Uint()); err != nil {
		global.GVA_LOG.Error("删除 AI 工作流会话失败", zap.Error(err))
		response.FailWithMessage("删除会话失败", c)
		return
	}

	response.OkWithMessage("删除成功", c)
}

// DumpMarkdown
// @Tags      AutoCode
// @Summary   将AI工作流会话内容导出落盘为Markdown文件
// @Security  ApiKeyAuth
// @Accept    application/json
// @Produce   application/json
// @Param     data  body      systemReq.SysAIWorkflowMarkdownDump                                                     true  "导出目录、文件名与Markdown内容"
// @Success   200   {object}  response.Response{data=map[string]systemRes.AIWorkflowMarkdownDumpResult,msg=string} "落盘成功，返回文件路径信息"
// @Router    /autoCode/dumpAIWorkflowMarkdown [post]
func (a *AIWorkflowSessionApi) DumpMarkdown(c *gin.Context) {
	var info systemReq.SysAIWorkflowMarkdownDump
	if err := c.ShouldBindJSON(&info); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	result, err := aiWorkflowSessionService.DumpMarkdown(c.Request.Context(), utils.GetUserID(c), info)
	if err != nil {
		global.GVA_LOG.Error("AI 工作流 Markdown 落盘失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithDetailed(gin.H{"result": result}, "落盘成功", c)
}

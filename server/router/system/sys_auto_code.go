package system

import "github.com/gin-gonic/gin"

type AutoCodeRouter struct{}

func (s *AutoCodeRouter) InitAutoCodeRouter(Router *gin.RouterGroup, RouterPublic *gin.RouterGroup) {
	autoCodeRouter := Router.Group("autoCode")
	publicAutoCodeRouter := RouterPublic.Group("autoCode")
	{
		autoCodeRouter.GET("getDB", autoCodeApi.GetDB)
		autoCodeRouter.GET("getTables", autoCodeApi.GetTables)
		autoCodeRouter.GET("getColumn", autoCodeApi.GetColumn)
	}
	{
		autoCodeRouter.POST("preview", autoCodeTemplateApi.Preview)
		autoCodeRouter.POST("createTemp", autoCodeTemplateApi.Create)
		autoCodeRouter.POST("addFunc", autoCodeTemplateApi.AddFunc)
	}
	{
		autoCodeRouter.POST("mcp", autoCodeTemplateApi.MCP)
		autoCodeRouter.POST("mcpStatus", autoCodeTemplateApi.MCPStatus)
		autoCodeRouter.POST("mcpStart", autoCodeTemplateApi.MCPStart)
		autoCodeRouter.POST("mcpStop", autoCodeTemplateApi.MCPStop)
		autoCodeRouter.POST("mcpList", autoCodeTemplateApi.MCPList)
		autoCodeRouter.POST("mcpRoutes", autoCodeTemplateApi.MCPRoutes)
		autoCodeRouter.POST("mcpTest", autoCodeTemplateApi.MCPTest)
		autoCodeRouter.POST("mcpStaticTools", autoCodeTemplateApi.MCPStaticTools)
		autoCodeRouter.POST("mcpStaticToolsPolicy", autoCodeTemplateApi.UpdateMCPStaticToolsPolicy)
	}
	{
		autoCodeRouter.POST("getPackage", autoCodePackageApi.All)
		autoCodeRouter.POST("delPackage", autoCodePackageApi.Delete)
		autoCodeRouter.POST("createPackage", autoCodePackageApi.Create)
		autoCodeRouter.POST("saveAIWorkflowSession", aiWorkflowSessionApi.Save)
		autoCodeRouter.POST("getAIWorkflowSessionList", aiWorkflowSessionApi.GetList)
		autoCodeRouter.POST("getAIWorkflowSessionDetail", aiWorkflowSessionApi.GetDetail)
		autoCodeRouter.POST("deleteAIWorkflowSession", aiWorkflowSessionApi.Delete)
		autoCodeRouter.POST("dumpAIWorkflowMarkdown", aiWorkflowSessionApi.DumpMarkdown)
	}
	{
		autoCodeRouter.GET("getTemplates", autoCodePackageApi.Templates)
	}
	{
		autoCodeRouter.POST("pubPlug", autoCodePluginApi.Packaged)
		autoCodeRouter.POST("installPlugin", autoCodePluginApi.Install)
		autoCodeRouter.POST("removePlugin", autoCodePluginApi.Remove)
		autoCodeRouter.GET("getPluginList", autoCodePluginApi.GetPluginList)
	}
	{
		publicAutoCodeRouter.POST("llmAuto", autoCodeApi.LLMAuto)
		publicAutoCodeRouter.POST("llmAutoSSE", autoCodeApi.LLMAutoSSE)
		publicAutoCodeRouter.POST("initMenu", autoCodePluginApi.InitMenu)
		publicAutoCodeRouter.POST("initAPI", autoCodePluginApi.InitAPI)
		publicAutoCodeRouter.POST("initDictionary", autoCodePluginApi.InitDictionary)
	}
}

// InitMcpCatalogRouter 仅挂载已登录用户查询本人可见 MCP 能力目录接口（仅需 JWTAuth，无需单独分配 Casbin）。
func (s *AutoCodeRouter) InitMcpCatalogRouter(RouterAuthed *gin.RouterGroup) {
	mcpApiRouter := RouterAuthed.Group("mcpApi")
	{
		mcpApiRouter.GET("getCallerCapabilities", autoCodeTemplateApi.GetCallerCapabilities)
	}
}

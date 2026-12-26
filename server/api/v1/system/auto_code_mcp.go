package system

import (
	"strconv"
	"strings"

	"github.com/flipped-aurora/gin-vue-admin/server/config"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	mcpTool "github.com/flipped-aurora/gin-vue-admin/server/mcp"
	"github.com/flipped-aurora/gin-vue-admin/server/mcp/client"
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/response"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system/request"
	systemRes "github.com/flipped-aurora/gin-vue-admin/server/model/system/response"
	systemSvc "github.com/flipped-aurora/gin-vue-admin/server/service/system"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
	"github.com/gin-gonic/gin"
	"github.com/mark3labs/mcp-go/mcp"
)

var _ = systemRes.CallerCapabilityCatalog{}

// GetCallerCapabilities
// @Tags      AutoCode
// @Summary   获取当前登录用户可见的渐进式 MCP 能力目录
// @Security  ApiKeyAuth
// @Produce   application/json
// @Param     includeSchemas  query     bool                                                              true  "是否包含参数与响应 Schema（默认 false）"
// @Success   200             {object}  response.Response{data=systemRes.CallerCapabilityCatalog,msg=string}  "能力目录"
// @Router    /mcpApi/getCallerCapabilities [get]
func (a *AutoCodeTemplateApi) GetCallerCapabilities(c *gin.Context) {
	claims := utils.GetUserInfo(c)
	if claims == nil {
		response.NoAuth("未登录或非法访问", c)
		return
	}
	includeSchemas := false
	if raw := strings.TrimSpace(c.Query("includeSchemas")); raw != "" {
		if parsed, err := strconv.ParseBool(raw); err == nil {
			includeSchemas = parsed
		}
	}
	caller := systemSvc.McpCallerIdentity{
		UserID:      claims.BaseClaims.ID,
		Username:    claims.BaseClaims.Username,
		AuthorityID: utils.GetUserAuthorityId(c),
	}
	catalog, err := mcpCatalogService.GetCallerCapabilities(c.Request.Context(), caller, includeSchemas)
	if err != nil {
		response.FailWithMessage("获取能力目录失败:"+err.Error(), c)
		return
	}
	response.OkWithDetailed(catalog, "获取成功", c)
}

// MCP
// @Tags      AutoCode
// @Summary   生成MCP工具模板
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      request.AutoMcpTool           true  "MCP工具定义"
// @Success   200   {object}  response.Response{msg=string}  "创建成功"
// @Router    /autoCode/mcp [post]
func (a *AutoCodeTemplateApi) MCP(c *gin.Context) {
	var info request.AutoMcpTool
	if err := c.ShouldBindJSON(&info); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	toolFilePath, err := autoCodeTemplateService.CreateMcp(c.Request.Context(), info)
	if err != nil {
		response.FailWithMessage("创建失败", c)
		global.GVA_LOG.Error(err.Error())
		return
	}
	response.OkWithMessage("创建成功,MCP Tool路径:"+toolFilePath, c)
}

// MCPStatus
// @Tags      AutoCode
// @Summary   获取MCP独立服务运行状态
// @Security  ApiKeyAuth
// @Produce   application/json
// @Success   200  {object}  response.Response{data=map[string]interface{},msg=string}  "状态与配置"
// @Router    /autoCode/mcpStatus [post]
func (a *AutoCodeTemplateApi) MCPStatus(c *gin.Context) {
	response.OkWithData(gin.H{
		"status":          mcpTool.GetManagedStandaloneStatus(c.Request.Context()),
		"mcpServerConfig": buildMCPServerConfig(),
	}, c)
}

// MCPStart
// @Tags      AutoCode
// @Summary   启动MCP独立服务
// @Security  ApiKeyAuth
// @Produce   application/json
// @Success   200  {object}  response.Response{data=map[string]interface{},msg=string}  "启动成功"
// @Router    /autoCode/mcpStart [post]
func (a *AutoCodeTemplateApi) MCPStart(c *gin.Context) {
	status, err := mcpTool.StartManagedStandalone(c.Request.Context())
	if err != nil {
		response.FailWithDetailed(gin.H{
			"status":          status,
			"mcpServerConfig": buildMCPServerConfig(),
		}, err.Error(), c)
		return
	}

	response.OkWithDetailed(gin.H{
		"status":          status,
		"mcpServerConfig": buildMCPServerConfig(),
	}, "MCP独立服务已启动", c)
}

// MCPStop
// @Tags      AutoCode
// @Summary   停用MCP独立服务
// @Security  ApiKeyAuth
// @Produce   application/json
// @Success   200  {object}  response.Response{data=map[string]interface{},msg=string}  "停用成功"
// @Router    /autoCode/mcpStop [post]
func (a *AutoCodeTemplateApi) MCPStop(c *gin.Context) {
	status, err := mcpTool.StopManagedStandalone(c.Request.Context())
	if err != nil {
		response.FailWithDetailed(gin.H{
			"status":          status,
			"mcpServerConfig": buildMCPServerConfig(),
		}, err.Error(), c)
		return
	}

	response.OkWithDetailed(gin.H{
		"status":          status,
		"mcpServerConfig": buildMCPServerConfig(),
	}, "MCP独立服务已停用", c)
}

// MCPList
// @Tags      AutoCode
// @Summary   获取MCP工具列表
// @Security  ApiKeyAuth
// @Produce   application/json
// @Success   200  {object}  response.Response{data=map[string]interface{},msg=string}  "工具列表"
// @Router    /autoCode/mcpList [post]
func (a *AutoCodeTemplateApi) MCPList(c *gin.Context) {
	baseURL := mcpTool.ResolveMCPServiceURL()
	testClient, err := client.NewClient(baseURL, "testClient", "v1.0.0", mcpServerName(), incomingMCPHeaders(c))
	if err != nil {
		response.FailWithDetailed(gin.H{
			"status":          mcpTool.GetManagedStandaloneStatus(c.Request.Context()),
			"mcpServerConfig": buildMCPServerConfig(),
		}, "连接MCP服务失败:"+err.Error(), c)
		return
	}
	defer testClient.Close()

	list, err := testClient.ListTools(c.Request.Context(), mcp.ListToolsRequest{})
	if err != nil {
		response.FailWithDetailed(gin.H{
			"status":          mcpTool.GetManagedStandaloneStatus(c.Request.Context()),
			"mcpServerConfig": buildMCPServerConfig(),
		}, "获取工具列表失败:"+err.Error(), c)
		return
	}

	response.OkWithData(gin.H{
		"status":          mcpTool.GetManagedStandaloneStatus(c.Request.Context()),
		"mcpServerConfig": buildMCPServerConfig(),
		"list":            list,
	}, c)
}

// MCPRoutes
// @Tags      AutoCode
// @Summary   获取当前注册路由列表
// @Security  ApiKeyAuth
// @Produce   application/json
// @Success   200  {object}  response.Response{data=map[string]interface{},msg=string}  "路由列表"
// @Router    /autoCode/mcpRoutes [post]
func (a *AutoCodeTemplateApi) MCPRoutes(c *gin.Context) {
	response.OkWithData(gin.H{
		"routes": global.GVA_ROUTERS,
	}, c)
}

// MCPTest
// @Tags      AutoCode
// @Summary   测试调用MCP工具
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      request.AutoMcpTestReq                            true  "工具名称name与调用参数arguments"
// @Success   200   {object}  response.Response{data=[]interface{},msg=string}  "测试调用MCP工具返回内容"
// @Router    /autoCode/mcpTest [post]
func (a *AutoCodeTemplateApi) MCPTest(c *gin.Context) {
	var testRequest request.AutoMcpTestReq
	if err := c.ShouldBindJSON(&testRequest); err != nil {
		response.FailWithMessage("参数解析失败:"+err.Error(), c)
		return
	}

	baseURL := mcpTool.ResolveMCPServiceURL()
	testClient, err := client.NewClient(baseURL, "testClient", "v1.0.0", mcpServerName(), incomingMCPHeaders(c))
	if err != nil {
		response.FailWithMessage("连接MCP服务失败:"+err.Error(), c)
		return
	}
	defer testClient.Close()

	callRequest := mcp.CallToolRequest{}
	callRequest.Params.Name = testRequest.Name
	callRequest.Params.Arguments = testRequest.Arguments

	result, err := testClient.CallTool(c.Request.Context(), callRequest)
	if err != nil {
		response.FailWithMessage("工具调用失败:"+err.Error(), c)
		return
	}
	if len(result.Content) == 0 {
		response.FailWithMessage("工具未返回任何内容", c)
		return
	}

	response.OkWithData(result.Content, c)
}

// MCPStaticTools
// @Tags      AutoCode
// @Summary   获取MCP静态工具分类、角色与运行时策略总览
// @Security  ApiKeyAuth
// @Produce   application/json
// @Success   200  {object}  response.Response{data=mcpTool.StaticToolsOverview,msg=string}  "静态工具治理总览"
// @Router    /autoCode/mcpStaticTools [post]
func (a *AutoCodeTemplateApi) MCPStaticTools(c *gin.Context) {
	overview, err := mcpStaticToolPolicySvc.GetStaticToolsOverview(c.Request.Context())
	if err != nil {
		response.FailWithMessage("获取静态工具策略失败:"+err.Error(), c)
		return
	}
	response.OkWithDetailed(overview, "获取成功", c)
}

// UpdateMCPStaticToolsPolicy
// @Tags      AutoCode
// @Summary   动态更新MCP静态工具运行时启用开关与角色策略（无需重启MCP服务）
// @Security  ApiKeyAuth
// @accept    application/json
// @Produce   application/json
// @Param     data  body      config.MCPStaticToolPolicy                                    true  "静态工具运行时策略"
// @Success   200   {object}  response.Response{data=mcpTool.StaticToolsOverview,msg=string}  "更新后的静态工具治理总览"
// @Router    /autoCode/mcpStaticToolsPolicy [post]
func (a *AutoCodeTemplateApi) UpdateMCPStaticToolsPolicy(c *gin.Context) {
	var policy config.MCPStaticToolPolicy
	if err := c.ShouldBindJSON(&policy); err != nil {
		response.FailWithMessage("参数解析失败:"+err.Error(), c)
		return
	}
	overview, err := mcpStaticToolPolicySvc.UpdateStaticToolsPolicy(c.Request.Context(), policy)
	if err != nil {
		response.FailWithMessage("更新静态工具策略失败:"+err.Error(), c)
		return
	}
	response.OkWithDetailed(overview, "静态工具策略已更新并实时生效", c)
}

func incomingMCPHeaders(c *gin.Context) map[string]string {
	headerName := mcpTool.ConfiguredAuthHeader()
	headerValue := strings.TrimSpace(c.GetHeader(headerName))
	if headerValue == "" {
		headerValue = strings.TrimSpace(utils.GetToken(c))
	}
	if headerValue == "" {
		return nil
	}

	return map[string]string{
		headerName: headerValue,
	}
}

func buildMCPServerConfig() map[string]interface{} {
	baseURL := global.GVA_CONFIG.MCP.EffectivePublicURL()
	if baseURL == "" {
		baseURL = mcpTool.ResolveMCPServiceURL()
	}
	authHeader := mcpTool.ConfiguredAuthHeader()
	serverName := mcpServerName()

	return map[string]interface{}{
		"mcpServers": map[string]interface{}{
			serverName: map[string]interface{}{
				"url": baseURL,
				"headers": map[string]string{
					authHeader: "${YOUR_GVA_TOKEN}",
				},
			},
		},
	}
}

func mcpServerName() string {
	if name := strings.TrimSpace(global.GVA_CONFIG.MCP.Name); name != "" {
		return name
	}
	return "gva"
}

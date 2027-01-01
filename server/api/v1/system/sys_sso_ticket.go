package system

import (
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/common/response"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
	systemReq "github.com/flipped-aurora/gin-vue-admin/server/model/system/request"
	systemRes "github.com/flipped-aurora/gin-vue-admin/server/model/system/response"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
	"github.com/gin-gonic/gin"
)

// CreateSsoTicket
// @Tags      SysUser
// @Summary   为当前已登录用户签发一次性免登票据
// @Security  ApiKeyAuth
// @Accept    application/json
// @Produce   application/json
// @Param     data  body      systemReq.CreateSsoTicketReq                                 false  "可选签发场景（instant / install_handoff）"
// @Success   200   {object}  response.Response{data=systemRes.SsoTicketResponse,msg=string}  "一次性免登票据"
// @Router    /user/createSsoTicket [post]
func (b *BaseApi) CreateSsoTicket(c *gin.Context) {
	var req systemReq.CreateSsoTicketReq
	_ = c.ShouldBindJSON(&req)
	userUUID := utils.GetUserUuid(c)
	sourceToken := utils.GetToken(c)
	ticket, expiresAt, err := userService.CreateSsoTicketWithScene(userUUID, sourceToken, req.Scene)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(systemRes.SsoTicketResponse{
		Ticket:    ticket,
		ExpiresAt: expiresAt,
	}, "签发免登票据成功", c)
}

// ExchangeSsoTicket
// @Tags      Base
// @Summary   使用一次性免登票据换取后台登录态
// @Accept    application/json
// @Produce   application/json
// @Param     data  body      systemReq.ExchangeSsoTicketReq                             true  "一次性免登票据"
// @Success   200   {object}  response.Response{data=systemRes.LoginResponse,msg=string}  "返回包括用户信息,token,过期时间"
// @Router    /base/exchangeSsoTicket [post]
func (b *BaseApi) ExchangeSsoTicket(c *gin.Context) {
	var req systemReq.ExchangeSsoTicketReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("缺少免登票据参数", c)
		return
	}

	targetClientType := utils.ResolveLoginClientType(c, req.ClientType)
	user, sourceToken, err := userService.ConsumeSsoTicketForClient(req.Ticket, targetClientType)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	// Web -> Harness 方向：直接签发独立的 harness 通道 JWT，避免与 Web 共享或互踢会话。
	if targetClientType == utils.LoginClientHarness {
		b.tokenNextWithClient(c, user, utils.LoginClientHarness)
		return
	}

	// Harness -> Web（内嵌右侧浏览器）方向：当源 JWT 已属于 harness 通道时，签发独立 web 通道 JWT；
	// 老版本未声明通道的客户端沿用复用策略避免踢掉桌面端。
	if sourceToken != "" {
		if _, blacklisted := global.BlackCache.Get(sourceToken); !blacklisted {
			j := utils.NewJWT()
			if claims, parseErr := j.ParseToken(sourceToken); parseErr == nil &&
				claims.UUID == user.UUID &&
				claims.ExpiresAt != nil &&
				time.Until(claims.ExpiresAt.Time) > time.Minute &&
				utils.NormalizeLoginClientType(claims.ClientType) != utils.LoginClientHarness {
				loginLogService.CreateLoginLog(system.SysLoginLog{
					Username:     user.Username,
					Ip:           c.ClientIP(),
					Agent:        c.Request.UserAgent(),
					Status:       true,
					UserID:       user.ID,
					ErrorMessage: "桌面端免登成功",
				})
				utils.SetToken(c, sourceToken, int(time.Until(claims.ExpiresAt.Time).Seconds()))
				response.OkWithDetailed(systemRes.LoginResponse{
					User:      user,
					Token:     sourceToken,
					ExpiresAt: claims.ExpiresAt.Unix() * 1000,
				}, "登录成功", c)
				return
			}
		}
	}

	b.tokenNextWithClient(c, user, utils.LoginClientWeb)
}

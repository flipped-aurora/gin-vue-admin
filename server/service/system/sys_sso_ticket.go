package system

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
	"github.com/google/uuid"
)

const (
	ssoTicketCachePrefix         = "gva:sso_ticket:"
	ssoTicketTTL                 = 45 * time.Second
	ssoTicketInstallHandoffTTL   = 15 * time.Minute
	SsoTicketSceneInstant        = "instant"
	SsoTicketSceneInstallHandoff = "install_handoff"
)

type ssoTicketPayload struct {
	UserUUID    string `json:"userUuid"`
	SourceToken string `json:"sourceToken"`
	Scene       string `json:"scene,omitempty"`
}

var ssoTicketConsumeMu sync.Mutex

func normalizeSsoTicketScene(raw string) (string, time.Duration) {
	if strings.EqualFold(strings.TrimSpace(raw), SsoTicketSceneInstallHandoff) {
		return SsoTicketSceneInstallHandoff, ssoTicketInstallHandoffTTL
	}
	return SsoTicketSceneInstant, ssoTicketTTL
}

// CreateSsoTicket 为当前已认证用户签发一次性短效免登票据（45 秒有效、用完即焚）。
func (userService *UserService) CreateSsoTicket(userUUID uuid.UUID, sourceToken string) (string, int64, error) {
	return userService.CreateSsoTicketWithScene(userUUID, sourceToken, SsoTicketSceneInstant)
}

// CreateSsoTicketWithScene 按场景签发一次性免登票据：
// - instant（默认）：45 秒有效，适合即时唤起；
// - install_handoff：15 分钟有效，适合未安装桌面端先下载再接力登录，仅限 harness 通道且源会话未退出时可用。
func (userService *UserService) CreateSsoTicketWithScene(userUUID uuid.UUID, sourceToken string, scene string) (string, int64, error) {
	if userUUID == uuid.Nil {
		return "", 0, errors.New("用户身份无效")
	}

	normalizedScene, ttl := normalizeSsoTicketScene(scene)

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", 0, errors.New("生成免登票据失败")
	}
	ticket := hex.EncodeToString(raw)

	payloadBytes, err := json.Marshal(ssoTicketPayload{
		UserUUID:    userUUID.String(),
		SourceToken: strings.TrimSpace(sourceToken),
		Scene:       normalizedScene,
	})
	if err != nil {
		return "", 0, err
	}

	expiresAt := time.Now().Add(ttl)
	global.BlackCache.Set(ssoTicketCachePrefix+ticket, string(payloadBytes), ttl)
	return ticket, expiresAt.UnixMilli(), nil
}

// ConsumeSsoTicket 原子消费一次性免登票据并返回对应启用状态的用户与原始 token。
func (userService *UserService) ConsumeSsoTicket(ticket string) (system.SysUser, string, error) {
	return userService.ConsumeSsoTicketForClient(ticket, "")
}

// ConsumeSsoTicketForClient 原子消费一次性免登票据并校验目标登录端通道约束与源会话有效性。
func (userService *UserService) ConsumeSsoTicketForClient(ticket string, targetClientType string) (system.SysUser, string, error) {
	clean := strings.TrimSpace(ticket)
	if len(clean) < 32 {
		return system.SysUser{}, "", errors.New("免登票据无效或已过期")
	}

	cacheKey := ssoTicketCachePrefix + clean

	ssoTicketConsumeMu.Lock()
	rawVal, ok := global.BlackCache.Get(cacheKey)
	if ok {
		global.BlackCache.Delete(cacheKey)
	}
	ssoTicketConsumeMu.Unlock()

	if !ok {
		return system.SysUser{}, "", errors.New("免登票据无效或已过期，请重新发起一键打开")
	}

	var rawJSON string
	switch v := rawVal.(type) {
	case string:
		rawJSON = v
	case []byte:
		rawJSON = string(v)
	default:
		return system.SysUser{}, "", errors.New("免登票据格式无效")
	}

	var payload ssoTicketPayload
	if err := json.Unmarshal([]byte(rawJSON), &payload); err != nil {
		return system.SysUser{}, "", errors.New("免登票据解析失败")
	}

	if payload.Scene == SsoTicketSceneInstallHandoff {
		if utils.NormalizeLoginClientType(targetClientType) != utils.LoginClientHarness {
			return system.SysUser{}, "", errors.New("该免登票据仅支持在 GVA Harness 桌面端使用")
		}
		if payload.SourceToken != "" {
			if _, blacklisted := global.BlackCache.Get(payload.SourceToken); blacklisted {
				return system.SysUser{}, "", errors.New("原网页登录态已退出，免登票据已失效，请重新发起")
			}
		}
	}

	parsedUUID, err := uuid.Parse(payload.UserUUID)
	if err != nil || parsedUUID == uuid.Nil {
		return system.SysUser{}, "", errors.New("免登票据用户标识无效")
	}

	user, err := userService.GetUserInfo(parsedUUID)
	if err != nil {
		return system.SysUser{}, "", errors.New("目标用户不存在")
	}
	if user.Enable != 1 {
		return system.SysUser{}, "", errors.New("用户已被禁用，无法登录")
	}
	return user, payload.SourceToken, nil
}

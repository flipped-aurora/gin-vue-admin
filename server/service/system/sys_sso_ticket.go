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
	"github.com/google/uuid"
)

const (
	ssoTicketCachePrefix = "gva:sso_ticket:"
	ssoTicketTTL         = 45 * time.Second
)

type ssoTicketPayload struct {
	UserUUID    string `json:"userUuid"`
	SourceToken string `json:"sourceToken"`
}

var ssoTicketConsumeMu sync.Mutex

// CreateSsoTicket 为当前已认证用户签发一次性短效免登票据（45 秒有效、用完即焚）。
func (userService *UserService) CreateSsoTicket(userUUID uuid.UUID, sourceToken string) (string, int64, error) {
	if userUUID == uuid.Nil {
		return "", 0, errors.New("用户身份无效")
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", 0, errors.New("生成免登票据失败")
	}
	ticket := hex.EncodeToString(raw)

	payloadBytes, err := json.Marshal(ssoTicketPayload{
		UserUUID:    userUUID.String(),
		SourceToken: strings.TrimSpace(sourceToken),
	})
	if err != nil {
		return "", 0, err
	}

	expiresAt := time.Now().Add(ssoTicketTTL)
	global.BlackCache.Set(ssoTicketCachePrefix+ticket, string(payloadBytes), ssoTicketTTL)
	return ticket, expiresAt.UnixMilli(), nil
}

// ConsumeSsoTicket 原子消费一次性免登票据并返回对应启用状态的用户与原始 token。
func (userService *UserService) ConsumeSsoTicket(ticket string) (system.SysUser, string, error) {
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

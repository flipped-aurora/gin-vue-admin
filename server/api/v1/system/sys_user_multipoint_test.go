package system

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
	systemReq "github.com/flipped-aurora/gin-vue-admin/server/model/system/request"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/songzhibin97/gkit/cache/local_cache"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type fakeMultipointRedis struct {
	redis.UniversalClient
	mu   sync.Mutex
	data map[string]string
}

func newFakeMultipointRedis() *fakeMultipointRedis {
	return &fakeMultipointRedis{data: make(map[string]string)}
}

func (f *fakeMultipointRedis) Get(ctx context.Context, key string) *redis.StringCmd {
	f.mu.Lock()
	defer f.mu.Unlock()
	val, ok := f.data[key]
	if !ok {
		return redis.NewStringResult("", redis.Nil)
	}
	return redis.NewStringResult(val, nil)
}

func (f *fakeMultipointRedis) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.StatusCmd {
	f.mu.Lock()
	defer f.mu.Unlock()
	if s, ok := value.(string); ok {
		f.data[key] = s
	}
	return redis.NewStatusResult("OK", nil)
}

func (f *fakeMultipointRedis) value(key string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.data[key]
}

func setupMultipointTestEnv(t *testing.T) (*fakeMultipointRedis, system.SysUser) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&system.SysUser{},
		&system.SysAuthority{},
		&system.SysUserAuthority{},
		&system.SysBaseMenu{},
		&system.SysBaseMenuParameter{},
		&system.SysAuthorityMenu{},
		&system.JwtBlacklist{},
		&system.SysLoginLog{},
	))

	oldDB := global.GVA_DB
	oldLog := global.GVA_LOG
	oldCache := global.BlackCache
	oldRedis := global.GVA_REDIS
	oldMultipoint := global.GVA_CONFIG.System.UseMultipoint
	oldJWT := global.GVA_CONFIG.JWT

	fakeRedis := newFakeMultipointRedis()
	global.GVA_DB = db
	global.GVA_LOG = zap.NewNop()
	global.BlackCache = local_cache.NewCache(local_cache.SetDefaultExpire(time.Minute))
	global.GVA_REDIS = fakeRedis
	global.GVA_CONFIG.System.UseMultipoint = true
	global.GVA_CONFIG.JWT.SigningKey = "test-multipoint-channel-key"
	global.GVA_CONFIG.JWT.ExpiresTime = "7d"
	global.GVA_CONFIG.JWT.BufferTime = "1d"
	global.GVA_CONFIG.JWT.Issuer = "gva-test"

	t.Cleanup(func() {
		global.GVA_DB = oldDB
		global.GVA_LOG = oldLog
		global.BlackCache = oldCache
		global.GVA_REDIS = oldRedis
		global.GVA_CONFIG.System.UseMultipoint = oldMultipoint
		global.GVA_CONFIG.JWT = oldJWT
	})

	require.NoError(t, db.Create(&system.SysAuthority{AuthorityId: 888, AuthorityName: "超管", DefaultRouter: "dashboard"}).Error)
	require.NoError(t, db.Create(&system.SysAuthority{AuthorityId: 999, AuthorityName: "普通", DefaultRouter: "dashboard"}).Error)
	menu := system.SysBaseMenu{Name: "dashboard", Path: "dashboard", Component: "view/dashboard/index.vue"}
	require.NoError(t, db.Create(&menu).Error)
	require.NoError(t, db.Create(&system.SysAuthorityMenu{MenuId: "1", AuthorityId: "999"}).Error)
	user := system.SysUser{
		UUID:        uuid.New(),
		Username:    "ops_admin",
		NickName:    "运维管理员",
		AuthorityId: 888,
		Enable:      1,
	}
	require.NoError(t, db.Create(&user).Error)
	require.NoError(t, db.Create(&system.SysUserAuthority{SysUserId: user.ID, SysAuthorityAuthorityId: 888}).Error)
	require.NoError(t, db.Create(&system.SysUserAuthority{SysUserId: user.ID, SysAuthorityAuthorityId: 999}).Error)
	return fakeRedis, user
}

func isTokenBlacklisted(token string) bool {
	_, ok := global.BlackCache.Get(token)
	return ok
}

func callTokenNextForTest(t *testing.T, baseApi *BaseApi, user system.SysUser, clientType string) string {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/base/login", nil)
	baseApi.tokenNextWithClient(c, user, clientType)
	require.Equal(t, http.StatusOK, w.Code)
	var resp struct {
		Code int `json:"code"`
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, 0, resp.Code)
	require.NotEmpty(t, resp.Data.Token)
	return resp.Data.Token
}

func TestMultipointIsolatesWebAndHarnessChannels(t *testing.T) {
	fakeRedis, user := setupMultipointTestEnv(t)
	baseApi := &BaseApi{}

	webToken1 := callTokenNextForTest(t, baseApi, user, utils.LoginClientWeb)
	require.Equal(t, webToken1, fakeRedis.value(user.Username))
	require.Empty(t, fakeRedis.value("harness:"+user.Username))
	require.False(t, isTokenBlacklisted(webToken1))

	harnessToken1 := callTokenNextForTest(t, baseApi, user, "harness-desktop")
	require.Equal(t, webToken1, fakeRedis.value(user.Username))
	require.Equal(t, harnessToken1, fakeRedis.value("harness:"+user.Username))
	require.False(t, isTokenBlacklisted(webToken1))
	require.False(t, isTokenBlacklisted(harnessToken1))

	fakeRedis.Set(context.Background(), "harness:"+user.Username, "old-harness-token", time.Hour)
	harnessToken2 := callTokenNextForTest(t, baseApi, user, utils.LoginClientHarness)
	require.True(t, isTokenBlacklisted("old-harness-token"))
	require.False(t, isTokenBlacklisted(webToken1))
	require.Equal(t, harnessToken2, fakeRedis.value("harness:"+user.Username))

	fakeRedis.Set(context.Background(), user.Username, "old-web-token", time.Hour)
	webToken2 := callTokenNextForTest(t, baseApi, user, "spoofed-device-xyz")
	require.True(t, isTokenBlacklisted("old-web-token"))
	require.False(t, isTokenBlacklisted(harnessToken2))
	require.Equal(t, webToken2, fakeRedis.value(user.Username))
}

func TestMultipointRoleSwitchStaysInOwnChannel(t *testing.T) {
	fakeRedis, user := setupMultipointTestEnv(t)
	baseApi := &BaseApi{}

	webToken := callTokenNextForTest(t, baseApi, user, utils.LoginClientWeb)
	harnessToken := callTokenNextForTest(t, baseApi, user, utils.LoginClientHarness)

	claims, err := utils.NewJWT().ParseToken(webToken)
	require.NoError(t, err)

	r := gin.New()
	r.POST("/user/setUserAuthority", func(c *gin.Context) {
		c.Set("claims", claims)
		baseApi.SetUserAuthority(c)
	})

	req := httptest.NewRequest(http.MethodPost, "/user/setUserAuthority", bytes.NewBufferString(`{"authorityId":999}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-token", webToken)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	newWebToken := w.Header().Get("new-token")
	require.NotEmpty(t, newWebToken)
	require.Equal(t, newWebToken, fakeRedis.value(user.Username))
	require.Equal(t, harnessToken, fakeRedis.value("harness:"+user.Username))
}

func TestExchangeSsoTicketIssuesIndependentWebTokenForHarnessSource(t *testing.T) {
	fakeRedis, user := setupMultipointTestEnv(t)
	baseApi := &BaseApi{}

	fakeRedis.Set(context.Background(), user.Username, "stale-web-token", time.Hour)
	harnessToken := callTokenNextForTest(t, baseApi, user, utils.LoginClientHarness)

	ticket, _, err := userService.CreateSsoTicket(user.UUID, harnessToken)
	require.NoError(t, err)

	r := gin.New()
	r.POST("/base/exchangeSsoTicket", baseApi.ExchangeSsoTicket)
	body, _ := json.Marshal(systemReq.ExchangeSsoTicketReq{Ticket: ticket})
	req := httptest.NewRequest(http.MethodPost, "/base/exchangeSsoTicket", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp struct {
		Code int `json:"code"`
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, 0, resp.Code)
	require.NotEmpty(t, resp.Data.Token)
	require.NotEqual(t, harnessToken, resp.Data.Token)
	require.Equal(t, resp.Data.Token, fakeRedis.value(user.Username))
	require.Equal(t, harnessToken, fakeRedis.value("harness:"+user.Username))
	require.True(t, isTokenBlacklisted("stale-web-token"))
	require.False(t, isTokenBlacklisted(harnessToken))
}

func TestExchangeSsoTicketIssuesIndependentHarnessTokenForWebSource(t *testing.T) {
	fakeRedis, user := setupMultipointTestEnv(t)
	baseApi := &BaseApi{}

	fakeRedis.Set(context.Background(), "harness:"+user.Username, "stale-harness-token", time.Hour)
	webToken := callTokenNextForTest(t, baseApi, user, utils.LoginClientWeb)

	ticket, _, err := userService.CreateSsoTicket(user.UUID, webToken)
	require.NoError(t, err)

	r := gin.New()
	r.POST("/base/exchangeSsoTicket", baseApi.ExchangeSsoTicket)
	body, _ := json.Marshal(systemReq.ExchangeSsoTicketReq{
		Ticket:     ticket,
		ClientType: utils.LoginClientHarness,
	})
	req := httptest.NewRequest(http.MethodPost, "/base/exchangeSsoTicket", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Caller-Source", "harness-desktop")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp struct {
		Code int `json:"code"`
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, 0, resp.Code)
	require.NotEmpty(t, resp.Data.Token)
	require.NotEqual(t, webToken, resp.Data.Token)

	claims, err := utils.NewJWT().ParseToken(resp.Data.Token)
	require.NoError(t, err)
	require.Equal(t, utils.LoginClientHarness, claims.ClientType)
	require.Equal(t, webToken, fakeRedis.value(user.Username))
	require.Equal(t, resp.Data.Token, fakeRedis.value("harness:"+user.Username))
	require.True(t, isTokenBlacklisted("stale-harness-token"))
	require.False(t, isTokenBlacklisted(webToken))
}

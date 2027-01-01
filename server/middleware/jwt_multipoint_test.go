package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	systemReq "github.com/flipped-aurora/gin-vue-admin/server/model/system/request"
	"github.com/flipped-aurora/gin-vue-admin/server/utils"
	"github.com/gin-gonic/gin"
	jwt "github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
	"github.com/songzhibin97/gkit/cache/local_cache"
)

type fakeRenewalRedis struct {
	redis.UniversalClient
	values map[string]string
}

func (f *fakeRenewalRedis) Set(_ context.Context, key string, value interface{}, _ time.Duration) *redis.StatusCmd {
	if s, ok := value.(string); ok {
		f.values[key] = s
	}
	return redis.NewStatusResult("OK", nil)
}

func TestRenewalUpdatesOwnMultipointChannelKey(t *testing.T) {
	gin.SetMode(gin.TestMode)
	oldCache := global.BlackCache
	oldJWT := global.GVA_CONFIG.JWT
	oldMultipoint := global.GVA_CONFIG.System.UseMultipoint
	oldRedis := global.GVA_REDIS
	global.BlackCache = local_cache.NewCache(local_cache.SetDefaultExpire(time.Minute))
	t.Cleanup(func() {
		global.BlackCache = oldCache
		global.GVA_CONFIG.JWT = oldJWT
		global.GVA_CONFIG.System.UseMultipoint = oldMultipoint
		global.GVA_REDIS = oldRedis
	})

	fakeRedis := &fakeRenewalRedis{values: map[string]string{
		"alice":         "web-active-token",
		"harness:alice": "harness-active-token",
	}}
	global.GVA_REDIS = fakeRedis
	global.GVA_CONFIG.System.UseMultipoint = true
	global.GVA_CONFIG.JWT.SigningKey = "local-renewal-channel-test"
	global.GVA_CONFIG.JWT.ExpiresTime = "7d"
	global.GVA_CONFIG.JWT.BufferTime = "1d"

	engine := gin.New()
	engine.GET("/ping", JWTAuth(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"code": 0})
	})

	issuer := utils.NewJWT()
	claims := issuer.CreateClaims(systemReq.BaseClaims{
		ID:          17,
		Username:    "alice",
		AuthorityId: 888,
		ClientType:  utils.LoginClientHarness,
	})
	claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(time.Minute))
	token, err := issuer.CreateToken(claims)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set("x-token", token)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	newToken := w.Header().Get("new-token")
	if w.Code != http.StatusOK || newToken == "" {
		t.Fatalf("expected renewal ok, status=%d newToken=%q", w.Code, newToken)
	}
	if fakeRedis.values["harness:alice"] != newToken {
		t.Fatalf("expected harness:alice updated to %q, got %q", newToken, fakeRedis.values["harness:alice"])
	}
	if fakeRedis.values["alice"] != "web-active-token" {
		t.Fatalf("harness renewal must not overwrite web redis key, got %q", fakeRedis.values["alice"])
	}
}

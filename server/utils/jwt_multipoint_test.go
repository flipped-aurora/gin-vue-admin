package utils

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestNormalizeLoginClientTypeAndRedisJWTKey(t *testing.T) {
	t.Parallel()

	cases := []struct {
		raw      string
		wantType string
		wantKey  string
	}{
		{raw: "", wantType: LoginClientWeb, wantKey: "admin"},
		{raw: "web", wantType: LoginClientWeb, wantKey: "admin"},
		{raw: "WEB", wantType: LoginClientWeb, wantKey: "admin"},
		{raw: "harness", wantType: LoginClientHarness, wantKey: "harness:admin"},
		{raw: "Harness", wantType: LoginClientHarness, wantKey: "harness:admin"},
		{raw: "harness-desktop", wantType: LoginClientHarness, wantKey: "harness:admin"},
		{raw: "  HARNESS-cli  ", wantType: LoginClientHarness, wantKey: "harness:admin"},
		// 任意未知值必须归并到 web，防止伪造 clientType 绕过单点登录限制
		{raw: "harness_fake", wantType: LoginClientWeb, wantKey: "admin"},
		{raw: "random-device-1", wantType: LoginClientWeb, wantKey: "admin"},
	}

	for _, tc := range cases {
		if got := NormalizeLoginClientType(tc.raw); got != tc.wantType {
			t.Fatalf("NormalizeLoginClientType(%q) = %q, want %q", tc.raw, got, tc.wantType)
		}
		if got := RedisJWTKey("admin", tc.raw); got != tc.wantKey {
			t.Fatalf("RedisJWTKey(%q) = %q, want %q", tc.raw, got, tc.wantKey)
		}
	}
}

func TestResolveLoginClientTypePrecedence(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	newCtx := func(headers map[string]string) *gin.Context {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		req := httptest.NewRequest(http.MethodPost, "/base/login", nil)
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		c.Request = req
		return c
	}

	if got := ResolveLoginClientType(newCtx(map[string]string{"X-Caller-Source": "harness-desktop"}), "web"); got != LoginClientWeb {
		t.Fatalf("body web should override header, got %q", got)
	}
	if got := ResolveLoginClientType(newCtx(nil), "harness"); got != LoginClientHarness {
		t.Fatalf("body harness should resolve to harness, got %q", got)
	}
	if got := ResolveLoginClientType(newCtx(map[string]string{
		"X-Client-Type":   "web",
		"X-Caller-Source": "harness-desktop",
	}), ""); got != LoginClientWeb {
		t.Fatalf("X-Client-Type should override X-Caller-Source, got %q", got)
	}
	if got := ResolveLoginClientType(newCtx(map[string]string{
		"X-Client-Type": "harness",
	}), ""); got != LoginClientHarness {
		t.Fatalf("X-Client-Type harness should resolve to harness, got %q", got)
	}
	if got := ResolveLoginClientType(newCtx(map[string]string{
		"X-Caller-Source": "harness-desktop",
	}), ""); got != LoginClientHarness {
		t.Fatalf("X-Caller-Source harness-desktop should resolve to harness, got %q", got)
	}
	if got := ResolveLoginClientType(newCtx(nil), ""); got != LoginClientWeb {
		t.Fatalf("default should resolve to web, got %q", got)
	}
}

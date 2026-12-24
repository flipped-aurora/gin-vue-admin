package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/gin-gonic/gin"
)

func TestServerMetaRespondsWithVersionHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(ServerMeta())
	r.GET("/health", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	r.ServeHTTP(w, req)

	if got := w.Header().Get("X-GVA-Version"); got != global.Version {
		t.Fatalf("X-GVA-Version = %q, want %q", got, global.Version)
	}
	if got := w.Header().Get("X-GVA-Edition"); got != "community" {
		t.Fatalf("X-GVA-Edition = %q, want %q", got, "community")
	}
}

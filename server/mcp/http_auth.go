package mcpTool

import (
	"encoding/json"
	"errors"
	"net/http"
)

type httpAuthErrorBody struct {
	Code      int            `json:"code"`
	ErrorCode string         `json:"errorCode"`
	Data      map[string]any `json:"data,omitempty"`
	Msg       string         `json:"msg"`
}

func writeHTTPAuthError(w http.ResponseWriter, status int, body httpAuthErrorBody) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// withMCPHTTPAuth 在进入 mcp-go 之前强制校验入站请求的令牌并获取当前调用者能力快照。
// 无 token / token 无效或过期 → HTTP 401；需强制改密 → HTTP 409；上游异常 → fail-closed HTTP 503。
func withMCPHTTPAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		token := extractIncomingAuthToken(r.Header)
		if token == "" {
			writeHTTPAuthError(w, http.StatusUnauthorized, httpAuthErrorBody{
				Code:      7,
				ErrorCode: errCodeAuthRequired,
				Msg:       "未登录或缺少MCP鉴权请求头: " + configuredAuthHeader(),
			})
			return
		}

		snap, err := defaultCapabilityClient.Get(ctx, token, false)
		if err != nil {
			var authErr *upstreamAuthError
			if errors.As(err, &authErr) {
				body := httpAuthErrorBody{
					Code:      7,
					ErrorCode: authErr.ErrorCode,
					Msg:       sanitizeErrorText(authErr.Message, token),
				}
				if authErr.HTTPStatus == http.StatusConflict {
					body.Code = passwordChangeRequiredBizCode
					body.Data = map[string]any{"needChangePassword": true}
				}
				writeHTTPAuthError(w, authErr.HTTPStatus, body)
				return
			}
			writeHTTPAuthError(w, http.StatusServiceUnavailable, httpAuthErrorBody{
				Code:      7,
				ErrorCode: errCodeUpstreamError,
				Msg:       sanitizeErrorText(err.Error(), token),
			})
			return
		}

		ctx = withAuthToken(ctx, token)
		ctx = withCapabilitySnapshot(ctx, snap)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

package mcpTool

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	systemRes "github.com/flipped-aurora/gin-vue-admin/server/model/system/response"
	"github.com/mark3labs/mcp-go/mcp"
)

var forbiddenForwardHeaders = map[string]struct{}{
	"x-token":         {},
	"authorization":   {},
	"cookie":          {},
	"host":            {},
	"content-length":  {},
	"x-caller-source": {},
}

// executeBoundCommand 是渐进式元工具共用的上游执行器。
// 按 parameter.Location 与 ContentType 组装请求，并统一解析 HTTP 状态码与 GVA {code, data, msg} 信封。
func executeBoundCommand(ctx context.Context, cmd systemRes.CallerCapabilityCommand, params map[string]any) (*mcp.CallToolResult, error) {
	token := authTokenFromContext(ctx)
	if token == "" {
		return newStructuredToolError(
			errCodeAuthRequired,
			"缺少MCP鉴权请求头: "+configuredAuthHeader(),
			http.StatusUnauthorized,
			0,
			"",
		), nil
	}
	if params == nil {
		params = map[string]any{}
	}

	reqPath := strings.TrimSpace(cmd.Path)
	query := url.Values{}
	headers := make(map[string]string)
	bodyMap := make(map[string]any)
	formValues := url.Values{}
	method := strings.ToUpper(strings.TrimSpace(cmd.Method))
	supportsBody := method == http.MethodPost || method == http.MethodPut || method == http.MethodPatch || method == http.MethodDelete

	if len(cmd.Parameters) > 0 {
		if unknown, suggestions := findUnknownParams(params, cmd.Parameters); len(unknown) > 0 {
			return newStructuredToolErrorWithFormat(
				errCodeInvalidParams,
				fmt.Sprintf("存在未定义的参数字段: %s", strings.Join(unknown, ", ")),
				0,
				0,
				token,
				cmd,
				params,
				unknown,
				suggestions,
				true,
			), nil
		}

		for _, p := range cmd.Parameters {
			val, exists := lookupParamValue(params, p)
			if !exists || val == nil {
				if p.Required {
					return newStructuredToolErrorWithFormat(
						errCodeInvalidParams,
						fmt.Sprintf("缺少必填参数: %s", paramDisplayName(p)),
						0,
						0,
						token,
						cmd,
						params,
						nil,
						nil,
						true,
					), nil
				}
				continue
			}

			coerced, err := validateAndCoerceParam(p, val)
			if err != nil {
				return newStructuredToolErrorWithFormat(
					errCodeInvalidParams,
					err.Error(),
					0,
					0,
					token,
					cmd,
					params,
					nil,
					nil,
					true,
				), nil
			}

			field := strings.TrimSpace(p.Field)
			if field == "" {
				field = strings.TrimSpace(p.Name)
			}

			switch strings.ToLower(strings.TrimSpace(p.Location)) {
			case "path":
				seg := url.PathEscape(scalarToString(coerced))
				reqPath = strings.ReplaceAll(reqPath, ":"+field, seg)
				reqPath = strings.ReplaceAll(reqPath, "{"+field+"}", seg)
			case "query":
				appendURLValues(query, field, coerced)
			case "header":
				if _, blocked := forbiddenForwardHeaders[strings.ToLower(field)]; !blocked {
					headers[field] = scalarToString(coerced)
				}
			case "formdata", "form":
				appendURLValues(formValues, field, coerced)
			default:
				bodyMap[field] = coerced
			}
		}
	} else if len(params) > 0 {
		for k, v := range params {
			if v == nil {
				continue
			}
			colon := ":" + k
			brace := "{" + k + "}"
			if strings.Contains(reqPath, colon) || strings.Contains(reqPath, brace) {
				seg := url.PathEscape(scalarToString(v))
				reqPath = strings.ReplaceAll(reqPath, colon, seg)
				reqPath = strings.ReplaceAll(reqPath, brace, seg)
				continue
			}
			if supportsBody {
				bodyMap[k] = v
			} else {
				appendURLValues(query, k, v)
			}
		}
	}

	contentType := strings.TrimSpace(cmd.ContentType)
	var bodyReader io.Reader
	var finalContentType string

	if supportsBody {
		if len(formValues) > 0 || strings.Contains(strings.ToLower(contentType), "application/x-www-form-urlencoded") {
			for k, v := range bodyMap {
				appendURLValues(formValues, k, v)
			}
			if len(formValues) > 0 {
				bodyReader = strings.NewReader(formValues.Encode())
				finalContentType = "application/x-www-form-urlencoded"
			}
		} else if len(bodyMap) > 0 {
			payload, err := json.Marshal(bodyMap)
			if err != nil {
				return newStructuredToolErrorWithFormat(
					errCodeInvalidParams,
					"序列化请求参数失败: "+err.Error(),
					0,
					0,
					token,
					cmd,
					params,
					nil,
					nil,
					true,
				), nil
			}
			bodyReader = bytes.NewReader(payload)
			finalContentType = "application/json"
		} else if isJSONContentType(contentType) && shouldSendEmptyJSONObject(method, cmd.Parameters) {
			bodyReader = bytes.NewReader([]byte("{}"))
			finalContentType = "application/json"
		}
	}

	statusCode, rawBody, err := doUpstreamRawWithOptions(ctx, method, reqPath, query, headers, finalContentType, bodyReader)
	if err != nil {
		return newStructuredToolError(errCodeUpstreamError, "调用上游失败: "+err.Error(), statusCode, 0, token), nil
	}

	return interpretUpstreamExecutionResult(token, cmd, params, statusCode, rawBody), nil
}

func doUpstreamRawWithOptions(
	ctx context.Context,
	method, path string,
	query url.Values,
	extraHeaders map[string]string,
	contentType string,
	body io.Reader,
) (int, []byte, error) {
	token := authTokenFromContext(ctx)
	if token == "" {
		return 0, nil, fmt.Errorf("缺少MCP鉴权请求头: %s", configuredAuthHeader())
	}
	path = strings.TrimSpace(path)
	if path == "" {
		return 0, nil, fmt.Errorf("上游接口路径不能为空")
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	requestURL, err := url.Parse(upstreamBaseURL() + path)
	if err != nil {
		return 0, nil, fmt.Errorf("构建上游请求地址失败: %w", err)
	}
	if len(query) > 0 {
		requestURL.RawQuery = query.Encode()
	}

	timeoutCtx, cancel := context.WithTimeout(ctx, requestTimeout())
	defer cancel()

	req, err := http.NewRequestWithContext(timeoutCtx, method, requestURL.String(), body)
	if err != nil {
		return 0, nil, fmt.Errorf("创建上游请求失败: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set(upstreamAuthHeader, token)
	req.Header.Set("X-Caller-Source", "mcp")
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for k, v := range extraHeaders {
		if _, blocked := forbiddenForwardHeaders[strings.ToLower(strings.TrimSpace(k))]; blocked {
			continue
		}
		req.Header.Set(k, v)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("请求上游服务失败: %w", err)
	}
	defer resp.Body.Close()

	rawBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, nil, fmt.Errorf("读取上游响应失败: %w", err)
	}
	return resp.StatusCode, rawBody, nil
}

type genericGVAEnvelope struct {
	Code *int            `json:"code"`
	Data json.RawMessage `json:"data"`
	Msg  string          `json:"msg"`
}

func interpretUpstreamExecutionResult(
	token string,
	cmd systemRes.CallerCapabilityCommand,
	receivedParams map[string]any,
	statusCode int,
	rawBody []byte,
) *mcp.CallToolResult {
	var env genericGVAEnvelope
	parsed := len(rawBody) > 0 && json.Unmarshal(rawBody, &env) == nil && env.Code != nil

	switch {
	case statusCode == http.StatusUnauthorized:
		defaultCapabilityClient.Invalidate(token)
		msg := "未登录或令牌已过期，请重新登录"
		bizCode := 0
		if parsed {
			bizCode = *env.Code
			if strings.TrimSpace(env.Msg) != "" {
				msg = env.Msg
			}
		}
		return newStructuredToolError(errCodeAuthRequired, msg, statusCode, bizCode, token)

	case statusCode == http.StatusConflict || (parsed && *env.Code == passwordChangeRequiredBizCode):
		defaultCapabilityClient.Invalidate(token)
		msg := "密码已过期，请先修改密码"
		if parsed && strings.TrimSpace(env.Msg) != "" {
			msg = env.Msg
		}
		return newStructuredToolError(errCodePasswordChangeRequired, msg, statusCode, passwordChangeRequiredBizCode, token)

	case statusCode == http.StatusForbidden:
		msg := "权限不足"
		bizCode := 0
		if parsed {
			bizCode = *env.Code
			if strings.TrimSpace(env.Msg) != "" {
				msg = env.Msg
			}
		}
		return newStructuredToolError(errCodePermissionDenied, msg, statusCode, bizCode, token)

	case statusCode >= http.StatusBadRequest:
		msg := truncateUpstreamBody(rawBody)
		bizCode := 0
		if parsed {
			bizCode = *env.Code
			if strings.TrimSpace(env.Msg) != "" {
				msg = env.Msg
			}
		}
		if msg == "" {
			msg = fmt.Sprintf("上游返回错误状态码 %d", statusCode)
		}
		return newStructuredToolErrorWithFormat(
			errCodeUpstreamError,
			msg,
			statusCode,
			bizCode,
			token,
			cmd,
			receivedParams,
			nil,
			nil,
			false,
		)
	}

	// GVA CasbinHandler 与业务错误通常返回 HTTP 200 + {code: 7, ...}
	if parsed && *env.Code != 0 {
		msg := strings.TrimSpace(env.Msg)
		if msg == "" {
			msg = fmt.Sprintf("上游返回业务错误码 %d", *env.Code)
		}
		if isPermissionDeniedEnvelopeData(env.Data) || strings.Contains(msg, "权限不足") {
			return newStructuredToolError(errCodePermissionDenied, msg, statusCode, *env.Code, token)
		}
		return newStructuredToolErrorWithFormat(
			errCodeUpstreamError,
			msg,
			statusCode,
			*env.Code,
			token,
			cmd,
			receivedParams,
			nil,
			nil,
			false,
		)
	}

	return mcp.NewToolResultText(sanitizeErrorText(string(rawBody), token))
}

func isPermissionDeniedEnvelopeData(raw json.RawMessage) bool {
	if len(raw) == 0 {
		return false
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return false
	}
	denied, ok := m["permissionDenied"].(bool)
	return ok && denied
}

func isJSONContentType(contentType string) bool {
	ct := strings.ToLower(strings.TrimSpace(contentType))
	return ct == "" || strings.Contains(ct, "application/json")
}

func shouldSendEmptyJSONObject(method string, params []systemRes.McpManifestParameter) bool {
	if method == http.MethodPost || method == http.MethodPut || method == http.MethodPatch {
		return true
	}
	if method == http.MethodDelete {
		for _, p := range params {
			loc := strings.ToLower(strings.TrimSpace(p.Location))
			if loc == "" || loc == "body" {
				return true
			}
		}
	}
	return false
}

func lookupParamValue(params map[string]any, p systemRes.McpManifestParameter) (any, bool) {
	if v, ok := params[p.Name]; ok {
		return v, true
	}
	if p.Field != "" && p.Field != p.Name {
		if v, ok := params[p.Field]; ok {
			return v, true
		}
	}
	return nil, false
}

func paramDisplayName(p systemRes.McpManifestParameter) string {
	if strings.TrimSpace(p.Name) != "" {
		return p.Name
	}
	return p.Field
}

func appendURLValues(values url.Values, key string, val any) {
	if arr, ok := val.([]any); ok {
		for _, item := range arr {
			values.Add(key, scalarToString(item))
		}
		return
	}
	values.Set(key, scalarToString(val))
}

func validateAndCoerceParam(p systemRes.McpManifestParameter, val any) (any, error) {
	jsonType := manifestTypeToJSONType(p.Type)
	switch jsonType {
	case "integer":
		switch v := val.(type) {
		case float64:
			if math.Trunc(v) != v {
				return nil, fmt.Errorf("参数 %s 必须为整数", paramDisplayName(p))
			}
			return int64(v), nil
		case int, int64, uint, uint64:
			return v, nil
		case string:
			parsed, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
			if err != nil {
				return nil, fmt.Errorf("参数 %s 必须为整数", paramDisplayName(p))
			}
			return parsed, nil
		default:
			return nil, fmt.Errorf("参数 %s 必须为整数", paramDisplayName(p))
		}
	case "number":
		switch v := val.(type) {
		case float64, int, int64, uint, uint64:
			return v, nil
		case string:
			parsed, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
			if err != nil {
				return nil, fmt.Errorf("参数 %s 必须为数值", paramDisplayName(p))
			}
			return parsed, nil
		default:
			return nil, fmt.Errorf("参数 %s 必须为数值", paramDisplayName(p))
		}
	case "boolean":
		switch v := val.(type) {
		case bool:
			return v, nil
		case string:
			parsed, err := strconv.ParseBool(strings.TrimSpace(v))
			if err != nil {
				return nil, fmt.Errorf("参数 %s 必须为布尔值", paramDisplayName(p))
			}
			return parsed, nil
		default:
			return nil, fmt.Errorf("参数 %s 必须为布尔值", paramDisplayName(p))
		}
	case "array":
		switch v := val.(type) {
		case []any:
			return v, nil
		case string:
			var arr []any
			if err := json.Unmarshal([]byte(strings.TrimSpace(v)), &arr); err == nil {
				return arr, nil
			}
			return nil, fmt.Errorf("参数 %s 必须为数组（JSON Array）", paramDisplayName(p))
		default:
			return nil, fmt.Errorf("参数 %s 必须为数组（JSON Array）", paramDisplayName(p))
		}
	case "object":
		switch v := val.(type) {
		case map[string]any:
			return v, nil
		case string:
			var obj map[string]any
			if err := json.Unmarshal([]byte(strings.TrimSpace(v)), &obj); err == nil && obj != nil {
				return obj, nil
			}
			return nil, fmt.Errorf("参数 %s 必须为 JSON 对象", paramDisplayName(p))
		default:
			return nil, fmt.Errorf("参数 %s 必须为 JSON 对象", paramDisplayName(p))
		}
	default:
		return val, nil
	}
}

package mcpTool

import (
	"container/list"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
	systemRes "github.com/flipped-aurora/gin-vue-admin/server/model/system/response"
	"golang.org/x/sync/singleflight"
)

const (
	defaultCapabilityCacheCapacity = 1000
	callerCapabilitiesEndpoint     = "/mcpApi/getCallerCapabilities"
	passwordChangeRequiredBizCode  = 10001
)

type callerCapabilitySnapshot struct {
	Catalog        systemRes.CallerCapabilityCatalog
	CommandsByName map[string]systemRes.CallerCapabilityCommand
	FetchedAt      time.Time
	ExpiresAt      time.Time
	FromCache      bool
}

func (s *callerCapabilitySnapshot) HasCommand(name string) bool {
	if s == nil {
		return false
	}
	_, ok := s.CommandsByName[name]
	return ok
}

func (s *callerCapabilitySnapshot) GetCommand(name string) (systemRes.CallerCapabilityCommand, bool) {
	if s == nil {
		return systemRes.CallerCapabilityCommand{}, false
	}
	cmd, ok := s.CommandsByName[name]
	return cmd, ok
}

type upstreamAuthError struct {
	HTTPStatus   int
	ErrorCode    string
	Message      string
	UpstreamCode int
}

func (e *upstreamAuthError) Error() string {
	return e.Message
}

type capabilityCacheEntry struct {
	key      string
	snapshot *callerCapabilitySnapshot
}

type capabilityClient struct {
	mu       sync.Mutex
	capacity int
	entries  map[string]*list.Element
	lru      *list.List
	sf       singleflight.Group
	now      func() time.Time
}

func newCapabilityClient(capacity int) *capabilityClient {
	if capacity <= 0 {
		capacity = defaultCapabilityCacheCapacity
	}
	return &capabilityClient{
		capacity: capacity,
		entries:  make(map[string]*list.Element, capacity),
		lru:      list.New(),
		now:      time.Now,
	}
}

var defaultCapabilityClient = newCapabilityClient(defaultCapabilityCacheCapacity)

func hashTokenKey(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func sanitizeErrorText(text, token string) string {
	out := strings.TrimSpace(text)
	if token != "" && out != "" {
		out = strings.ReplaceAll(out, token, "[REDACTED]")
	}
	return out
}

func (c *capabilityClient) getCached(key string, now time.Time) *callerCapabilitySnapshot {
	c.mu.Lock()
	defer c.mu.Unlock()
	elem, ok := c.entries[key]
	if !ok {
		return nil
	}
	entry := elem.Value.(*capabilityCacheEntry)
	if !entry.snapshot.ExpiresAt.After(now) {
		c.lru.Remove(elem)
		delete(c.entries, key)
		return nil
	}
	c.lru.MoveToFront(elem)
	cloned := *entry.snapshot
	cloned.FromCache = true
	return &cloned
}

func (c *capabilityClient) putCached(key string, snap *callerCapabilitySnapshot) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if elem, ok := c.entries[key]; ok {
		elem.Value.(*capabilityCacheEntry).snapshot = snap
		c.lru.MoveToFront(elem)
		return
	}
	if c.lru.Len() >= c.capacity {
		if tail := c.lru.Back(); tail != nil {
			old := tail.Value.(*capabilityCacheEntry)
			delete(c.entries, old.key)
			c.lru.Remove(tail)
		}
	}
	elem := c.lru.PushFront(&capabilityCacheEntry{key: key, snapshot: snap})
	c.entries[key] = elem
}

func (c *capabilityClient) Invalidate(token string) {
	token = strings.TrimSpace(token)
	if token == "" {
		return
	}
	key := hashTokenKey(token)
	c.mu.Lock()
	defer c.mu.Unlock()
	if elem, ok := c.entries[key]; ok {
		c.lru.Remove(elem)
		delete(c.entries, key)
	}
}

func (c *capabilityClient) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries = make(map[string]*list.Element, c.capacity)
	c.lru.Init()
}

func (c *capabilityClient) Get(ctx context.Context, token string, forceRefresh bool) (*callerCapabilitySnapshot, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, &upstreamAuthError{
			HTTPStatus: http.StatusUnauthorized,
			ErrorCode:  errCodeAuthRequired,
			Message:    fmt.Sprintf("缺少MCP鉴权请求头: %s", configuredAuthHeader()),
		}
	}

	ttl := global.GVA_CONFIG.MCP.EffectiveCapabilityCacheTTL()
	key := hashTokenKey(token)
	now := c.now()

	if !forceRefresh && ttl > 0 {
		if snap := c.getCached(key, now); snap != nil {
			return snap, nil
		}
	}

	sfKey := key
	if forceRefresh {
		sfKey = "refresh:" + key
	}

	val, err, _ := c.sf.Do(sfKey, func() (any, error) {
		if !forceRefresh && ttl > 0 {
			if snap := c.getCached(key, c.now()); snap != nil {
				return snap, nil
			}
		}
		snap, fetchErr := c.fetchFromUpstream(ctx, token, ttl)
		if fetchErr != nil {
			var authErr *upstreamAuthError
			if errors.As(fetchErr, &authErr) {
				c.Invalidate(token)
			}
			return nil, fetchErr
		}
		if ttl > 0 {
			c.putCached(key, snap)
		}
		return snap, nil
	})
	if err != nil {
		return nil, err
	}
	return val.(*callerCapabilitySnapshot), nil
}

func (c *capabilityClient) fetchFromUpstream(ctx context.Context, token string, ttl time.Duration) (*callerCapabilitySnapshot, error) {
	query := url.Values{}
	query.Set("includeSchemas", "true")

	reqURL, err := url.Parse(upstreamURL(callerCapabilitiesEndpoint))
	if err != nil {
		return nil, fmt.Errorf("构建能力目录请求地址失败: %w", err)
	}
	reqURL.RawQuery = query.Encode()

	timeoutCtx, cancel := context.WithTimeout(ctx, requestTimeout())
	defer cancel()

	req, err := http.NewRequestWithContext(timeoutCtx, http.MethodGet, reqURL.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("创建能力目录请求失败: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set(upstreamAuthHeader, token)
	req.Header.Set("X-Caller-Source", "mcp")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求上游能力目录失败: %s", sanitizeErrorText(err.Error(), token))
	}
	defer resp.Body.Close()

	rawBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取上游能力目录响应失败: %s", sanitizeErrorText(err.Error(), token))
	}

	var envelope upstreamEnvelope[systemRes.CallerCapabilityCatalog]
	parseErr := json.Unmarshal(rawBody, &envelope)

	if resp.StatusCode == http.StatusUnauthorized {
		msg := "未登录或令牌已失效，请重新登录"
		if parseErr == nil && strings.TrimSpace(envelope.Msg) != "" {
			msg = sanitizeErrorText(envelope.Msg, token)
		}
		return nil, &upstreamAuthError{
			HTTPStatus:   http.StatusUnauthorized,
			ErrorCode:    errCodeAuthRequired,
			Message:      msg,
			UpstreamCode: envelope.Code,
		}
	}

	if resp.StatusCode == http.StatusConflict || (parseErr == nil && envelope.Code == passwordChangeRequiredBizCode) {
		msg := "密码已过期，请先修改密码"
		if parseErr == nil && strings.TrimSpace(envelope.Msg) != "" {
			msg = sanitizeErrorText(envelope.Msg, token)
		}
		return nil, &upstreamAuthError{
			HTTPStatus:   http.StatusConflict,
			ErrorCode:    errCodePasswordChangeRequired,
			Message:      msg,
			UpstreamCode: passwordChangeRequiredBizCode,
		}
	}

	if resp.StatusCode >= http.StatusBadRequest {
		msg := fmt.Sprintf("上游能力目录返回异常状态码 %d", resp.StatusCode)
		if parseErr == nil && strings.TrimSpace(envelope.Msg) != "" {
			msg = sanitizeErrorText(envelope.Msg, token)
		}
		return nil, errors.New(msg)
	}

	if parseErr != nil {
		return nil, fmt.Errorf("解析上游能力目录响应失败: %w", parseErr)
	}

	if envelope.Code != 0 {
		msg := sanitizeErrorText(envelope.Msg, token)
		if msg == "" {
			msg = fmt.Sprintf("上游能力目录返回业务错误码 %d", envelope.Code)
		}
		return nil, errors.New(msg)
	}

	fetchedAt := c.now()
	commandsByName := make(map[string]systemRes.CallerCapabilityCommand, len(envelope.Data.Commands))
	for _, cmd := range envelope.Data.Commands {
		commandsByName[cmd.CommandName] = cmd
	}

	return &callerCapabilitySnapshot{
		Catalog:        envelope.Data,
		CommandsByName: commandsByName,
		FetchedAt:      fetchedAt,
		ExpiresAt:      fetchedAt.Add(ttl),
		FromCache:      false,
	}, nil
}
